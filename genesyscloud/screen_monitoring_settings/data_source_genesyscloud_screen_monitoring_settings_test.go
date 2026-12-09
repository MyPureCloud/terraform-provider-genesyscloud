package screen_monitoring_settings

import (
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

/*
Test Class for the Screen Monitoring Settings Data Source.

WARNING: Like the resource test, this changes the screen monitoring settings of the test org.
*/

func TestAccDataSourceScreenMonitoringSettings(t *testing.T) {
	var (
		resourceLabel   = "screen_monitoring_settings"
		dataSourceLabel = "screen_monitoring_settings_data"
		fullResource    = ResourceType + "." + resourceLabel
		fullDataSource  = "data." + ResourceType + "." + dataSourceLabel
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: generateScreenMonitoringSettingsResource(resourceLabel, "true", "1") +
					generateScreenMonitoringSettingsDataSource(dataSourceLabel, fullResource),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(fullDataSource, "id", fullResource, "id"),
					resource.TestCheckResourceAttrPair(fullDataSource, "enable_agent_notifications", fullResource, "enable_agent_notifications"),
					resource.TestCheckResourceAttrPair(fullDataSource, "max_simultaneous_screen_monitoring_sessions", fullResource, "max_simultaneous_screen_monitoring_sessions"),
				),
			},
		},
	})
}

func generateScreenMonitoringSettingsDataSource(dataSourceLabel string, dependsOnResource string) string {
	return `
data "` + ResourceType + `" "` + dataSourceLabel + `" {
	depends_on = [` + dependsOnResource + `]
}
`
}
