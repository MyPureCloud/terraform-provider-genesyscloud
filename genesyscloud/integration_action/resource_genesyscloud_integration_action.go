package integration_action

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/files"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"

	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The resource_genesyscloud_integration_action.go contains all of the methods that perform the core logic for a resource.
In general a resource should have a approximately 5 methods in it:

1.  A getAll.... function that the CX as Code exporter will use during the process of exporting Genesys Cloud.
2.  A create.... function that the resource will use to create a Genesys Cloud object (e.g. genesycloud_integration_action)
3.  A read.... function that looks up a single resource.
4.  An update... function that updates a single resource.
5.  A delete.... function that deletes a single resource.

Two things to note:

 1. All code in these methods should be focused on getting data in and out of Terraform.  All code that is used for interacting
    with a Genesys API should be encapsulated into a proxy class contained within the package.

 2. In general, to keep this file somewhat manageable, if you find yourself with a number of helper functions move them to a

utils function in the package.  This will keep the code manageable and easy to work through.
*/

// getAllIntegrationActions retrieves all integration actions via Terraform in the Genesys Cloud and is used for the exporter
func getAllIntegrationActions(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
	resources := make(resourceExporter.ResourceIDMetaMap)
	iap := getIntegrationActionsProxy(clientConfig)

	actions, resp, err := iap.getAllIntegrationActions(ctx)
	if err != nil {
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get integration actions %s", err), resp)
	}

	// Static (built-in) data actions are owned by Genesys Cloud and cannot be created,
	// updated, or deleted via the public API. They are included here so the exporter
	// can emit them as data sources (see ExportAsDataFunc on the exporter) rather than
	// as managed resources, allowing other resources to reference them. A given static
	// action name (e.g. "Get User") frequently repeats across integration instances of
	// the same type, so we fold the parent integration name into the block label to
	// keep labels distinct in the exported config.
	integrationNamesById, diagErr := buildIntegrationNameLookup(ctx, iap, *actions)
	if diagErr != nil {
		return nil, diagErr
	}

	for _, action := range *actions {
		blockHash, err := util.QuickHashFields(action.Category)
		if err != nil {
			return nil, diag.Errorf("error hashing integration action %s: %s", *action.Name, err)
		}
		resources[*action.Id] = &resourceExporter.ResourceMeta{
			BlockLabel: buildIntegrationActionBlockLabel(action, integrationNamesById),
			BlockHash:  blockHash,
		}
	}
	return resources, nil
}

// buildIntegrationNameLookup returns a map of integration id -> integration name to use
// when generating block labels. The lookup is only populated when at least one static
// action is present in the supplied actions, since custom actions don't need the
// integration name baked into their label and the API call is otherwise wasted work.
func buildIntegrationNameLookup(ctx context.Context, iap *integrationActionsProxy, actions []platformclientv2.Action) (map[string]string, diag.Diagnostics) {
	hasStatic := false
	for _, action := range actions {
		if action.Id != nil && strings.HasPrefix(*action.Id, staticActionIDPrefix) {
			hasStatic = true
			break
		}
	}
	if !hasStatic {
		return nil, nil
	}

	integrations, resp, err := iap.getAllIntegrations(ctx)
	if err != nil {
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get integrations for static action labels: %s", err), resp)
	}

	lookup := make(map[string]string, len(*integrations))
	for _, integration := range *integrations {
		if integration.Id == nil || integration.Name == nil {
			continue
		}
		lookup[*integration.Id] = *integration.Name
	}
	return lookup, nil
}

// buildIntegrationActionBlockLabel returns the label used for an action's exported block.
// Custom actions retain their existing `<category>_<name>` label so that existing exports
// remain stable. Static (built-in) actions are prefixed with the parent integration's
// name and a three-underscore delimiter (`<integrationName>___<category>_<name>`) so
// that actions sharing a name across integration instances (e.g. "Get User") still
// produce distinct labels, and so the integration name is visually separable from the
// `<category>_<name>` portion.
func buildIntegrationActionBlockLabel(action platformclientv2.Action, integrationNamesById map[string]string) string {
	category := ""
	if action.Category != nil {
		category = *action.Category
	}
	name := ""
	if action.Name != nil {
		name = *action.Name
	}

	blockLabel := category + "_" + name

	if action.Id == nil || !strings.HasPrefix(*action.Id, staticActionIDPrefix) {
		return blockLabel
	}
	if action.IntegrationId == nil {
		return blockLabel
	}
	integrationName, ok := integrationNamesById[*action.IntegrationId]
	if !ok || integrationName == "" {
		return blockLabel
	}

	blockLabel = integrationName + "___" + blockLabel
	return blockLabel
}

