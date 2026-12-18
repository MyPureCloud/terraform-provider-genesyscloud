package process_automation_scheduled_trigger

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/testrunner"
)

func TestAccDataSourceProcessAutomationScheduledTrigger(t *testing.T) {
	var (
		flowResourceLabel    = "test_flow1"
		triggerResourceLabel = "test_scheduled_trigger"
		dataSourceLabel      = "test_scheduled_trigger_data"
		flowFilePath         = filepath.Join(testrunner.RootDir, scheduledTriggerFlowYamlPath)
		flowName             = "terraform-provider-test-" + uuid.NewString()
		triggerName          = "Terraform scheduled trigger-" + uuid.NewString()
	)

	var homeDivisionName string
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: "data \"genesyscloud_auth_division_home\" \"home\" {}",
				Check: resource.ComposeTestCheckFunc(
					util.GetHomeDivisionName("data.genesyscloud_auth_division_home.home", &homeDivisionName),
				),
			},
		},
	})

	flowConfig := generateWorkflowYaml(flowName, homeDivisionName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: architectFlow.GenerateFlowResource(flowResourceLabel, flowFilePath, flowConfig, false) +
					generateScheduledTriggerResource(triggerResourceLabel, triggerName, "data source test", "true",
						"genesyscloud_flow."+flowResourceLabel+".id", "Json", scheduleHcl("0", "12", "*", "*", "?", "UTC")) +
					generateScheduledTriggerDataSource(dataSourceLabel, triggerName, ResourceType+"."+triggerResourceLabel),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("data."+ResourceType+"."+dataSourceLabel, "id", ResourceType+"."+triggerResourceLabel, "id"),
				),
			},
		},
		CheckDestroy: testVerifyScheduledTriggerDestroyed,
	})
}

func generateScheduledTriggerDataSource(resourceLabel, name, dependsOnResource string) string {
	// depends_on is required so the data source is read after the resource is created.
	return fmt.Sprintf(`data "%s" "%s" {
		name       = "%s"
		depends_on = [%s]
	}
	`, ResourceType, resourceLabel, name, dependsOnResource)
}
