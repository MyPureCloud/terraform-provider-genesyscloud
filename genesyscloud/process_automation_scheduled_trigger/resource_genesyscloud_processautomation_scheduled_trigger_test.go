package process_automation_scheduled_trigger

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/testrunner"
)

const scheduledTriggerFlowYamlPath = "examples/resources/genesyscloud_processautomation_scheduled_trigger/scheduled_trigger_workflow_example.yaml"

func TestAccResourceProcessAutomationScheduledTrigger(t *testing.T) {
	var (
		flowResourceLabel    = "test_flow1"
		triggerResourceLabel = "test_scheduled_trigger"
		fullResourcePath     = ResourceType + "." + triggerResourceLabel
		flowResourcePath     = "genesyscloud_flow." + flowResourceLabel
		flowFilePath         = filepath.Join(testrunner.RootDir, scheduledTriggerFlowYamlPath)
		flowName             = "terraform-provider-test-" + uuid.NewString()

		name1        = "Terraform scheduled trigger-" + uuid.NewString()
		description1 = "description 1"
		dataFormat1  = "Json"
		schedule1    = scheduleHcl("0,30", "9", "*", "*", "?", "America/New_York")

		name2        = "Terraform scheduled trigger updated-" + uuid.NewString()
		description2 = "description 2"
		dataFormat2  = "TopLevelPrimitives"
		schedule2    = scheduleHcl("15", "*", "1", "*", "?", "UTC")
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
				// Create
				Config: architectFlow.GenerateFlowResource(flowResourceLabel, flowFilePath, flowConfig, false) +
					generateScheduledTriggerResource(triggerResourceLabel, name1, description1, "true", flowResourcePath+".id", dataFormat1, schedule1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResourcePath, "name", name1),
					resource.TestCheckResourceAttr(fullResourcePath, "description", description1),
					resource.TestCheckResourceAttr(fullResourcePath, "enabled", "true"),
					resource.TestCheckResourceAttrPair(fullResourcePath, "target.0.id", flowResourcePath, "id"),
					resource.TestCheckResourceAttr(fullResourcePath, "target.0.type", "Workflow"),
					resource.TestCheckResourceAttr(fullResourcePath, "target.0.workflow_target_settings.0.data_format", dataFormat1),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.minutes", "0,30"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.hours", "9"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.days_of_month", "*"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.months", "*"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.days_of_week", "?"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.timezone", "America/New_York"),
				),
			},
			{
				// Update every writable field, including disabling the trigger
				Config: architectFlow.GenerateFlowResource(flowResourceLabel, flowFilePath, flowConfig, false) +
					generateScheduledTriggerResource(triggerResourceLabel, name2, description2, "false", flowResourcePath+".id", dataFormat2, schedule2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(fullResourcePath, "name", name2),
					resource.TestCheckResourceAttr(fullResourcePath, "description", description2),
					resource.TestCheckResourceAttr(fullResourcePath, "enabled", "false"),
					resource.TestCheckResourceAttr(fullResourcePath, "target.0.workflow_target_settings.0.data_format", dataFormat2),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.minutes", "15"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.hours", "*"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.days_of_month", "1"),
					resource.TestCheckResourceAttr(fullResourcePath, "schedule.0.timezone", "UTC"),
				),
			},
			{
				// Import
				ResourceName:      fullResourcePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyScheduledTriggerDestroyed,
	})
}

func scheduleHcl(minutes, hours, daysOfMonth, months, daysOfWeek, timezone string) string {
	return fmt.Sprintf(`schedule {
		minutes       = "%s"
		hours         = "%s"
		days_of_month = "%s"
		months        = "%s"
		days_of_week  = "%s"
		timezone      = "%s"
	}`, minutes, hours, daysOfMonth, months, daysOfWeek, timezone)
}

func generateScheduledTriggerResource(resourceLabel, name, description, enabled, targetFlowIdRef, dataFormat, schedule string) string {
	return fmt.Sprintf(`resource "%s" "%s" {
		name        = "%s"
		description = "%s"
		enabled     = %s
		target {
			id   = %s
			type = "Workflow"
			workflow_target_settings {
				data_format = "%s"
			}
		}
		%s
	}
	`, ResourceType, resourceLabel, name, description, enabled, targetFlowIdRef, dataFormat, schedule)
}

func generateWorkflowYaml(flowName, divisionName string) string {
	return fmt.Sprintf(`workflow:
 name: %s
 division: %s
 startUpRef: "/workflow/states/state[Initial State_10]"
 defaultLanguage: en-us
 variables:
     - stringVariable:
         name: Flow.dateActiveQueuesChanged
         initialValue:
           noValue: true
         isInput: true
         isOutput: false
     - stringVariable:
         name: Flow.id
         initialValue:
           noValue: true
         isInput: true
         isOutput: false
 settingsErrorHandling:
   errorHandling:
     endWorkflow:
       none: true
 states:
   - state:
       name: Initial State
       refId: Initial State_10
       actions:
         - endWorkflow:
             name: End Workflow
             exitReason:
               noValue: true`, flowName, divisionName)
}

func testVerifyScheduledTriggerDestroyed(state *terraform.State) error {
	proxy := getScheduledTriggerProxy(sdkConfig)
	for _, rs := range state.RootModule().Resources {
		if rs.Type != ResourceType {
			continue
		}

		trigger, resp, err := proxy.getScheduledTriggerById(context.Background(), rs.Primary.ID)
		if trigger != nil {
			return fmt.Errorf("scheduled trigger (%s) still exists", rs.Primary.ID)
		}
		if util.IsStatus404(resp) || (err != nil && strings.Contains(err.Error(), "404")) {
			continue
		}
		return fmt.Errorf("unexpected error checking scheduled trigger %s: %v", rs.Primary.ID, err)
	}
	return nil
}
