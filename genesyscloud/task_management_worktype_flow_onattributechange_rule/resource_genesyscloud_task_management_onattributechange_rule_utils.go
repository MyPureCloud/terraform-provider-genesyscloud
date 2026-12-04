package task_management_worktype_flow_onattributechange_rule

import (
	"fmt"
	"log"
	"strings"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

/*
The resource_genesyscloud_task_management_onattributechange_rule_utils.go file contains various helper methods to marshal
and unmarshal data into formats consumable by Terraform and/or Genesys Cloud.
*/

func GenerateOnAttributeChangeRuleResource(
	resourceLabel,
	worktypeId,
	name string,
	attribute string,
	newValue string,
	oldValue string,
	attrs ...string,
) string {
	oldValueCondition := ""
	if oldValue != "" {
		oldValueCondition = "old_value = " + oldValue
	}
	return fmt.Sprintf(
		`resource "genesyscloud_task_management_worktype_flow_onattributechange_rule" "%s" {
		worktype_id = %s
		name = "%s"
		condition {
			attribute = "%s"
			new_value = %s
			%s
		}
		%s
	}
	`, resourceLabel, worktypeId, name, attribute, newValue, oldValueCondition, strings.Join(attrs, "\n"))
}

// getWorkitemonattributechangerulecreateFromResourceData maps data from schema ResourceData object to a platformclientv2.Workitemonattributechangerulecreate
func getWorkitemonattributechangerulecreateFromResourceData(d *schema.ResourceData) platformclientv2.Workitemonattributechangerulecreate {
	condition := d.Get("condition").([]interface{})
	conditionMap := condition[0].(map[string]interface{})
	attribute := conditionMap["attribute"].(string)
	newValue := conditionMap["new_value"].(string)
	oldValue := conditionMap["old_value"].(string)
	if attribute == "statusId" {
		_, newValue = SplitWorktypeBasedTerraformId(newValue)
		if oldValue != "" {
			_, oldValue = SplitWorktypeBasedTerraformId(oldValue)
		}
	}

	ruleCondition := platformclientv2.Workitemonattributechangecondition{}
	ruleCondition.SetField("Attribute", platformclientv2.String(attribute))
	ruleCondition.SetField("NewValue", platformclientv2.String(newValue))
	if oldValue != "" {
		ruleCondition.SetField("OldValue", platformclientv2.String(oldValue))
	}

	onattributechangeRule := platformclientv2.Workitemonattributechangerulecreate{
		Name:      platformclientv2.String(d.Get("name").(string)),
		Condition: &ruleCondition,
	}

	return onattributechangeRule
}

// getWorkitemonattributechangeruleupdateFromResourceData maps data from schema ResourceData object to a platformclientv2.Workitemonattributechangeruleupdate
func getWorkitemonattributechangeruleupdateFromResourceData(d *schema.ResourceData) platformclientv2.Workitemonattributechangeruleupdate {
	condition := d.Get("condition").([]interface{})
	conditionMap := condition[0].(map[string]interface{})
	attribute := conditionMap["attribute"].(string)
	newValue := conditionMap["new_value"].(string)
	oldValue := conditionMap["old_value"].(string)
	if attribute == "statusId" {
		_, newValue = SplitWorktypeBasedTerraformId(newValue)
		if oldValue != "" {
			_, oldValue = SplitWorktypeBasedTerraformId(oldValue)
		}
	}

	ruleCondition := platformclientv2.Workitemonattributechangeconditionupdate{}
	ruleCondition.SetField("Attribute", platformclientv2.String(attribute))
	ruleCondition.SetField("NewValue", platformclientv2.String(newValue))
	if oldValue != "" {
		ruleCondition.SetField("OldValue", platformclientv2.String(oldValue))
	} else {
		ruleCondition.SetField("OldValue", nil)
	}

	onAttributeChangeRuleUpdate := platformclientv2.Workitemonattributechangeruleupdate{}
	if d.HasChange("name") {
		onAttributeChangeRuleUpdate.SetField("Name", platformclientv2.String(d.Get("name").(string)))
	}
	if d.HasChange("condition") {
		onAttributeChangeRuleUpdate.SetField("Condition", &ruleCondition)
	}
	return onAttributeChangeRuleUpdate
}

// SplitWorktypeBasedTerraformId will split the rule resource id which is in the form
// <worktypeId>/<id> into just the worktypeId and id string
func SplitWorktypeBasedTerraformId(composedId string) (worktypeId string, id string) {
	if len(strings.Split(composedId, "/")) > 1 {
		return strings.Split(composedId, "/")[0], strings.Split(composedId, "/")[1]
	} else {
		log.Printf("Invalid composedId %s", composedId)
		return "", ""
	}
}

// ComposeWorktypeBasedTerraformId will compose the rule resource id in the form <worktypeId>/<id>
func ComposeWorktypeBasedTerraformId(worktypeId string, id string) (composedId string) {
	return worktypeId + "/" + id
}

// flattenSdkCondition converts a *platformclientv2.Workitemonattributechangecondition into a map and then into array for consumption by Terraform.
// For a statusId condition, the values are composed in the form <worktypeId>/<statusId>. A nil value is not written.
func flattenSdkCondition(condition *platformclientv2.Workitemonattributechangecondition, worktypeId string) []interface{} {
	if condition == nil {
		return nil
	}

	newValue, oldValue := condition.NewValue, condition.OldValue
	if condition.Attribute != nil && *condition.Attribute == "statusId" {
		newValue = composeWorktypeBasedValue(worktypeId, newValue)
		oldValue = composeWorktypeBasedValue(worktypeId, oldValue)
	}

	conditionInterface := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(conditionInterface, "attribute", condition.Attribute)
	resourcedata.SetMapValueIfNotNil(conditionInterface, "new_value", newValue)
	resourcedata.SetMapValueIfNotNil(conditionInterface, "old_value", oldValue)

	return []interface{}{conditionInterface}
}

// composeWorktypeBasedValue composes value in the form <worktypeId>/<value>. It returns nil if value is nil.
func composeWorktypeBasedValue(worktypeId string, value *string) *string {
	if value == nil {
		return nil
	}
	composed := ComposeWorktypeBasedTerraformId(worktypeId, *value)
	return &composed
}

// ValidateRuleIds will check that two status ids are the same
// The id could be in the format <worktypeId>/<id>
func validateRuleIds(ruleResource1 string, key1 string, ruleResource2 string, key2 string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		rule1, ok := state.RootModule().Resources[ruleResource1]
		if !ok {
			return fmt.Errorf("failed to find rule %s", ruleResource1)
		}

		rule2, ok := state.RootModule().Resources[ruleResource2]
		if !ok {
			return fmt.Errorf("failed to find rule %s", ruleResource2)
		}

		status1Id := rule1.Primary.Attributes[key1]
		if strings.Contains(status1Id, "/") {
			_, status1Id = SplitWorktypeBasedTerraformId(status1Id)
		}

		status2Id := rule2.Primary.Attributes[key2]
		if strings.Contains(status2Id, "/") {
			_, status2Id = SplitWorktypeBasedTerraformId(status2Id)
		}

		if status1Id != status2Id {
			attr1 := ruleResource1 + "." + key1
			attr2 := ruleResource2 + "." + key2
			return fmt.Errorf("%s not equal to %s\n %s = %s\n %s = %s", attr1, attr2, attr1, status1Id, attr2, status2Id)
		}

		return nil
	}
}
