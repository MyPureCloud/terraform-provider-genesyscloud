package task_management_worktype_flow_onattributechange_rule

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/constants"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/consistency_checker"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
)

/*
The resource_genesyscloud_task_management_onattributechange_rule.go contains all of the methods that perform the core logic for a resource.
*/

// getAllAuthTaskManagementOnAttributeChangeRule retrieves all of the task management onattributechange Rules via Terraform in the Genesys Cloud and is used for the exporter
func getAllAuthTaskManagementOnAttributeChangeRule(ctx context.Context, clientConfig *platformclientv2.Configuration) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
	proxy := getTaskManagementOnAttributeChangeRuleProxy(clientConfig)
	resources := make(resourceExporter.ResourceIDMetaMap)

	worktypes, resp, err := proxy.worktypeProxy.GetAllTaskManagementWorktype(ctx)
	if err != nil {
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get task management worktypes: %v", err), resp)
	}
	if worktypes == nil {
		return resources, nil
	}

	for _, worktype := range *worktypes {
		onAttributeChangeRules, resp, err := proxy.getAllTaskManagementOnAttributeChangeRule(ctx, *worktype.Id)
		if err != nil {
			return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get task management onattributechange rules error: %s", err), resp)
		}
		if onAttributeChangeRules == nil {
			continue
		}

		for _, onAttributeChangeRule := range *onAttributeChangeRules {
			resources[ComposeWorktypeBasedTerraformId(*worktype.Id, *onAttributeChangeRule.Id)] = &resourceExporter.ResourceMeta{BlockLabel: *onAttributeChangeRule.Name}
		}
	}
	return resources, nil
}

// createTaskManagementOnAttributeChangeRule is used by the task_management_worktype_flow_onattributechange_rule resource to create Genesys cloud task management onattributechange rule
func createTaskManagementOnAttributeChangeRule(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getTaskManagementOnAttributeChangeRuleProxy(sdkConfig)

	worktypeId := d.Get("worktype_id").(string)
	onAttributeChangeRuleCreate := getWorkitemonattributechangerulecreateFromResourceData(d)

	log.Printf("Creating task management onattributechange rule %s for worktype %s", *onAttributeChangeRuleCreate.Name, worktypeId)
	onAttributeChangeRule, resp, err := proxy.createTaskManagementOnAttributeChangeRule(ctx, worktypeId, &onAttributeChangeRuleCreate)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to create task management onattributechange rule %s error: %s", *onAttributeChangeRuleCreate.Name, err), resp)
	}
	log.Printf("Created the base task management onattributechange rule %s for worktype %s", *onAttributeChangeRule.Id, worktypeId)

	d.SetId(ComposeWorktypeBasedTerraformId(worktypeId, *onAttributeChangeRule.Id))

	return readTaskManagementOnAttributeChangeRule(ctx, d, meta)
}

// readTaskManagementOnAttributeChangeRule is used by the task_management_worktype_flow_onattributechange_rule resource to read a task management onattributechange rule from genesys cloud
func readTaskManagementOnAttributeChangeRule(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getTaskManagementOnAttributeChangeRuleProxy(sdkConfig)
	cc := consistency_checker.NewConsistencyCheck(ctx, d, meta, ResourceTaskManagementOnAttributeChangeRule(), constants.ConsistencyChecks(), ResourceType)

	worktypeId, id := SplitWorktypeBasedTerraformId(d.Id())

	log.Printf("Reading task management onattributechange rule %s for worktype %s", id, worktypeId)
	return util.WithRetriesForRead(ctx, d, func() *retry.RetryError {
		onAttributeChangeRule, resp, getErr := proxy.getTaskManagementOnAttributeChangeRuleById(ctx, worktypeId, id)
		if getErr != nil {
			if util.IsStatus404(resp) {
				return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read task management onattributechange rule %s for worktype %s | error: %s", id, worktypeId, getErr), resp))
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("failed to read task management onattributechange rule %s for worktype %s | error: %s", id, worktypeId, getErr), resp))
		}

		// Rules built with condition groups (match) have no condition, as the two fields are mutually exclusive.
		// The schema does not support match yet (WORKITEMS-9671), so fail visibly instead of writing an empty condition to state.
		if onAttributeChangeRule.Condition == nil {
			return retry.NonRetryableError(fmt.Errorf("%s: OnAttributeChange rule %s for worktype %s uses condition groups (match), which this provider version does not support", ResourceType, id, worktypeId))
		}

		// The rule was read under worktypeId, so use it instead of the worktype in the response, which can be nil.
		resourcedata.SetNillableValue(d, "name", onAttributeChangeRule.Name)
		_ = d.Set("worktype_id", worktypeId)
		_ = d.Set("condition", flattenSdkCondition(onAttributeChangeRule.Condition, worktypeId))

		log.Printf("Read task management onattributechange rule %s for worktype %s", id, worktypeId)
		return cc.CheckState(d)
	})
}

// updateTaskManagementOnAttributeChangeRule is used by the task_management_worktype_flow_onattributechange_rule resource to update a task management onattributechange rule in Genesys Cloud
func updateTaskManagementOnAttributeChangeRule(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getTaskManagementOnAttributeChangeRuleProxy(sdkConfig)

	onAttributeChangeRuleUpdate := getWorkitemonattributechangeruleupdateFromResourceData(d)
	worktypeId, id := SplitWorktypeBasedTerraformId(d.Id())

	log.Printf("Updating onattributechange rule %s for worktype %s", id, worktypeId)
	_, resp, err := proxy.updateTaskManagementOnAttributeChangeRule(ctx, worktypeId, id, &onAttributeChangeRuleUpdate)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to update task management onattributechange rule %s for worktype %s error: %s", id, worktypeId, err), resp)
	}

	log.Printf("Updated onattributechange rule %s for worktype %s", id, worktypeId)

	return readTaskManagementOnAttributeChangeRule(ctx, d, meta)
}

// deleteTaskManagementOnAttributeChangeRule is used by the task_management_worktype_flow_onattributechange_rule resource to delete a task management onattributechange rule from Genesys cloud
func deleteTaskManagementOnAttributeChangeRule(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	sdkConfig := meta.(*provider.ProviderMeta).ClientConfig
	proxy := getTaskManagementOnAttributeChangeRuleProxy(sdkConfig)

	worktypeId, id := SplitWorktypeBasedTerraformId(d.Id())

	resp, err := proxy.deleteTaskManagementOnAttributeChangeRule(ctx, worktypeId, id)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to delete task management onattributechange rule %s for worktype %s error: %s", id, worktypeId, err), resp)
	}

	return util.WithRetries(ctx, 180*time.Second, func() *retry.RetryError {
		_, resp, err := proxy.getTaskManagementOnAttributeChangeRuleById(ctx, worktypeId, id)

		if err != nil {
			if util.IsStatus404(resp) {
				log.Printf("Deleted task management onattributechange rule %s for worktype %s", id, worktypeId)
				return nil
			}
			return retry.NonRetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("error deleting task management onattributechange rule %s for worktype %s | error: %s", id, worktypeId, err), resp))
		}
		return retry.RetryableError(util.BuildWithRetriesApiDiagnosticError(ResourceType, fmt.Sprintf("task management onattributechange rule %s still exists", id), resp))
	})
}
