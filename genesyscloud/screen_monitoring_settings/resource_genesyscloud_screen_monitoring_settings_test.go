package screen_monitoring_settings

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

/*
Test Class for the Screen Monitoring Settings Resource.

Note: This is an organization-level singleton resource with no create or delete API operation.
There is no CheckDestroy assertion (delete is a no-op).

WARNING: Running this test changes the screen monitoring settings of the test org. The values used must not exceed
the org's concurrent screen monitoring limit, otherwise the API rejects the update with a 400.
*/

func TestAccResourceScreenMonitoringSettings(t *testing.T) {
	var (
		resourceLabel = "screen_monitoring_settings"
		fullResource  = ResourceType + "." + resourceLabel

		enableNotifications1 = "true"
		maxSessions1         = "1"
		enableNotifications2 = "false"
		maxSessions2         = "2"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: generateScreenMonitoringSettingsResource(resourceLabel, enableNotifications1, maxSessions1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResource, "id", screenMonitoringSettingsId),
					resource.TestCheckResourceAttr(fullResource, "enable_agent_notifications", enableNotifications1),
					resource.TestCheckResourceAttr(fullResource, "max_simultaneous_screen_monitoring_sessions", maxSessions1),
				),
			},
			{
				// Update
				Config: generateScreenMonitoringSettingsResource(resourceLabel, enableNotifications2, maxSessions2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResource, "enable_agent_notifications", enableNotifications2),
					resource.TestCheckResourceAttr(fullResource, "max_simultaneous_screen_monitoring_sessions", maxSessions2),
				),
			},
			{
				// Import
				ResourceName:      fullResource,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccResourceScreenMonitoringSettingsValidation verifies that the ValidateFunc on
// max_simultaneous_screen_monitoring_sessions rejects negative values at plan time, before any API call is made.
func TestAccResourceScreenMonitoringSettingsValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config:      generateScreenMonitoringSettingsResource("screen_monitoring_settings", "true", "-1"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`expected max_simultaneous_screen_monitoring_sessions to be at least \(0\)`),
			},
		},
	})
}

func generateScreenMonitoringSettingsResource(resourceLabel string, enableAgentNotifications string, maxSessions string) string {
	return fmt.Sprintf(`resource "%s" "%s" {
	enable_agent_notifications                  = %s
	max_simultaneous_screen_monitoring_sessions = %s
}
`, ResourceType, resourceLabel, enableAgentNotifications, maxSessions)
}
