package task_management_worktype_flow_onattributechange_rule

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/stretchr/testify/assert"
)

// setupReadTest stubs the proxy to return rule for the resource id <worktypeId>/<rule.Id>.
// worktypeId is separate from rule.Worktype, so that a test can return a rule without a worktype.
func setupReadTest(t *testing.T, worktypeId string, rule *platformclientv2.Workitemonattributechangerule) (*schema.ResourceData, *provider.ProviderMeta) {
	proxyObj := &taskManagementOnAttributeChangeRuleProxy{}
	proxyObj.getTaskManagementOnAttributeChangeRuleByIdAttr = func(ctx context.Context, p *taskManagementOnAttributeChangeRuleProxy, requestedWorktypeId string, id string) (*platformclientv2.Workitemonattributechangerule, *platformclientv2.APIResponse, error) {
		assert.Equal(t, worktypeId, requestedWorktypeId)
		assert.Equal(t, *rule.Id, id)
		return rule, &platformclientv2.APIResponse{StatusCode: http.StatusOK}, nil
	}
	internalProxy = proxyObj
	t.Cleanup(func() { internalProxy = nil })

	d := schema.TestResourceDataRaw(t, ResourceTaskManagementOnAttributeChangeRule().Schema, map[string]interface{}{})
	d.SetId(ComposeWorktypeBasedTerraformId(worktypeId, *rule.Id))
	return d, &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
}

// Regression test for WORKITEMS-9668: a rule using condition groups (match) has a nil condition.
// Read must return an error diagnostic instead of panicking.
func TestUnitResourceOnAttributeChangeRuleReadConditionGroupsReturnsError(t *testing.T) {
	worktypeId, ruleId := uuid.NewString(), uuid.NewString()
	rule := &platformclientv2.Workitemonattributechangerule{
		Id:        &ruleId,
		Name:      platformclientv2.String("condition group rule"),
		Worktype:  &platformclientv2.Worktypereference{Id: &worktypeId},
		Condition: nil,
	}
	d, meta := setupReadTest(t, worktypeId, rule)

	diags := readTaskManagementOnAttributeChangeRule(context.Background(), d, meta)

	assert.True(t, diags.HasError())
	assert.True(t, strings.Contains(diags[0].Summary, "uses condition groups (match)"), diags[0].Summary)
	assert.True(t, strings.Contains(diags[0].Summary, ruleId), diags[0].Summary)
	assert.Empty(t, d.Get("condition").([]interface{}), "no condition should be written to state")
}

func TestUnitResourceOnAttributeChangeRuleRead(t *testing.T) {
	worktypeId, ruleId, newStatusId := uuid.NewString(), uuid.NewString(), uuid.NewString()
	rule := &platformclientv2.Workitemonattributechangerule{
		Id:       &ruleId,
		Name:     platformclientv2.String("status rule"),
		Worktype: &platformclientv2.Worktypereference{Id: &worktypeId},
		Condition: &platformclientv2.Workitemonattributechangecondition{
			Attribute: platformclientv2.String("statusId"),
			NewValue:  &newStatusId,
		},
	}
	d, meta := setupReadTest(t, worktypeId, rule)

	diags := readTaskManagementOnAttributeChangeRule(context.Background(), d, meta)

	assert.False(t, diags.HasError(), diags)
	assert.Equal(t, "status rule", d.Get("name").(string))
	assert.Equal(t, worktypeId, d.Get("worktype_id").(string))
	assert.Equal(t, "statusId", d.Get("condition.0.attribute").(string))
	assert.Equal(t, ComposeWorktypeBasedTerraformId(worktypeId, newStatusId), d.Get("condition.0.new_value").(string))
}

// A rule without a worktype in the response must not panic. The worktype id comes from the resource id.
func TestUnitResourceOnAttributeChangeRuleReadWithoutWorktype(t *testing.T) {
	worktypeId, ruleId, newStatusId, oldStatusId := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
	rule := &platformclientv2.Workitemonattributechangerule{
		Id:       &ruleId,
		Name:     platformclientv2.String("status rule"),
		Worktype: nil,
		Condition: &platformclientv2.Workitemonattributechangecondition{
			Attribute: platformclientv2.String("statusId"),
			NewValue:  &newStatusId,
			OldValue:  &oldStatusId,
		},
	}
	d, meta := setupReadTest(t, worktypeId, rule)

	diags := readTaskManagementOnAttributeChangeRule(context.Background(), d, meta)

	assert.False(t, diags.HasError(), diags)
	assert.Equal(t, worktypeId, d.Get("worktype_id").(string))
	assert.Equal(t, ComposeWorktypeBasedTerraformId(worktypeId, newStatusId), d.Get("condition.0.new_value").(string))
	assert.Equal(t, ComposeWorktypeBasedTerraformId(worktypeId, oldStatusId), d.Get("condition.0.old_value").(string))
}

// A statusId rule without a new value must keep the <worktypeId>/ prefix on the old value, and must not write a new value.
func TestUnitResourceOnAttributeChangeRuleReadStatusIdWithoutNewValue(t *testing.T) {
	worktypeId, ruleId, oldStatusId := uuid.NewString(), uuid.NewString(), uuid.NewString()
	rule := &platformclientv2.Workitemonattributechangerule{
		Id:       &ruleId,
		Name:     platformclientv2.String("status rule"),
		Worktype: &platformclientv2.Worktypereference{Id: &worktypeId},
		Condition: &platformclientv2.Workitemonattributechangecondition{
			Attribute: platformclientv2.String("statusId"),
			NewValue:  nil,
			OldValue:  &oldStatusId,
		},
	}
	d, meta := setupReadTest(t, worktypeId, rule)

	diags := readTaskManagementOnAttributeChangeRule(context.Background(), d, meta)

	assert.False(t, diags.HasError(), diags)
	assert.Empty(t, d.Get("condition.0.new_value").(string))
	assert.Equal(t, ComposeWorktypeBasedTerraformId(worktypeId, oldStatusId), d.Get("condition.0.old_value").(string))
}

func TestUnitFlattenSdkConditionNilCondition(t *testing.T) {
	assert.Nil(t, flattenSdkCondition(nil, uuid.NewString()))
}

func TestUnitFlattenSdkConditionOtherAttributeKeepsRawValues(t *testing.T) {
	newQueueId, oldQueueId := uuid.NewString(), uuid.NewString()
	condition := &platformclientv2.Workitemonattributechangecondition{
		Attribute: platformclientv2.String("queueId"),
		NewValue:  &newQueueId,
		OldValue:  &oldQueueId,
	}

	flattened := flattenSdkCondition(condition, uuid.NewString())

	assert.Equal(t, []interface{}{map[string]interface{}{
		"attribute": "queueId",
		"new_value": newQueueId,
		"old_value": oldQueueId,
	}}, flattened)
}