// createIntegrationAction is used by the integration actions resource to create Genesyscloud integration action
func createIntegrationAction(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	name := d.Get("name").(string)
	category := d.Get("category").(string)
	integrationId := d.Get("integration_id").(string)
	secure := d.Get("secure").(bool)
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	iap := getIntegrationActionsProxy(sdkConfig)

	if isFunctionDataActionIntegration(ctx, integrationId, iap) || containsFunctionDataAction(category) {
		return createFunctionDataActionDraft(ctx, d, meta, iap)
	}

	log.Printf("Creating integration action %s", name)

	// Set resource context for SDK debug logging before entering retry loop
	ctx = util.SetResourceContext(ctx, d, ResourceType)

	actionContract, diagErr := BuildSdkActionContract(d)
	if diagErr != nil {
		return diagErr
	}

	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		action, resp, err := iap.createIntegrationAction(ctx, &IntegrationAction{
			Name:          &name,
			Category:      &category,
			IntegrationId: &integrationId,
			Secure:        &secure,
			Contract:      actionContract,
			Config:        BuildSdkActionConfig(d),
		})
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create integration action %s error: %s", name, err), resp)
		}
		d.SetId(*action.Id)

		log.Printf("Created integration action %s %s", name, *action.Id)
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	return readIntegrationAction(ctx, d, meta)
}

func containsFunctionDataAction(s string) bool {
	normalized := strings.ToLower(s)
	normalized = strings.ReplaceAll(normalized, "_", " ")
	normalized = strings.ReplaceAll(normalized, "-", " ")
	return strings.Contains(normalized, "function data action")
}

// isFunctionDataActionIntegration checks if the integration with the given ID is of type "function-data-actions"
// by making a GET API call to retrieve the integration details.
func isFunctionDataActionIntegration(ctx context.Context, integrationId string, iap *integrationActionsProxy) bool {
	integration, _, err := iap.integrationsApi.GetIntegration(integrationId, 1, 1, "", nil, "", "")
	if err != nil {
		log.Printf("Warning: failed to get integration %s to check type: %v. Falling back to category check.", integrationId, err)
		return false
	}
	if integration != nil && integration.IntegrationType != nil && integration.IntegrationType.Id != nil {
		return *integration.IntegrationType.Id == "function-data-actions"
	}
	return false
}

