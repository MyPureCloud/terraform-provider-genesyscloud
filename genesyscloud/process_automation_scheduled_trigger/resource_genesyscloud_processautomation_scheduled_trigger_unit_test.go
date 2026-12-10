package process_automation_scheduled_trigger

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	"github.com/stretchr/testify/assert"
)

func okResp() *platformclientv2.APIResponse {
	return &platformclientv2.APIResponse{StatusCode: http.StatusOK}
}

func notFoundResp() *platformclientv2.APIResponse {
	return &platformclientv2.APIResponse{StatusCode: http.StatusNotFound}
}

func generateScheduledTriggerData(id string) platformclientv2.Scheduledtrigger {
	return platformclientv2.Scheduledtrigger{
		Id:          platformclientv2.String(id),
		Name:        platformclientv2.String("unit test trigger"),
		Description: platformclientv2.String("unit test description"),
		Enabled:     platformclientv2.Bool(true),
		Version:     platformclientv2.Int(7),
		SelfUri:     platformclientv2.String("/api/v2/processautomation/scheduledtriggers/" + id),
		Target: &platformclientv2.Triggertarget{
			VarType:                platformclientv2.String("Workflow"),
			Id:                     platformclientv2.String("flow-id-1"),
			WorkflowTargetSettings: &platformclientv2.Workflowtargetsettings{DataFormat: platformclientv2.String("Json")},
		},
		Schedule: &platformclientv2.Triggerschedule{
			Minutes:     platformclientv2.String("0,30"),
			Hours:       platformclientv2.String("9"),
			DaysOfMonth: platformclientv2.String("*"),
			Months:      platformclientv2.String("*"),
			DaysOfWeek:  platformclientv2.String("?"),
			Timezone:    platformclientv2.String("America/New_York"),
		},
	}
}

func buildScheduledTriggerDataMap(t platformclientv2.Scheduledtrigger) map[string]interface{} {
	return map[string]interface{}{
		"name":        *t.Name,
		"description": *t.Description,
		"enabled":     *t.Enabled,
		"target": []interface{}{
			map[string]interface{}{
				"type": *t.Target.VarType,
				"id":   *t.Target.Id,
				"workflow_target_settings": []interface{}{
					map[string]interface{}{"data_format": *t.Target.WorkflowTargetSettings.DataFormat},
				},
			},
		},
		"schedule": []interface{}{
			map[string]interface{}{
				"minutes":       *t.Schedule.Minutes,
				"hours":         *t.Schedule.Hours,
				"days_of_month": *t.Schedule.DaysOfMonth,
				"months":        *t.Schedule.Months,
				"days_of_week":  *t.Schedule.DaysOfWeek,
				"timezone":      *t.Schedule.Timezone,
			},
		},
	}
}

func testMeta() *provider.ProviderMeta {
	return &provider.ProviderMeta{ClientConfig: &platformclientv2.Configuration{}}
}

func TestUnitResourceScheduledTriggerCreate(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)

	var capturedBody *platformclientv2.Createscheduledtriggerrequest
	proxy := &scheduledTriggerProxy{}
	proxy.createScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		capturedBody = body
		created := testTrigger
		return &created, okResp(), nil
	}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		got := testTrigger
		return &got, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	diags := createScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.Equal(t, id, d.Id())

	assert.NotNil(t, capturedBody)
	assert.Equal(t, *testTrigger.Name, *capturedBody.Name)
	assert.Equal(t, *testTrigger.Description, *capturedBody.Description)
	assert.True(t, *capturedBody.Enabled)
	assert.Equal(t, "Workflow", *capturedBody.Target.VarType)
	assert.Equal(t, "flow-id-1", *capturedBody.Target.Id)
	assert.Equal(t, "Json", *capturedBody.Target.WorkflowTargetSettings.DataFormat)
	assert.Equal(t, "0,30", *capturedBody.Schedule.Minutes)
	assert.Equal(t, "America/New_York", *capturedBody.Schedule.Timezone)
}

