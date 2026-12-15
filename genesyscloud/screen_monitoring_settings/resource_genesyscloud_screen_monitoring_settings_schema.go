package screen_monitoring_settings

// @team: — Recording
// @chat: — Genesys Cloud Recording
// @description: — screen monitoring organization settings
// @pm: — Daniel Ho
// @jira: — REC

import (
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

/*
resource_genesyscloud_screen_monitoring_settings_schema.go holds four functions within it:

1.  The registration code that registers the Datasource, Resource and Exporter for the package.
2.  The resource schema definitions for the screen_monitoring_settings resource.
3.  The datasource schema definitions for the screen_monitoring_settings datasource.
4.  The resource exporter configuration for the screen_monitoring_settings exporter.

This is an organization-level singleton resource. The /api/v2/screenmonitors/settings endpoint
only supports GET and PUT, so there is no create or delete operation. Create is implemented
by assigning a fixed ID and applying an update, and delete is a no-op.
*/
const ResourceType = "genesyscloud_screen_monitoring_settings"

// SetRegistrar registers all of the resources, datasources and exporters in the package
func SetRegistrar(l registrar.Registrar) {
	l.RegisterResource(ResourceType, ResourceScreenMonitoringSettings())
	l.RegisterDataSource(ResourceType, DataSourceScreenMonitoringSettings())
	l.RegisterExporter(ResourceType, ScreenMonitoringSettingsExporter())
}

func ResourceScreenMonitoringSettings() *schema.Resource {
	return &schema.Resource{
		Description: "Genesys Cloud Screen Monitoring Settings. This is a singleton resource; only one instance exists per organization. " +
			"Destroying this resource only removes it from the Terraform state and does not change the settings in Genesys Cloud.",

		CreateContext: provider.CreateWithPooledClient(createScreenMonitoringSettings),
		ReadContext:   provider.ReadWithPooledClient(readScreenMonitoringSettings),
		UpdateContext: provider.UpdateWithPooledClient(updateScreenMonitoringSettings),
		DeleteContext: provider.DeleteWithPooledClient(deleteScreenMonitoringSettings),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			"enable_agent_notifications": {
				Description: "Whether agents are notified when their screen is being monitored.",
				Type:        schema.TypeBool,
				Required:    true,
			},
			"max_simultaneous_screen_monitoring_sessions": {
				Description: "The maximum number of screen monitoring sessions that can run at the same time in the organization. " +
					"The update is rejected if the value exceeds the concurrent screen monitoring limit of the organization.",
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
		},
	}
}

func DataSourceScreenMonitoringSettings() *schema.Resource {
	return &schema.Resource{
		Description: "Data source for Genesys Cloud Screen Monitoring Settings. Retrieves the organization's screen monitoring settings. This is a singleton, so no arguments are required to identify it.",
		ReadContext: provider.ReadWithPooledClient(dataSourceScreenMonitoringSettingsRead),
		Schema: map[string]*schema.Schema{
			"enable_agent_notifications": {
				Description: "Whether agents are notified when their screen is being monitored.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"max_simultaneous_screen_monitoring_sessions": {
				Description: "The maximum number of screen monitoring sessions that can run at the same time in the organization.",
				Type:        schema.TypeInt,
				Computed:    true,
			},
		},
	}
}

func ScreenMonitoringSettingsExporter() *resourceExporter.ResourceExporter {
	return &resourceExporter.ResourceExporter{
		GetResourcesFunc: provider.GetAllWithPooledClient(getAllScreenMonitoringSettings),
		IsSingleton:      true,
		ExportId:         ResourceType,
		RefAttrs:         map[string]*resourceExporter.RefAttrSettings{},
	}
}