func updateFunctionDataActionDraft(ctx context.Context, d *schema.ResourceData, meta interface{}, iap *integrationActionsProxy) diag.Diagnostics {
	id := d.Id()

	name := d.Get("name").(string)
	category := d.Get("category").(string)

	version := 1
	zipid := ""

	// Get file_path from function_config
	var filePath string
	if functionConfig := d.Get("function_config"); functionConfig != nil {
		if configList := functionConfig.([]interface{}); len(configList) > 0 {
			if configMap := configList[0].(map[string]interface{}); configMap != nil {
				if filePathVal, exists := configMap["file_path"]; exists {
					filePath = filePathVal.(string)
				}
			}
		}
	}

	log.Printf("Updating integration action Function %s", name)

	// Create a draft FROM the existing action so the update keeps the same action id.
	// Previously this called the drafts-collection POST, which minted a brand-new action id
	// and left the original action untouched (DEVTOOLING-1886 / GitHub #2638). We must not
	// change d.Id() here.
	diagErr := util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		_, resp, err := iap.createIntegrationActionDraftFromExisting(ctx, id)
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create draft for integration action %s error: %s", name, err), resp)
		}
		log.Printf("Created draft from existing integration action %s %s", name, id)
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	// Apply any name/category/config changes to the draft (same action id). The draft was
	// created from the existing published action, so these fields already carry the current
	// server values; we only PATCH when the user actually changed one of them. contract_input,
	// contract_output and secure are ForceNew, so they cannot change on this update path.
	// PATCH requires the draft's current version for optimistic concurrency.
	if d.HasChange("name") || d.HasChange("category") || d.HasChange("config_request") ||
		d.HasChange("config_response") || d.HasChange("config_timeout_seconds") {
		diagErr = util.RetryWhen(util.IsVersionMismatch, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
			draft, resp, err := iap.getIntegrationActionDraftById(ctx, id)
			if err != nil {
				return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read draft for integration action %s error: %s", name, err), resp)
			}
			if draft == nil || draft.Version == nil {
				return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read draft version for integration action %s", name), resp)
			}
			_, resp, err = iap.patchIntegrationActionDraft(ctx, id, platformclientv2.Updatedraftinput{
				Name:     &name,
				Category: &category,
				Config:   BuildSdkActionConfig(d),
				Version:  draft.Version,
			})
			if err != nil {
				return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update draft for integration action %s error: %s", name, err), resp)
			}
			return resp, nil
		})
		if diagErr != nil {
			return diagErr
		}
	}

	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		resp, err := iap.uploadIntegrationActionDraftFunction(ctx, id, filePath)
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create integration action %s error: %s", name, err), resp)
		}
		log.Printf("Uploaded function zip for integration action %s %s", name, id)
		return resp, nil
	}, 501)
	if diagErr != nil {
		return diagErr
	}

	// get function for zip id
	diagErr = util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		functionData, _, err := iap.getIntegrationActionDraftFunction(ctx, id)
		if err != nil {
			return retry.NonRetryableError(fmt.Errorf("Failed to get function for integration action %s error: %s", name, err))
		}

		//zipid
		zipid, err = extractZipIdFromFunctionData(functionData)

		// use zipid in function settings
		if err != nil {
			return retry.NonRetryableError(fmt.Errorf("Failed to get zipId for integration action %s error: %s", name, err))
		}

		// Check if zipId is empty and retry if it is
		if zipid == "" {
			log.Printf("DEBUG: zipId is empty, retrying...")
			time.Sleep(2 * time.Second)
			return retry.RetryableError(fmt.Errorf("zipId is empty, retrying"))
		}

		log.Printf("DEBUG: Got zipId: %s", zipid)
		return nil
	})
	if diagErr != nil {
		return diagErr
	}
	// update draft with function settings
	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		// Get function config from resource data
		functionConfig := BuildSdkFunctionConfig(d, zipid)
		if functionConfig != nil && functionConfig.Function != nil {
			_, resp, err := iap.updateIntegrationActionDraftWithFunction(ctx, id, functionConfig.Function)
			if err != nil {
				return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update integration action %s error: %s", name, err), resp)
			}
			// Note: Functionconfig doesn't have Version field, so we can't update version here
			return resp, nil
		}
		return nil, diag.Errorf("No function configuration found")
	})
	if diagErr != nil {
		return diagErr
	}

	// get latest version
	diagErr = util.RetryWhen(util.IsVersionMismatch, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		// Get the latest action version to send with PATCH
		action, resp, err := iap.getIntegrationActionDraftById(ctx, d.Id())
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read integration action %s error: %s", d.Id(), err), resp)
		}
		if action == nil || action.Version == nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read draft version for integration action %s", d.Id()), resp)
		}

		version = *action.Version
		log.Printf("DEBUG: Got version from draft: %d", version)
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	log.Printf("DEBUG: Publishing action as publish=true")
	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		log.Printf("DEBUG: Updating Published draft with version: %d", version)
		resp, err := iap.publishIntegrationActionDraft(ctx, id, version)
		if err != nil {
			if resp != nil {
				log.Printf("DEBUG: Publish failed with status %d", resp.StatusCode)
			}
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to publish integration action %s error: %s", name, err), resp)
		}
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	if err := hashAndSetFunctionConfigFile(ctx, d, filePath); err != nil {
		return util.BuildDiagnosticError(ResourceType, fmt.Sprintf("failed to hash function zip %s", filePath), err)
	}

	return readIntegrationActionFunction(ctx, d, meta)
}

