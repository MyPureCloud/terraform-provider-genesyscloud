package process_automation_scheduled_trigger

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/consistency_checker"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"

	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

func getAllScheduledTriggers(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
	proxy := getScheduledTriggerProxy(clientConfig)
	resources := make(resourceExporter.ResourceIDMetaMap)

	triggers, resp, err := proxy.getAllScheduledTriggers(ctx)
	if err != nil {
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get scheduled triggers: %s", err), resp)
	}
	for _, trigger := range *triggers {
		if trigger.Id == nil || trigger.Name == nil {
			continue
		}
		resources[*trigger.Id] = &resourceExporter.ResourceMeta{BlockLabel: *trigger.Name}
	}
	return resources, nil
}

func createScheduledTrigger(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScheduledTriggerProxy(sdkConfig)

	name := d.Get("name").(string)
	log.Printf("Creating scheduled trigger %s", name)
	trigger, resp, err := proxy.createScheduledTrigger(ctx, getCreateRequestFromResourceData(d))
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create scheduled trigger %s | error: %s", name, err), resp)
	}
	if trigger == nil || trigger.Id == nil {
		return util.BuildDiagnosticError(ResourceType, fmt.Sprintf("Created scheduled trigger %s but the response did not contain an id", name), fmt.Errorf("missing id in create response"))
	}

	d.SetId(*trigger.Id)
	log.Printf("Created scheduled trigger %s %s", name, *trigger.Id)
	return readScheduledTrigger(ctx, d, meta)
}

func readScheduledTrigger(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScheduledTriggerProxy(sdkConfig)
	cc := consistency_checker.NewConsistencyCheck(ctx, d, meta, ResourceProcessAutomationScheduledTrigger(), constants.ConsistencyChecks(), ResourceType)

	log.Printf("Reading scheduled trigger %s", d.Id())
	return util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		trigger, resp, err := proxy.getScheduledTriggerById(ctx, d.Id())
		if err != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read scheduled trigger %s | error: %s", d.Id(), err), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Failed to read scheduled trigger %s | error: %s", d.Id(), err), resp))
		}

		setScheduledTriggerToResourceData(d, trigger)

		log.Printf("Read scheduled trigger %s", d.Id())
		return cc.CheckState(d)
	})
}

func updateScheduledTrigger(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScheduledTriggerProxy(sdkConfig)

	name := d.Get("name").(string)
	log.Printf("Updating scheduled trigger %s", name)

	// The PUT requires the current version for optimistic locking, so fetch it first.
	current, resp, err := proxy.getScheduledTriggerById(ctx, d.Id())
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get scheduled trigger %s before update | error: %s", d.Id(), err), resp)
	}

	_, resp, err = proxy.updateScheduledTrigger(ctx, d.Id(), getUpdateRequestFromResourceData(d, current.Version))
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update scheduled trigger %s | error: %s", name, err), resp)
	}

	log.Printf("Updated scheduled trigger %s", name)
	return readScheduledTrigger(ctx, d, meta)
}

func deleteScheduledTrigger(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getScheduledTriggerProxy(sdkConfig)

	name := d.Get("name").(string)
	log.Printf("Deleting scheduled trigger %s", name)
	resp, err := proxy.deleteScheduledTrigger(ctx, d.Id())
	if err != nil {
		if util.IsStatus404(resp) {
			log.Printf("Scheduled trigger %s already deleted", d.Id())
			return nil
		}
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to delete scheduled trigger %s | error: %s", name, err), resp)
	}

	return util.WithRetries(ctx, 30*time.Second, func() *retry.RetryError {
		_, getResp, err := proxy.getScheduledTriggerById(ctx, d.Id())
		if err != nil {
			if util.IsStatus404(getResp) {
				log.Printf("Deleted scheduled trigger %s", d.Id())
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Error deleting scheduled trigger %s | error: %s", d.Id(), err), getResp))
		}
		return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("Scheduled trigger %s still exists", d.Id()), getResp))
	})
}