func TestUnitResourceScheduledTriggerCreateEnabledFalseIsSent(t *testing.T) {
	// enabled is a required bool; an explicit false must be sent, not treated as unset.
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)
	testTrigger.Enabled = platformclientv2.Bool(false)

	var capturedBody *platformclientv2.Createscheduledtriggerrequest
	proxy := &scheduledTriggerProxy{}
	proxy.createScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		capturedBody = body
		created := testTrigger
		return &created, okResp(), nil
	}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		got := testTrigger
		return &got, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	diags := createScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.NotNil(t, capturedBody.Enabled)
	assert.False(t, *capturedBody.Enabled)
}

func TestUnitResourceScheduledTriggerCreateError(t *testing.T) {
	testTrigger := generateScheduledTriggerData(uuid.NewString())
	proxy := &scheduledTriggerProxy{}
	proxy.createScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, body *platformclientv2.Createscheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		return nil, &platformclientv2.APIResponse{StatusCode: http.StatusBadRequest}, fmt.Errorf("bad request")
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	diags := createScheduledTrigger(context.Background(), d, testMeta())

	assert.True(t, diags.HasError())
	assert.Equal(t, "", d.Id())
}

func TestUnitResourceScheduledTriggerRead(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)

	proxy := &scheduledTriggerProxy{}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		assert.Equal(t, id, gotId)
		got := testTrigger
		return &got, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, map[string]interface{}{})
	d.SetId(id)
	diags := readScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.Equal(t, *testTrigger.Name, d.Get("name").(string))
	assert.Equal(t, *testTrigger.Description, d.Get("description").(string))
	assert.Equal(t, true, d.Get("enabled").(bool))
	assert.Equal(t, "Workflow", d.Get("target.0.type").(string))
	assert.Equal(t, "flow-id-1", d.Get("target.0.id").(string))
	assert.Equal(t, "Json", d.Get("target.0.workflow_target_settings.0.data_format").(string))
	assert.Equal(t, "0,30", d.Get("schedule.0.minutes").(string))
	assert.Equal(t, "9", d.Get("schedule.0.hours").(string))
	assert.Equal(t, "*", d.Get("schedule.0.days_of_month").(string))
	assert.Equal(t, "*", d.Get("schedule.0.months").(string))
	assert.Equal(t, "?", d.Get("schedule.0.days_of_week").(string))
	assert.Equal(t, "America/New_York", d.Get("schedule.0.timezone").(string))
}

func TestUnitResourceScheduledTriggerUpdate(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id) // server-side version is 7

	var capturedId string
	var capturedBody *platformclientv2.Updatescheduledtriggerrequest
	proxy := &scheduledTriggerProxy{}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		got := testTrigger
		return &got, okResp(), nil
	}
	proxy.updateScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string, body *platformclientv2.Updatescheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		capturedId = gotId
		capturedBody = body
		updated := testTrigger
		return &updated, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	d.SetId(id)
	diags := updateScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.Equal(t, id, capturedId)
	assert.NotNil(t, capturedBody)
	// The current server-side version must be read and sent for optimistic locking.
	assert.NotNil(t, capturedBody.Version)
	assert.Equal(t, 7, *capturedBody.Version)
	assert.Equal(t, *testTrigger.Name, *capturedBody.Name)
	assert.Equal(t, "Workflow", *capturedBody.Target.VarType)
	assert.Equal(t, "9", *capturedBody.Schedule.Hours)
}

func TestUnitResourceScheduledTriggerUpdateGetVersionFails(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)

	updateCalled := false
	proxy := &scheduledTriggerProxy{}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		return nil, &platformclientv2.APIResponse{StatusCode: http.StatusInternalServerError}, fmt.Errorf("boom")
	}
	proxy.updateScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string, body *platformclientv2.Updatescheduledtriggerrequest) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		updateCalled = true
		return nil, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	d.SetId(id)
	diags := updateScheduledTrigger(context.Background(), d, testMeta())

	assert.True(t, diags.HasError())
	assert.False(t, updateCalled)
}

