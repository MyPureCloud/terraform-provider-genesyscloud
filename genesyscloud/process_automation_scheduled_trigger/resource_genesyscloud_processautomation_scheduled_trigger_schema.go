package process_automation_scheduled_trigger

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
)

const ResourceType = "genesyscloud_processautomation_scheduled_trigger"

func SetRegistrar(l registrar.Registrar) {
	l.RegisterResource(ResourceType, ResourceProcessAutomationScheduledTrigger())
	l.RegisterDataSource(ResourceType, DataSourceProcessAutomationScheduledTrigger())
	l.RegisterExporter(ResourceType, ProcessAutomationScheduledTriggerExporter())
}

var workflowTargetSettingsResource = &schema.Resource{
	Schema: map[string]*schema.Schema{
		"data_format": {
			Description: "The data format to use when invoking the target. Valid values: Json, TopLevelPrimitives.",
			Type:        schema.TypeString,
			Optional:    true,
			ValidateFunc: validation.StringInSlice([]string{
				"Json",
				"TopLevelPrimitives",
			}, false),
		},
	},
}

var targetResource = &schema.Resource{
	Schema: map[string]*schema.Schema{
		"type": {
			Description:  "The entity type to target. Valid values: Workflow.",
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringInSlice([]string{"Workflow"}, false),
		},
		"id": {
			Description: "The ID of the entity to target, for example the ID of a workflow flow.",
			Type:        schema.TypeString,
			Required:    true,
		},
		"workflow_target_settings": {
			Description: "Optional configuration for the target.",
			Type:        schema.TypeList,
			Optional:    true,
			MaxItems:    1,
			Elem:        workflowTargetSettingsResource,
		},
	},
}

var scheduleResource = &schema.Resource{
	Schema: map[string]*schema.Schema{
		"minutes": {
			Description: "Minutes on which the trigger should fire. Comma separated list of up to 2 values, each 0-59.",
			Type:        schema.TypeString,
			Optional:    true,
		},
		"hours": {
			Description: "Hours on which the trigger should fire. 0-23, or '*' for every hour.",
			Type:        schema.TypeString,
			Optional:    true,
		},
		"days_of_month": {
			Description: "Days of the month on which the trigger should fire. 1-31, '*' for every day, or '?' for any.",
			Type:        schema.TypeString,
			Optional:    true,
		},
		"months": {
			Description: "Months on which the trigger should fire. 1-12, or '*' for every month.",
			Type:        schema.TypeString,
			Optional:    true,
		},
		"days_of_week": {
			Description: "Days of the week on which the trigger should fire. 1-7, '*' for every day, or '?' for any.",
			Type:        schema.TypeString,
			Optional:    true,
		},
		"timezone": {
			Description: "Timezone for the trigger schedule, for example 'America/New_York'.",
			Type:        schema.TypeString,
			Optional:    true,
		},
	},
}

func ResourceProcessAutomationScheduledTrigger() *schema.Resource {
	return &schema.Resource{
		Description:   "Genesys Cloud Process Automation Scheduled Trigger. Invokes a target on a recurring schedule.",
		CreateContext: provider.CreateWithPooledClient(createScheduledTrigger),
		ReadContext:   provider.ReadWithPooledClient(readScheduledTrigger),
		UpdateContext: provider.UpdateWithPooledClient(updateScheduledTrigger),
		DeleteContext: provider.DeleteWithPooledClient(deleteScheduledTrigger),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			"name": {
				Description:  "The name of the scheduled trigger. Can be up to 162 characters in length.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, 162),
			},
			"description": {
				Description:  "Description of the scheduled trigger. Can be up to 512 characters in length.",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(0, 512),
			},
			"enabled": {
				Description: "Indicates whether the scheduled trigger is enabled.",
				Type:        schema.TypeBool,
				Required:    true,
			},
			"target": {
				Description: "The target to invoke when the scheduled trigger fires.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem:        targetResource,
			},
			"schedule": {
				Description: "The schedule configuration for when the trigger should fire.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem:        scheduleResource,
			},
		},
	}
}

func DataSourceProcessAutomationScheduledTrigger() *schema.Resource {
	return &schema.Resource{
		Description: "Data source for Genesys Cloud Process Automation Scheduled Trigger. Select a scheduled trigger by name.",
		ReadContext: provider.ReadWithPooledClient(dataSourceScheduledTriggerRead),
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "The name of the scheduled trigger.",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}

func ProcessAutomationScheduledTriggerExporter() *resourceExporter.ResourceExporter {
	return &resourceExporter.ResourceExporter{
		GetResourcesFunc: provider.GetAllWithPooledClient(getAllScheduledTriggers),
		RefAttrs: map[string]*resourceExporter.RefAttrSettings{
			"target.id": {RefType: "genesyscloud_flow"},
		},
	}
}