func createFunctionDataActionDraft(ctx context.Context, d *schema.ResourceData, meta interface{}, iap *integrationActionsProxy) diag.Diagnostics {
	category := d.Get("category").(string)
	id := ""
	version := 1
	zipid := ""
	name := d.Get("name").(string)
	integrationId := d.Get("integration_id").(string)
	secure := d.Get("secure").(bool)

	// Get file_path from function_config
	var filePath string
	if functionConfig := d.Get("function_config"); functionConfig != nil {
		if configList := functionConfig.([]interface{}); len(configList) > 0 {
			if configMap := configList[0].(map[string]interface{}); configMap != nil {
				if filePathVal, exists := configMap["file_path"]; exists {
					filePath = filePathVal.(string)
					log.Printf("DEBUG: file_path extracted from function_config: %s", filePath)
				}
			}
		}
	}

	if filePath == "" {
		log.Printf("DEBUG: file_path is empty, skipping function upload")
		return diag.Errorf("file_path is required in function_config for function data actions")
	}

	actionContract, diagErr := BuildSdkActionContract(d)
	if diagErr != nil {
		return diagErr
	}

	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		action, resp, err := iap.createIntegrationActionDraft(ctx, &IntegrationAction{
			Name:          &name,
			Category:      &category,
			IntegrationId: &integrationId,
			Secure:        &secure,
			Contract:      actionContract,
			Config:        BuildSdkActionConfig(d),
		})
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create integration action %s error: %s", name, err), resp)
		}
		d.SetId(*action.Id)
		id = *action.Id
		log.Printf("Created integration action %s %s", name, *action.Id)
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}
	// upload function zip
	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		resp, err := iap.uploadIntegrationActionDraftFunction(ctx, id, filePath)
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create integration action %s error: %s", name, err), resp)
		}
		log.Printf("Uploaded function zip for integration action %s %s", name, id)
		return resp, nil
	}, 501, 500)
	if diagErr != nil {
		return diagErr
	}

	// get function for zip id
	diagErr = util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		functionData, _, err := iap.getIntegrationActionDraftFunction(ctx, id)
		if err != nil {
			return retry.NonRetryableError(fmt.Errorf("Failed to get function for integration action %s error: %s", name, err))
		}

		//zipid
		zipid, err = extractZipIdFromFunctionData(functionData)

		// use zipid in function settings
		if err != nil {
			return retry.NonRetryableError(fmt.Errorf("Failed to get zipId for integration action %s error: %s", name, err))
		}

		// Check if zipId is empty and retry if it is
		if zipid == "" {
			log.Printf("DEBUG: zipId is empty, retrying...")
			time.Sleep(2 * time.Second)
			return retry.RetryableError(fmt.Errorf("zipId is empty, retrying"))
		}

		log.Printf("DEBUG: Got zipId: %s", zipid)
		return nil
	})
	if diagErr != nil {
		return diagErr
	}

	// update draft with function settings
	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		// Get function config from resource data
		functionConfig := BuildSdkFunctionConfig(d, zipid)
		log.Printf("DEBUG: Built function config with zipId: %s", zipid)
		if functionConfig != nil && functionConfig.Function != nil {
			log.Printf("DEBUG: functionConfig.Function: %+v", functionConfig.Function)
			_, resp, err := iap.updateIntegrationActionDraftWithFunction(ctx, id, functionConfig.Function)
			if err != nil {
				return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update integration action %s error: %s", name, err), resp)
			}
			return resp, nil
		}
		return nil, diag.Errorf("No function configuration found")
	})
	if diagErr != nil {
		return diagErr
	}

	// get latest version
	diagErr = util.RetryWhen(util.IsVersionMismatch, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		// Get the latest action version to send with PATCH
		action, resp, err := iap.getIntegrationActionDraftById(ctx, d.Id())
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read integration action %s error: %s", d.Id(), err), resp)
		}

		version = *action.Version
		log.Printf("DEBUG: Got version from draft: %d", version)
		return resp, nil
	})

	if diagErr != nil {
		return diagErr
	}

	log.Printf("DEBUG: Publishing action as publish=true")
	diagErr = util.RetryWhen(util.IsStatus400, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		log.Printf("DEBUG: Publishing draft with version: %d", version)
		resp, err := iap.publishIntegrationActionDraft(ctx, id, version)
		if err != nil {
			if resp != nil {
				log.Printf("DEBUG: Publish failed with status %d", resp.StatusCode)
			}
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to publish integration action %s error: %s", name, err), resp)
		}
		log.Printf("DEBUG: resp is not null and err is null...")
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	if err := hashAndSetFunctionConfigFile(ctx, d, filePath); err != nil {
		return util.BuildDiagnosticError(ResourceType, fmt.Sprintf("failed to hash function zip %s", filePath), err)
	}

	return readIntegrationAction(ctx, d, meta)
}

