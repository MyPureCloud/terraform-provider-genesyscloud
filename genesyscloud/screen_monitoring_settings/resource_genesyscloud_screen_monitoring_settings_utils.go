package screen_monitoring_settings

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"
)

/*
The resource_genesyscloud_screen_monitoring_settings_utils.go file contains various helper methods to marshal
and unmarshal data into formats consumable by Terraform and/or Genesys Cloud.
*/

// getScreenMonitoringSettingsFromResourceData maps the Terraform resource data into the request body
// sent to the PUT /api/v2/screenmonitors/settings endpoint.
//
// Both attributes are Required in the schema and the API rejects a body missing either, so they are always
// read with d.Get. GetNillableValue is deliberately not used because it treats false and 0 as unset.
func getScreenMonitoringSettingsFromResourceData(d *schema.ResourceData) platformclientv2.Screenmonitorsettings {
	return platformclientv2.Screenmonitorsettings{
		EnableAgentNotifications:                platformclientv2.Bool(d.Get("enable_agent_notifications").(bool)),
		MaxSimultaneousScreenMonitoringSessions: platformclientv2.Int(d.Get("max_simultaneous_screen_monitoring_sessions").(int)),
	}
}

// setScreenMonitoringSettingsToResourceData maps the API response onto the Terraform resource data.
// It is shared by both the resource read and the data source read so the mapping stays consistent.
func setScreenMonitoringSettingsToResourceData(d *schema.ResourceData, settings *platformclientv2.Screenmonitorsettings) {
	resourcedata.SetNillableValue(d, "enable_agent_notifications", settings.EnableAgentNotifications)
	resourcedata.SetNillableValue(d, "max_simultaneous_screen_monitoring_sessions", settings.MaxSimultaneousScreenMonitoringSessions)
}