func TestUnitResourceScheduledTriggerDelete(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)

	deleted := false
	proxy := &scheduledTriggerProxy{}
	proxy.deleteScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.APIResponse, error) {
		assert.Equal(t, id, gotId)
		deleted = true
		return &platformclientv2.APIResponse{StatusCode: http.StatusNoContent}, nil
	}
	proxy.getScheduledTriggerByIdAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		return nil, notFoundResp(), fmt.Errorf("not found")
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	d.SetId(id)
	diags := deleteScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.True(t, deleted)
}

func TestUnitResourceScheduledTriggerDeleteAlreadyGone(t *testing.T) {
	id := uuid.NewString()
	testTrigger := generateScheduledTriggerData(id)

	proxy := &scheduledTriggerProxy{}
	proxy.deleteScheduledTriggerAttr = func(ctx context.Context, p *scheduledTriggerProxy, gotId string) (*platformclientv2.APIResponse, error) {
		return notFoundResp(), fmt.Errorf("not found")
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, ResourceProcessAutomationScheduledTrigger().Schema, buildScheduledTriggerDataMap(testTrigger))
	d.SetId(id)
	diags := deleteScheduledTrigger(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
}

func TestUnitDataSourceScheduledTriggerRead(t *testing.T) {
	id := uuid.NewString()

	proxy := &scheduledTriggerProxy{}
	proxy.getScheduledTriggerIdByNameAttr = func(ctx context.Context, p *scheduledTriggerProxy, name string) (string, bool, *platformclientv2.APIResponse, error) {
		assert.Equal(t, "my trigger", name)
		return id, false, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	d := schema.TestResourceDataRaw(t, DataSourceProcessAutomationScheduledTrigger().Schema, map[string]interface{}{"name": "my trigger"})
	diags := dataSourceScheduledTriggerRead(context.Background(), d, testMeta())

	assert.False(t, diags.HasError())
	assert.Equal(t, id, d.Id())
}

func TestUnitGetAllScheduledTriggers(t *testing.T) {
	id1, id2 := uuid.NewString(), uuid.NewString()
	proxy := &scheduledTriggerProxy{}
	proxy.getAllScheduledTriggersAttr = func(ctx context.Context, p *scheduledTriggerProxy) (*[]platformclientv2.Scheduledtrigger, *platformclientv2.APIResponse, error) {
		return &[]platformclientv2.Scheduledtrigger{
			{Id: &id1, Name: platformclientv2.String("one")},
			{Id: &id2, Name: platformclientv2.String("two")},
		}, okResp(), nil
	}
	internalProxy = proxy
	defer func() { internalProxy = nil }()

	resources, diags := getAllScheduledTriggers(context.Background(), &platformclientv2.Configuration{})

	assert.False(t, diags.HasError())
	assert.Len(t, resources, 2)
	assert.Equal(t, "one", resources[id1].BlockLabel)
	assert.Equal(t, "two", resources[id2].BlockLabel)
}

func TestUnitBuildAndFlattenScheduleOmitsEmptyFields(t *testing.T) {
	built := buildSchedule([]interface{}{map[string]interface{}{
		"minutes":       "15",
		"hours":         "",
		"days_of_month": "",
		"months":        "",
		"days_of_week":  "",
		"timezone":      "",
	}})
	assert.NotNil(t, built)
	assert.Equal(t, "15", *built.Minutes)
	assert.Nil(t, built.Hours)
	assert.Nil(t, built.Timezone)

	flat := flattenSchedule(built)
	assert.Len(t, flat, 1)
	m := flat[0].(map[string]interface{})
	assert.Equal(t, "15", m["minutes"])
	_, hasHours := m["hours"]
	assert.False(t, hasHours)
}

func TestUnitBuildTargetWithoutWorkflowSettings(t *testing.T) {
	target := buildTarget([]interface{}{map[string]interface{}{
		"type":                     "Workflow",
		"id":                       "abc",
		"workflow_target_settings": []interface{}{},
	}})
	assert.NotNil(t, target)
	assert.Equal(t, "abc", *target.Id)
	assert.Nil(t, target.WorkflowTargetSettings)

	assert.Nil(t, buildTarget([]interface{}{}))
	assert.Nil(t, flattenTarget(nil))
}
