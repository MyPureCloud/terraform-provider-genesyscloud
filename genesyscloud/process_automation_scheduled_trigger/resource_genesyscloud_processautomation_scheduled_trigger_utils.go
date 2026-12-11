package process_automation_scheduled_trigger

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"
)

// getCreateRequestFromResourceData maps schema data to a create request. Read-only fields (id, version, selfUri) are never sent.
func getCreateRequestFromResourceData(d *schema.ResourceData) *platformclientv2.Createscheduledtriggerrequest {
	return &platformclientv2.Createscheduledtriggerrequest{
		Name:        platformclientv2.String(d.Get("name").(string)),
		Description: resourcedata.GetNillableValue[string](d, "description"),
		Enabled:     platformclientv2.Bool(d.Get("enabled").(bool)),
		Target:      buildTarget(d.Get("target").([]interface{})),
		Schedule:    buildSchedule(d.Get("schedule").([]interface{})),
	}
}

// getUpdateRequestFromResourceData maps schema data to an update request. The version is required by the API
// for optimistic locking and must be the current server-side version.
func getUpdateRequestFromResourceData(d *schema.ResourceData, version *int) *platformclientv2.Updatescheduledtriggerrequest {
	return &platformclientv2.Updatescheduledtriggerrequest{
		Version:     version,
		Name:        platformclientv2.String(d.Get("name").(string)),
		Description: platformclientv2.String(d.Get("description").(string)),
		Enabled:     platformclientv2.Bool(d.Get("enabled").(bool)),
		Target:      buildTarget(d.Get("target").([]interface{})),
		Schedule:    buildSchedule(d.Get("schedule").([]interface{})),
	}
}

func buildTarget(targetList []interface{}) *platformclientv2.Triggertarget {
	if len(targetList) == 0 || targetList[0] == nil {
		return nil
	}
	targetMap := targetList[0].(map[string]interface{})
	target := &platformclientv2.Triggertarget{
		VarType: resourcedata.GetNillableValueFromMap[string](targetMap, "type", false),
		Id:      resourcedata.GetNillableValueFromMap[string](targetMap, "id", false),
	}
	if settingsList, ok := targetMap["workflow_target_settings"].([]interface{}); ok && len(settingsList) > 0 && settingsList[0] != nil {
		settingsMap := settingsList[0].(map[string]interface{})
		if dataFormat := resourcedata.GetNillableValueFromMap[string](settingsMap, "data_format", false); dataFormat != nil {
			target.WorkflowTargetSettings = &platformclientv2.Workflowtargetsettings{DataFormat: dataFormat}
		}
	}
	return target
}

func buildSchedule(scheduleList []interface{}) *platformclientv2.Triggerschedule {
	if len(scheduleList) == 0 || scheduleList[0] == nil {
		return nil
	}
	m := scheduleList[0].(map[string]interface{})
	return &platformclientv2.Triggerschedule{
		Minutes:     resourcedata.GetNillableValueFromMap[string](m, "minutes", false),
		Hours:       resourcedata.GetNillableValueFromMap[string](m, "hours", false),
		DaysOfMonth: resourcedata.GetNillableValueFromMap[string](m, "days_of_month", false),
		Months:      resourcedata.GetNillableValueFromMap[string](m, "months", false),
		DaysOfWeek:  resourcedata.GetNillableValueFromMap[string](m, "days_of_week", false),
		Timezone:    resourcedata.GetNillableValueFromMap[string](m, "timezone", false),
	}
}

// setScheduledTriggerToResourceData maps an API response to schema data. Shared by the resource read.
func setScheduledTriggerToResourceData(d *schema.ResourceData, trigger *platformclientv2.Scheduledtrigger) {
	resourcedata.SetNillableValue(d, "name", trigger.Name)
	resourcedata.SetNillableValue(d, "description", trigger.Description)
	resourcedata.SetNillableValue(d, "enabled", trigger.Enabled)
	resourcedata.SetNillableValueWithInterfaceArrayWithFunc(d, "target", trigger.Target, flattenTarget)
	resourcedata.SetNillableValueWithInterfaceArrayWithFunc(d, "schedule", trigger.Schedule, flattenSchedule)
}

func flattenTarget(target *platformclientv2.Triggertarget) []interface{} {
	if target == nil {
		return nil
	}
	targetMap := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(targetMap, "type", target.VarType)
	resourcedata.SetMapValueIfNotNil(targetMap, "id", target.Id)
	if target.WorkflowTargetSettings != nil && target.WorkflowTargetSettings.DataFormat != nil {
		targetMap["workflow_target_settings"] = []interface{}{
			map[string]interface{}{"data_format": *target.WorkflowTargetSettings.DataFormat},
		}
	}
	return []interface{}{targetMap}
}

func flattenSchedule(schedule *platformclientv2.Triggerschedule) []interface{} {
	if schedule == nil {
		return nil
	}
	m := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(m, "minutes", schedule.Minutes)
	resourcedata.SetMapValueIfNotNil(m, "hours", schedule.Hours)
	resourcedata.SetMapValueIfNotNil(m, "days_of_month", schedule.DaysOfMonth)
	resourcedata.SetMapValueIfNotNil(m, "months", schedule.Months)
	resourcedata.SetMapValueIfNotNil(m, "days_of_week", schedule.DaysOfWeek)
	resourcedata.SetMapValueIfNotNil(m, "timezone", schedule.Timezone)
	return []interface{}{m}
}