func hashAndSetFunctionConfigFile(ctx context.Context, d *schema.ResourceData, filePath string) error {
	if filePath == "" {
		return nil
	}
	fileHash, err := files.HashFileContent(ctx, filePath, S3Enabled)
	if err != nil {
		return err
	}
	setFunctionConfigFileHash(d, fileHash)
	return nil
}

// extractZipIdFromFunctionData extracts the zipId from the function data response
func extractZipIdFromFunctionData(functionData *platformclientv2.Functionconfig) (string, error) {
	if functionData == nil {
		return "", fmt.Errorf("function data is nil")
	}

	// Check if function has zipId
	if functionData.Function != nil && functionData.Function.ZipId != nil {
		return *functionData.Function.ZipId, nil
	}

	// Fallback to zip.id if function.zipId is not available
	if functionData.Zip != nil && functionData.Zip.Id != nil {
		return *functionData.Zip.Id, nil
	}

	return "", fmt.Errorf("zipId not found in function data")
}

// readIntegrationActionFunction is used by the integration action resource to read an action from genesys cloud.
func readIntegrationActionFunction(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	iap := getIntegrationActionsProxy(sdkConfig)

	log.Printf("Reading integration action function %s", d.Id())

	// Set resource context for SDK debug logging before entering retry loop
	ctx = util.SetResourceContext(ctx, d, ResourceType)

	return util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		var action *platformclientv2.Action
		var resp *platformclientv2.APIResponse
		var err error

		log.Printf("DEBUG: Reading published version of integration action %s", d.Id())
		action, resp, err = iap.integrationsApi.GetIntegrationsAction(d.Id(), "", true, true)

		if err != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
		}

		// Retrieve config request/response templates
		reqTemp, resp, err := iap.getIntegrationActionTemplate(ctx, d.Id(), reqTemplateFileName)
		if err != nil {
			if util.IsStatus404(resp) {
				d.SetId("")
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read request template for integration action %s | error: %s", d.Id(), err), resp))
		}

		successTemp, resp, err := iap.getIntegrationActionTemplate(ctx, d.Id(), successTemplateFileName)
		if err != nil {
			if util.IsStatus404(resp) {
				d.SetId("")
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read success template for integration action %s | error: %s", d.Id(), err), resp))
		}

		resourcedata.SetNillableValue(d, "name", action.Name)
		resourcedata.SetNillableValue(d, "category", action.Category)
		resourcedata.SetNillableValue(d, "integration_id", action.IntegrationId)
		resourcedata.SetNillableValue(d, "secure", action.Secure)
		resourcedata.SetNillableValue(d, "config_timeout_seconds", action.Config.TimeoutSeconds)

		// Derive action_type from the ID prefix
		if strings.HasPrefix(d.Id(), staticActionIDPrefix) {
			_ = d.Set("action_type", "static")
		} else {
			_ = d.Set("action_type", "custom")
		}

		if action.Contract != nil && action.Contract.Input != nil && action.Contract.Input.InputSchema != nil {
			input, err := flattenActionContract(*action.Contract.Input.InputSchema)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("%v", err))
			}
			_ = d.Set("contract_input", input)
		} else {
			_ = d.Set("contract_input", nil)
		}

		if action.Contract != nil && action.Contract.Output != nil && action.Contract.Output.SuccessSchema != nil {
			output, err := flattenActionContract(*action.Contract.Output.SuccessSchema)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("%v", err))
			}
			_ = d.Set("contract_output", output)
		} else {
			_ = d.Set("contract_output", nil)
		}

		if action.Config != nil && action.Config.Request != nil {
			action.Config.Request.RequestTemplate = reqTemp
			_ = d.Set("config_request", FlattenActionConfigRequest(*action.Config.Request))
		} else {
			_ = d.Set("config_request", nil)
		}

		if action.Config != nil && action.Config.Response != nil {
			action.Config.Response.SuccessTemplate = successTemp
			_ = d.Set("config_response", FlattenActionConfigResponse(*action.Config.Response))
		} else {
			_ = d.Set("config_response", nil)
		}

		var functionData *platformclientv2.Functionconfig

		log.Printf("DEBUG: Reading published function for integration action %s", d.Id())
		functionData, resp, err = iap.getIntegrationActionFunction(ctx, d.Id())
		if err != nil {
			log.Printf("DEBUG: Could not read published function, skipping function data")
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))

		}

		if functionData != nil {
			action.Config.Request.RequestTemplate = reqTemp
			existingPath, existingHash := getExistingFunctionConfigFileFields(d)
			_ = d.Set("function_config", FlattenFunctionConfigRequest(*functionData, existingPath, existingHash))
		} else {
			_ = d.Set("function_config", nil)
		}

		log.Printf("Read integration action %s %s", d.Id(), *action.Name)
		return nil
	})
}

// readIntegrationAction is used by the integration action resource to read an action from genesys cloud.
func readIntegrationAction(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	iap := getIntegrationActionsProxy(sdkConfig)
	//cc := consistency_checker.NewConsistencyCheck(ctx, d, meta, ResourceIntegrationAction(), constants.ConsistencyChecks(), ResourceType)

	log.Printf("Reading integration action %s", d.Id())

	// Set resource context for SDK debug logging before entering retry loop
	ctx = util.SetResourceContext(ctx, d, ResourceType)

	return util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		action, resp, err := iap.getIntegrationActionById(ctx, d.Id())
		if err != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
		}

		// Retrieve config request/response templates
		reqTemp, resp, err := iap.getIntegrationActionTemplate(ctx, d.Id(), reqTemplateFileName)
		if err != nil {
			if util.IsStatus404(resp) {
				d.SetId("")
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read request template for integration action %s | error: %s", d.Id(), err), resp))
		}

		successTemp, resp, err := iap.getIntegrationActionTemplate(ctx, d.Id(), successTemplateFileName)
		if err != nil {
			if util.IsStatus404(resp) {
				d.SetId("")
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read success template for integration action %s | error: %s", d.Id(), err), resp))
		}

		resourcedata.SetNillableValue(d, "name", action.Name)
		resourcedata.SetNillableValue(d, "category", action.Category)
		resourcedata.SetNillableValue(d, "integration_id", action.IntegrationId)
		resourcedata.SetNillableValue(d, "secure", action.Secure)
		resourcedata.SetNillableValue(d, "config_timeout_seconds", action.Config.TimeoutSeconds)

		// Derive action_type from the ID prefix
		if strings.HasPrefix(d.Id(), staticActionIDPrefix) {
			_ = d.Set("action_type", "static")
		} else {
			_ = d.Set("action_type", "custom")
		}

		if action.Contract != nil && action.Contract.Input != nil && action.Contract.Input.InputSchema != nil {
			input, err := flattenActionContract(*action.Contract.Input.InputSchema)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("%v", err))
			}
			_ = d.Set("contract_input", input)
		} else {
			_ = d.Set("contract_input", nil)
		}

		if action.Contract != nil && action.Contract.Output != nil && action.Contract.Output.SuccessSchema != nil {
			output, err := flattenActionContract(*action.Contract.Output.SuccessSchema)
			if err != nil {
				return retry.NonRetryableError(fmt.Errorf("%v", err))
			}
			_ = d.Set("contract_output", output)
		} else {
			_ = d.Set("contract_output", nil)
		}

		if action.Config != nil && action.Config.Request != nil {
			action.Config.Request.RequestTemplate = reqTemp
			_ = d.Set("config_request", FlattenActionConfigRequest(*action.Config.Request))
		} else {
			_ = d.Set("config_request", nil)
		}

		if action.Config != nil && action.Config.Response != nil {
			action.Config.Response.SuccessTemplate = successTemp
			_ = d.Set("config_response", FlattenActionConfigResponse(*action.Config.Response))
		} else {
			_ = d.Set("config_response", nil)
		}

		if isFunctionDataActionIntegration(ctx, d.Get("integration_id").(string), iap) || containsFunctionDataAction(*action.Category) {
			var functionData *platformclientv2.Functionconfig

			log.Printf("DEBUG: Reading published function for integration action %s", d.Id())
			functionData, resp, err = iap.getIntegrationActionFunction(ctx, d.Id())
			if err != nil {
				log.Printf("DEBUG: Could not read published function, skipping function data")
				if util.IsStatus404(resp) {
					return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))
				}
				return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read integration action %s | error: %s", d.Id(), err), resp))

			}

			if functionData != nil {
				action.Config.Request.RequestTemplate = reqTemp
				existingPath, existingHash := getExistingFunctionConfigFileFields(d)
				_ = d.Set("function_config", FlattenFunctionConfigRequest(*functionData, existingPath, existingHash))
			} else {
				_ = d.Set("function_config", nil)
			}
		}

		log.Printf("Read integration action %s %s", d.Id(), *action.Name)

		return nil
	})
}

// updateIntegrationAction is used by the integration action resource to update an action in Genesys Cloud
func updateIntegrationAction(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	iap := getIntegrationActionsProxy(sdkConfig)
	name := d.Get("name").(string)
	category := d.Get("category").(string)
	id := d.Id()
	integrationId := d.Get("integration_id").(string)

	log.Printf("Updating integration action %s", name)

	// Set resource context for SDK debug logging before entering retry loop
	ctx = util.SetResourceContext(ctx, d, ResourceType)

	// Function data actions must use the draft → upload → publish flow; skip published PATCH.
	if isFunctionDataActionIntegration(ctx, integrationId, iap) || containsFunctionDataAction(category) {
		return updateFunctionDataActionDraft(ctx, d, meta, iap)
	}

	diagErr := util.RetryWhen(util.IsVersionMismatch, func() (*platformclientv2.APIResponse, diag.Diagnostics) {
		// Get the latest action version to send with PATCH
		action, resp, err := iap.getIntegrationActionById(ctx, id)
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to read integration action %s error: %s", d.Id(), err), resp)
		}

		_, resp, err = iap.updateIntegrationAction(ctx, d.Id(), &platformclientv2.Updateactioninput{
			Name:     &name,
			Category: &category,
			Version:  action.Version,
			Config:   BuildSdkActionConfig(d),
		})
		if err != nil {
			return resp, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update integration action %s error: %s", name, err), resp)
		}
		return resp, nil
	})
	if diagErr != nil {
		return diagErr
	}

	log.Printf("Updated integration action %s", name)
	return readIntegrationAction(ctx, d, meta)
}

// deleteIntegrationAction is used by the integration action resource to delete an action from Genesys cloud.
func deleteIntegrationAction(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	name := d.Get("name").(string)

	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	iap := getIntegrationActionsProxy(sdkConfig)

	log.Printf("Deleting integration action %s", name)
	resp, err := iap.deleteIntegrationAction(ctx, d.Id())
	if err != nil {
		if util.IsStatus404(resp) {
			// Parent integration was probably deleted which caused the action to be deleted
			log.Printf("Integration action already deleted %s", d.Id())
			return nil
		}
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to delete Integration action %s error: %s", d.Id(), err), resp)
	}

	// Set resource context for SDK debug logging before entering retry loop
	ctx = util.SetResourceContext(ctx, d, ResourceType)

	return util.WithRetries(ctx, 30*time.Second, func() *retry.RetryError {
		_, resp, err := iap.getIntegrationActionById(ctx, d.Id())
		if err != nil {
			if util.IsStatus404(resp) {
				// Integration action deleted
				log.Printf("Deleted Integration action %s", d.Id())
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("error deleting integration action %s | error: %s", d.Id(), err), resp))
		}
		return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("integration action %s still exists", d.Id()), resp))
	})
}
