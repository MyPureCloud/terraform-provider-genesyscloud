package routing_queue

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/lists"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/resourcedata"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

// Build Functions

func buildSdkMediaSettings(d *schema.ResourceData) *platformclientv2.Queuemediasettings {
	queueMediaSettings := &platformclientv2.Queuemediasettings{}

	mediaSettingsCall := d.Get("media_settings_call").([]interface{})
	if len(mediaSettingsCall) > 0 {
		queueMediaSettings.Call = buildSdkMediaSetting(mediaSettingsCall)
	}

	mediaSettingsCallback := d.Get("media_settings_callback").([]interface{})
	if len(mediaSettingsCallback) > 0 {
		queueMediaSettings.Callback = buildSdkMediaSettingCallback(mediaSettingsCallback)
	}

	mediaSettingsChat := d.Get("media_settings_chat").([]interface{})
	if len(mediaSettingsChat) > 0 {
		queueMediaSettings.Chat = buildSdkMediaSetting(mediaSettingsChat)
	}

	mediaSettingsEmail := d.Get("media_settings_email").([]interface{})
	if len(mediaSettingsEmail) > 0 {
		queueMediaSettings.Email = buildSdkMediaEmailSetting(mediaSettingsEmail)
	}

	if allOutboundEmailAddresses := buildSdkAllOutboundEmailAddresses(d); allOutboundEmailAddresses != nil {
		if queueMediaSettings.Email == nil {
			queueMediaSettings.Email = &platformclientv2.Emailmediasettings{}
		}
		queueMediaSettings.Email.AllOutboundEmailAddresses = allOutboundEmailAddresses
	}

	mediaSettingsMessage := d.Get("media_settings_message").([]interface{})
	if len(mediaSettingsMessage) > 0 {
		queueMediaSettings.Message = buildSdkMediaSettingsMessage(mediaSettingsMessage)
	}

	return queueMediaSettings
}

func buildSdkAcwSettings(d *schema.ResourceData) *platformclientv2.Acwsettings {
	acwWrapupPrompt := d.Get("acw_wrapup_prompt").(string)

	acwSettings := platformclientv2.Acwsettings{
		WrapupPrompt: &acwWrapupPrompt, // Set or default
	}

	// Only set timeout for certain wrapup prompt types
	if acwWrapupPrompt == "MANDATORY_TIMEOUT" || acwWrapupPrompt == "MANDATORY_FORCED_TIMEOUT" || acwWrapupPrompt == "AGENT_REQUESTED" {
		acwTimeoutMs, hasTimeout := d.GetOk("acw_timeout_ms")
		if hasTimeout {
			timeout := acwTimeoutMs.(int)
			acwSettings.TimeoutMs = &timeout
		}
	}
	return &acwSettings
}

func buildSdkDefaultScriptsMap(d *schema.ResourceData) *map[string]platformclientv2.Script {
	if scriptIds, ok := d.GetOk("default_script_ids"); ok {
		scriptMap := scriptIds.(map[string]interface{})

		results := make(map[string]platformclientv2.Script)
		for k, v := range scriptMap {
			scriptID := v.(string)
			results[k] = platformclientv2.Script{Id: &scriptID}
		}
		return &results
	}
	return nil
}

func buildSdkDirectRouting(d *schema.ResourceData) *platformclientv2.Directrouting {
	directRouting := d.Get("direct_routing").([]interface{})
	if len(directRouting) > 0 {
		settingsMap := directRouting[0].(map[string]interface{})

		agentWaitSeconds := settingsMap["agent_wait_seconds"].(int)
		waitForAgent := settingsMap["wait_for_agent"].(bool)

		callUseAgentAddressOutbound := settingsMap["call_use_agent_address_outbound"].(bool)
		callSettings := &platformclientv2.Directroutingmediasettings{
			UseAgentAddressOutbound: &callUseAgentAddressOutbound,
		}

		emailUseAgentAddressOutbound := settingsMap["email_use_agent_address_outbound"].(bool)
		emailSettings := &platformclientv2.Directroutingmediasettings{
			UseAgentAddressOutbound: &emailUseAgentAddressOutbound,
		}

		messageUseAgentAddressOutbound := settingsMap["message_use_agent_address_outbound"].(bool)
		messageSettings := &platformclientv2.Directroutingmediasettings{
			UseAgentAddressOutbound: &messageUseAgentAddressOutbound,
		}

		sdkDirectRouting := &platformclientv2.Directrouting{
			CallMediaSettings:    callSettings,
			EmailMediaSettings:   emailSettings,
			MessageMediaSettings: messageSettings,
			WaitForAgent:         &waitForAgent,
			AgentWaitSeconds:     &agentWaitSeconds,
		}

		if backUpQueueId, ok := settingsMap["backup_queue_id"].(string); ok && backUpQueueId != "" {
			sdkDirectRouting.BackupQueueId = &backUpQueueId
		}

		return sdkDirectRouting
	}
	return nil
}

func buildAgentOwnedRouting(routing []interface{}) *platformclientv2.Agentownedrouting {
	settingsMap := routing[0].(map[string]interface{})
	return &platformclientv2.Agentownedrouting{
		EnableAgentOwnedCallbacks:  platformclientv2.Bool(settingsMap["enable_agent_owned_callbacks"].(bool)),
		MaxOwnedCallbackDelayHours: platformclientv2.Int(settingsMap["max_owned_callback_delay_hours"].(int)),
		MaxOwnedCallbackHours:      platformclientv2.Int(settingsMap["max_owned_callback_hours"].(int)),
	}
}

func buildSdkMediaEmailSetting(settings []interface{}) *platformclientv2.Emailmediasettings {
	if len(settings) == 0 {
		return nil
	}
	settingsMap, ok := settings[0].(map[string]interface{})
	if !ok {
		return nil
	}

	emailSetting := &platformclientv2.Emailmediasettings{
		AlertingTimeoutSeconds: platformclientv2.Int(settingsMap["alerting_timeout_sec"].(int)),
		EnableAutoAnswer:       platformclientv2.Bool(settingsMap["enable_auto_answer"].(bool)),
		ServiceLevel: &platformclientv2.Servicelevel{
			Percentage: platformclientv2.Float64(settingsMap["service_level_percentage"].(float64)),
			DurationMs: platformclientv2.Int(settingsMap["service_level_duration_ms"].(int)),
		},
	}

	emailSetting.AutoAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "auto_answer_alert_tone_seconds", false)
	emailSetting.ManualAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "manual_answer_alert_tone_seconds", false)

	return emailSetting
}

func buildSdkMediaSetting(settings []interface{}) *platformclientv2.Mediasettings {
	if settings == nil {
		return nil
	}
	settingsMap, ok := settings[0].(map[string]interface{})
	if !ok {
		return nil
	}

	mediaSetting := &platformclientv2.Mediasettings{
		// enable_auto_answer has a schema default of false, so it is always sent.
		EnableAutoAnswer: platformclientv2.Bool(settingsMap["enable_auto_answer"].(bool)),
	}

	// These fields are documented as optional. Only send them when the user
	// actually set a non-zero value; otherwise omit them so the API applies its
	// defaults instead of rejecting zero values (e.g. serviceLevel.durationMs
	// must be >= 1000). See GitHub issue #2597.
	mediaSetting.AlertingTimeoutSeconds = resourcedata.GetNillableValueFromMap[int](settingsMap, "alerting_timeout_sec", false)

	serviceLevelPercentage := resourcedata.GetNillableValueFromMap[float64](settingsMap, "service_level_percentage", false)
	serviceLevelDurationMs := resourcedata.GetNillableValueFromMap[int](settingsMap, "service_level_duration_ms", false)
	if serviceLevelPercentage != nil || serviceLevelDurationMs != nil {
		mediaSetting.ServiceLevel = &platformclientv2.Servicelevel{
			Percentage: serviceLevelPercentage,
			DurationMs: serviceLevelDurationMs,
		}
	}

	mediaSetting.AutoAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "auto_answer_alert_tone_seconds", false)
	mediaSetting.ManualAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "manual_answer_alert_tone_seconds", false)

	return mediaSetting
}

func buildSdkMediaSettingsMessage(settings []any) *platformclientv2.Messagemediasettings {
	if len(settings) == 0 {
		return nil
	}
	settingsMap, ok := settings[0].(map[string]any)
	if !ok {
		return nil
	}

	var messageMediaSettings platformclientv2.Messagemediasettings

	if v, ok := settingsMap["alerting_timeout_sec"].(int); ok {
		messageMediaSettings.AlertingTimeoutSeconds = &v
	}

	if v, ok := settingsMap["enable_auto_answer"].(bool); ok {
		messageMediaSettings.EnableAutoAnswer = &v
	}

	if v, ok := settingsMap["service_level_percentage"].(float64); ok {
		messageMediaSettings.ServiceLevel = &platformclientv2.Servicelevel{
			Percentage: &v,
		}
	}
	if v, ok := settingsMap["service_level_duration_ms"].(int); ok {
		if messageMediaSettings.ServiceLevel != nil {
			messageMediaSettings.ServiceLevel.DurationMs = &v
		} else {
			messageMediaSettings.ServiceLevel = &platformclientv2.Servicelevel{
				DurationMs: &v,
			}
		}
	}

	if subTypeSettingsList, ok := settingsMap["sub_type_settings"].([]interface{}); ok {
		messageMediaSettings.SubTypeSettings = buildSubTypeSettings(subTypeSettingsList)
	}

	// The API only accepts EnableInactivityTimeout when set to true.
	// Sending false explicitly causes a 400 error, so we only set EnableInactivityTimeout if the value is true.
	if v, ok := settingsMap["enable_inactivity_timeout"].(bool); ok && v {
		messageMediaSettings.EnableInactivityTimeout = &v
	}

	if inactivityTimeoutSettings, ok := settingsMap["inactivity_timeout_settings"].([]interface{}); ok {
		messageMediaSettings.InactivityTimeoutSettings = buildInactivityTimeoutSettings(inactivityTimeoutSettings)
	}

	return &messageMediaSettings
}

func buildInactivityTimeoutSettings(settings []interface{}) *platformclientv2.Inactivitytimeoutsettings {
	if len(settings) == 0 {
		return nil
	}
	settingsMap, ok := settings[0].(map[string]interface{})
	if !ok {
		return nil
	}

	var inactivityTimeoutSettings platformclientv2.Inactivitytimeoutsettings

	if timeoutSeconds, ok := settingsMap["timeout_seconds"].(int); ok {
		inactivityTimeoutSettings.TimeoutSeconds = &timeoutSeconds
	}

	if actionType, ok := settingsMap["action_type"].(string); ok {
		inactivityTimeoutSettings.ActionType = &actionType
	}

	if flowId, ok := settingsMap["flow_id"].(string); ok && flowId != "" {
		inactivityTimeoutSettings.FlowId = &platformclientv2.Domainentityref{Id: platformclientv2.String(flowId)}
	}

	return &inactivityTimeoutSettings
}

func buildSdkMediaSettingCallback(settings []interface{}) *platformclientv2.Callbackmediasettings {
	if len(settings) == 0 {
		return nil
	}
	settingsMap, mapOk := settings[0].(map[string]interface{})
	if !mapOk {
		return nil
	}

	var callbackSettings platformclientv2.Callbackmediasettings

	// service_level_percentage / _duration_ms are optional. Only send them when
	// the user set a non-zero value; otherwise omit serviceLevel so the API
	// applies its defaults instead of rejecting zero values (percentage must be
	// >= 0.01, durationMs must be >= 1000). See GitHub issue #2597.
	serviceLevelPercentage := resourcedata.GetNillableValueFromMap[float64](settingsMap, "service_level_percentage", false)
	serviceLevelDurationMs := resourcedata.GetNillableValueFromMap[int](settingsMap, "service_level_duration_ms", false)
	if serviceLevelPercentage != nil || serviceLevelDurationMs != nil {
		callbackSettings.ServiceLevel = &platformclientv2.Servicelevel{
			Percentage: serviceLevelPercentage,
			DurationMs: serviceLevelDurationMs,
		}
	}

	// alerting_timeout_sec is optional (API requires >= 7 when present). Omit it
	// when unset/zero rather than sending 0. See GitHub issue #2597.
	callbackSettings.AlertingTimeoutSeconds = resourcedata.GetNillableValueFromMap[int](settingsMap, "alerting_timeout_sec", false)
	callbackSettings.EnableAutoAnswer = resourcedata.GetNillableValueFromMap[bool](settingsMap, "enable_auto_answer", true)
	callbackSettings.AutoEndDelaySeconds = resourcedata.GetNillableValueFromMap[int](settingsMap, "auto_end_delay_seconds", true)
	callbackSettings.AutoDialDelaySeconds = resourcedata.GetNillableValueFromMap[int](settingsMap, "auto_dial_delay_seconds", true)
	callbackSettings.EnableAutoDialAndEnd = resourcedata.GetNillableValueFromMap[bool](settingsMap, "enable_auto_dial_and_end", true)
	callbackSettings.Mode = resourcedata.GetNillableValueFromMap[string](settingsMap, "mode", false)
	// Only send the alert-tone values when the user set a non-zero value.
	// Sending 0 causes the callback "Audio Duration" option to be enabled in
	// Genesys Cloud with no way to turn it off. See GitHub issue #2597.
	callbackSettings.AutoAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "auto_answer_alert_tone_seconds", false)
	callbackSettings.ManualAnswerAlertToneSeconds = resourcedata.GetNillableValueFromMap[float64](settingsMap, "manual_answer_alert_tone_seconds", false)
	callbackSettings.PacingModifier = resourcedata.GetNillableValueFromMap[float64](settingsMap, "pacing_modifier", false)
	callbackSettings.LiveVoiceReactionType = resourcedata.GetNillableValueFromMap[string](settingsMap, "live_voice_reaction_type", false)
	callbackSettings.LiveVoiceFlow = util.GetNillableDomainEntityRefFromMap(settingsMap, "live_voice_flow_id")
	callbackSettings.AnsweringMachineReactionType = resourcedata.GetNillableValueFromMap[string](settingsMap, "answering_machine_reaction_type", false)
	callbackSettings.AnsweringMachineFlow = util.GetNillableDomainEntityRefFromMap(settingsMap, "answering_machine_flow_id")
	callbackSettings.MaxRetryCount = resourcedata.GetNillableValueFromMap[int](settingsMap, "max_retry_count", false)
	callbackSettings.RetryDelaySeconds = resourcedata.GetNillableValueFromMap[int](settingsMap, "retry_delay_seconds", false)
	callbackSettings.EdgeGroup = util.GetNillableDomainEntityRefFromMap(settingsMap, "edge_group_id")
	callbackSettings.Site = util.GetNillableDomainEntityRefFromMap(settingsMap, "site_id")
	// enable_agent_reservation has a schema Default of false, so, like enable_auto_dial_and_end
	// above, an explicit/defaulted false must still be sent rather than treated as unset.
	callbackSettings.EnableAgentReservation = resourcedata.GetNillableValueFromMap[bool](settingsMap, "enable_agent_reservation", true)
	// max_callback_delay_hours has no schema Default and its valid range (1-720) excludes 0, so,
	// like max_retry_count above, a 0 can only mean "unset" and is safely omitted.
	callbackSettings.MaxCallbackDelayHours = resourcedata.GetNillableValueFromMap[int](settingsMap, "max_callback_delay_hours", false)

	return &callbackSettings
}

func buildSubTypeSettings(subTypeList []interface{}) *map[string]platformclientv2.Messagesubtypesettings {

	returnObj := make(map[string]platformclientv2.Messagesubtypesettings)

	for _, subTypeItem := range subTypeList {
		if subTypeItem == nil {
			continue
		}
		subTypeMap := subTypeItem.(map[string]interface{})
		mediaType := subTypeMap["media_type"].(string)
		enableAutoAnswer := subTypeMap["enable_auto_answer"].(bool)
		subTypeSetting := platformclientv2.Messagesubtypesettings{
			EnableAutoAnswer: &enableAutoAnswer,
		}
		// The API only accepts EnableInactivityTimeout when set to true.
		// Sending false explicitly causes a 400 error, so we only set EnableInactivityTimeout if the value is true.
		if v, ok := subTypeMap["enable_inactivity_timeout"].(bool); ok && v {
			subTypeSetting.EnableInactivityTimeout = &v
		}
		returnObj[mediaType] = subTypeSetting
	}

	if len(returnObj) > 0 {
		return &returnObj
	}
	return nil

}

func buildCannedResponseLibraries(d *schema.ResourceData) *platformclientv2.Cannedresponselibraries {
	var cannedResponseSdk platformclientv2.Cannedresponselibraries
	cannedResponseList := d.Get("canned_response_libraries").([]interface{})
	if len(cannedResponseList) > 0 {
		cannedResponseMap := cannedResponseList[0].(map[string]interface{})
		resourcedata.BuildSDKStringValueIfNotNil(&cannedResponseSdk.Mode, cannedResponseMap, "mode")
		if libraryIds, exists := cannedResponseMap["library_ids"].(*schema.Set); exists {
			libraryIdList := lists.InterfaceListToStrings(libraryIds.List())
			cannedResponseSdk.LibraryIds = &libraryIdList
		}
		return &cannedResponseSdk
	}
	return nil
}

func buildSdkRoutingRules(d *schema.ResourceData) *[]platformclientv2.Routingrule {
	var routingRules []platformclientv2.Routingrule
	if configRoutingRules, ok := d.GetOk("routing_rules"); ok {
		for _, configRule := range configRoutingRules.([]interface{}) {
			ruleSettings, ok := configRule.(map[string]interface{})
			if !ok {
				continue
			}
			var sdkRule platformclientv2.Routingrule

			resourcedata.BuildSDKStringValueIfNotNil(&sdkRule.Operator, ruleSettings, "operator")
			if threshold, ok := ruleSettings["threshold"]; ok {
				v := threshold.(int)
				sdkRule.Threshold = &v
			}
			if waitSeconds, ok := ruleSettings["wait_seconds"].(float64); ok {
				sdkRule.WaitSeconds = &waitSeconds
			}

			routingRules = append(routingRules, sdkRule)
		}
	}
	return &routingRules
}

func buildSdkConditionalGroupRouting(d *schema.ResourceData) (*platformclientv2.Conditionalgrouprouting, diag.Diagnostics) {
	cgrRules, ok := d.Get("conditional_group_routing_rules").([]interface{})
	if !ok || len(cgrRules) == 0 {
		return nil, nil
	}

	var sdkCGRRules []platformclientv2.Conditionalgrouproutingrule

	for i, rule := range cgrRules {
		ruleSettings, ok := rule.(map[string]interface{})
		if !ok {
			continue
		}
		var sdkCGRRule platformclientv2.Conditionalgrouproutingrule

		if waitSeconds, ok := ruleSettings["wait_seconds"].(int); ok {
			sdkCGRRule.WaitSeconds = &waitSeconds
		}

		resourcedata.BuildSDKStringValueIfNotNil(&sdkCGRRule.Operator, ruleSettings, "operator")
		resourcedata.BuildSDKStringValueIfNotNil(&sdkCGRRule.Metric, ruleSettings, "metric")

		if conditionValue, ok := ruleSettings["condition_value"].(float64); ok {
			sdkCGRRule.ConditionValue = &conditionValue
		}

		if queueId, ok := ruleSettings["queue_id"].(string); ok && queueId != "" {
			if i == 0 {
				return nil, util.BuildDiagnosticError(ResourceType, "For rule 1, queue_id is always assumed to be the current queue, so queue id should not be specified", fmt.Errorf("queue id is not nil"))
			}
			sdkCGRRule.Queue = &platformclientv2.Domainentityref{Id: &queueId}
		}

		if memberGroupSet, ok := ruleSettings["groups"].(*schema.Set); ok {
			sdkCGRRule.Groups = BuildCGRGroups(memberGroupSet)
		}
		sdkCGRRules = append(sdkCGRRules, sdkCGRRule)
	}

	return &platformclientv2.Conditionalgrouprouting{Rules: &sdkCGRRules}, nil
}

func BuildCGRGroups(groups *schema.Set) *[]platformclientv2.Membergroup {
	groupList := groups.List()
	if len(groupList) == 0 {
		return nil
	}

	sdkMemberGroups := make([]platformclientv2.Membergroup, 0)
	for _, group := range groupList {
		groupMap, ok := group.(map[string]interface{})
		if !ok {
			continue
		}

		sdkGroup := platformclientv2.Membergroup{
			Id:      platformclientv2.String(groupMap["member_group_id"].(string)),
			VarType: platformclientv2.String(groupMap["member_group_type"].(string)),
		}

		sdkMemberGroups = append(sdkMemberGroups, sdkGroup)
	}

	return &sdkMemberGroups
}

func buildMemberGroupList(d *schema.ResourceData, groupKey string, groupType string) *[]platformclientv2.Membergroup {
	var memberGroups []platformclientv2.Membergroup
	if mg, ok := d.GetOk(groupKey); ok {

		for _, mgId := range mg.(*schema.Set).List() {
			id := mgId.(string)

			memberGroup := &platformclientv2.Membergroup{Id: &id, VarType: &groupType}
			memberGroups = append(memberGroups, *memberGroup)
		}
	}

	return &memberGroups
}

func BuildCgaSimpleMetric(simpleMetric []interface{}) *platformclientv2.Conditionalgroupactivationsimplemetric {
	var sdkSimpleMetric platformclientv2.Conditionalgroupactivationsimplemetric

	for _, simpleMetricElement := range simpleMetric {
		simpleMetricMap, ok := simpleMetricElement.(map[string]interface{})
		if !ok {
			log.Print("Incoming CGA condition does not contain a simple_metric object.")
			continue
		}

		resourcedata.BuildSDKStringValueIfNotNil(&sdkSimpleMetric.Metric, simpleMetricMap, "metric")
		if queueId, ok := simpleMetricMap["queue_id"].(string); ok && queueId != "" {
			sdkSimpleMetric.Queue = &platformclientv2.Domainentityref{Id: &queueId}
		}
	}

	return &sdkSimpleMetric
}

func BuildCgaConditions(condition []interface{}) *[]platformclientv2.Conditionalgroupactivationcondition {
	var sdkConditions []platformclientv2.Conditionalgroupactivationcondition

	for _, conditionElement := range condition {
		var sdkCondition platformclientv2.Conditionalgroupactivationcondition

		conditionMap, ok := conditionElement.(map[string]interface{})
		if !ok {
			continue
		}

		resourcedata.BuildSDKInterfaceArrayValueIfNotNil(&sdkCondition.SimpleMetric, conditionMap, "simple_metric", BuildCgaSimpleMetric)
		resourcedata.BuildSDKStringValueIfNotNil(&sdkCondition.Operator, conditionMap, "operator")

		if value, ok := conditionMap["value"]; ok {
			switch v := value.(type) {
			case float64:
				sdkCondition.Value = &v
			case int:
				floatVal := float64(v)
				sdkCondition.Value = &floatVal
			}
		}

		sdkConditions = append(sdkConditions, sdkCondition)
	}

	return &sdkConditions
}

func BuildCgaGroups(memberGroups []interface{}) *[]platformclientv2.Membergroup {
	var sdkMemberGroups []platformclientv2.Membergroup

	for _, memberGroupElement := range memberGroups {
		var sdkMemberGroup platformclientv2.Membergroup

		memberGroupMap, ok := memberGroupElement.(map[string]interface{})
		if !ok {
			continue
		}

		resourcedata.BuildSDKStringValueIfNotNil(&sdkMemberGroup.Id, memberGroupMap, "member_group_id")
		resourcedata.BuildSDKStringValueIfNotNil(&sdkMemberGroup.VarType, memberGroupMap, "member_group_type")

		sdkMemberGroups = append(sdkMemberGroups, sdkMemberGroup)
	}

	return &sdkMemberGroups
}

func BuildCgaPilotRule(pilotRule []interface{}) *platformclientv2.Conditionalgroupactivationpilotrule {
	var sdkPilotRule platformclientv2.Conditionalgroupactivationpilotrule

	for _, pilotRuleElement := range pilotRule {
		pilotRuleMap, ok := pilotRuleElement.(map[string]interface{})
		if !ok {
			continue
		}

		resourcedata.BuildSDKStringValueIfNotNil(&sdkPilotRule.ConditionExpression, pilotRuleMap, "condition_expression")
		resourcedata.BuildSDKInterfaceArrayValueIfNotNil(&sdkPilotRule.Conditions, pilotRuleMap, "conditions", BuildCgaConditions)
	}

	// Empty block or omitted attributes yield a non-nil *struct with all API fields unset. Sending that
	// as pilotRule can trigger platform NPEs
	exprEmpty := sdkPilotRule.ConditionExpression == nil || *sdkPilotRule.ConditionExpression == ""
	condMeaningful := sdkPilotRule.Conditions != nil && len(*sdkPilotRule.Conditions) > 0
	if exprEmpty && !condMeaningful {
		return nil
	}

	return &sdkPilotRule
}

func BuildCgaNumberedRules(rules []interface{}) *[]platformclientv2.Conditionalgroupactivationrule {
	var sdkRules []platformclientv2.Conditionalgroupactivationrule

	for _, ruleElement := range rules {
		var sdkRule platformclientv2.Conditionalgroupactivationrule
		ruleMap, ok := ruleElement.(map[string]interface{})
		if !ok {
			continue
		}

		resourcedata.BuildSDKStringValueIfNotNil(&sdkRule.ConditionExpression, ruleMap, "condition_expression")
		resourcedata.BuildSDKInterfaceArrayValueIfNotNil(&sdkRule.Conditions, ruleMap, "conditions", BuildCgaConditions)

		// groups is a TypeSet, so extract via *schema.Set and convert to []interface{} for BuildCgaGroups
		if groupsVal, ok := ruleMap["groups"]; ok && groupsVal != nil {
			if groupsSet, ok := groupsVal.(*schema.Set); ok {
				groups := BuildCgaGroups(groupsSet.List())
				sdkRule.Groups = groups
			} else if groupsList, ok := groupsVal.([]interface{}); ok {
				// Fallback for cases where groups comes as []interface{} (e.g., during tests)
				groups := BuildCgaGroups(groupsList)
				sdkRule.Groups = groups
			}
		}

		sdkRules = append(sdkRules, sdkRule)
	}

	return &sdkRules
}

func BuildSdkConditionalGroupActivation(d *schema.ResourceData) *platformclientv2.Conditionalgroupactivation {
	cga, ok := d.GetOk("conditional_group_activation")
	if !ok {
		return nil
	}

	var sdkCga platformclientv2.Conditionalgroupactivation

	cgaArray := cga.([]interface{})
	for _, cgaEntry := range cgaArray {
		cgaMap, ok := cgaEntry.(map[string]interface{})
		if !ok {
			continue
		}

		resourcedata.BuildSDKInterfaceArrayValueIfNotNil(&sdkCga.PilotRule, cgaMap, "pilot_rule", BuildCgaPilotRule)
		resourcedata.BuildSDKInterfaceArrayValueIfNotNil(&sdkCga.Rules, cgaMap, "rules", BuildCgaNumberedRules)
	}

	return &sdkCga
}

func buildSdkBullseyeSettings(d *schema.ResourceData) *platformclientv2.Bullseye {
	if configRings, ok := d.GetOk("bullseye_rings"); ok {
		var sdkRings []platformclientv2.Ring

		for _, configRing := range configRings.([]interface{}) {
			ringSettings, ok := configRing.(map[string]interface{})
			if !ok {
				continue
			}
			var sdkRing platformclientv2.Ring

			if waitSeconds, ok := ringSettings["expansion_timeout_seconds"].(float64); ok {
				sdkRing.ExpansionCriteria = &[]platformclientv2.Expansioncriterium{
					{
						VarType:   &bullseyeExpansionTypeTimeout,
						Threshold: &waitSeconds,
					},
				}
			}

			if skillsToRemove, ok := ringSettings["skills_to_remove"]; ok {
				skillIds := skillsToRemove.(*schema.Set).List()
				if len(skillIds) > 0 {
					sdkSkillsToRemove := make([]platformclientv2.Skillstoremove, len(skillIds))
					for i, id := range skillIds {
						skillID := id.(string)
						sdkSkillsToRemove[i] = platformclientv2.Skillstoremove{
							Id: &skillID,
						}
					}
					sdkRing.Actions = &platformclientv2.Actions{
						SkillsToRemove: &sdkSkillsToRemove,
					}
				}
			}

			if memberGroups, ok := ringSettings["member_groups"]; ok {
				memberGroupList := memberGroups.(*schema.Set).List()
				if len(memberGroupList) > 0 {

					sdkMemberGroups := make([]platformclientv2.Membergroup, len(memberGroupList))
					for i, memberGroup := range memberGroupList {
						settingsMap := memberGroup.(map[string]interface{})
						memberGroupID := settingsMap["member_group_id"].(string)
						memberGroupType := settingsMap["member_group_type"].(string)

						sdkMemberGroups[i] = platformclientv2.Membergroup{
							Id:      &memberGroupID,
							VarType: &memberGroupType,
						}
					}
					sdkRing.MemberGroups = &sdkMemberGroups
				}
			}
			sdkRings = append(sdkRings, sdkRing)
		}

		return &platformclientv2.Bullseye{Rings: &sdkRings}
	}
	return nil
}

func buildSdkQueueMessagingAddresses(d *schema.ResourceData) *platformclientv2.Queuemessagingaddresses {
	var messagingAddresses platformclientv2.Queuemessagingaddresses

	if _, ok := d.GetOk("outbound_messaging_sms_address_id"); ok {
		messagingAddresses.SmsAddress = util.BuildSdkDomainEntityRef(d, "outbound_messaging_sms_address_id")
	}

	if _, ok := d.GetOk("outbound_messaging_whatsapp_recipient_id"); ok {
		messagingAddresses.WhatsAppRecipient = util.BuildSdkDomainEntityRef(d, "outbound_messaging_whatsapp_recipient_id")

	}
	if _, ok := d.GetOk("outbound_messaging_open_messaging_recipient_id"); ok {
		messagingAddresses.OpenMessagingRecipient = util.BuildSdkDomainEntityRef(d, "outbound_messaging_open_messaging_recipient_id")
	}

	return &messagingAddresses
}

func buildSdkQueueEmailAddress(d *schema.ResourceData) *platformclientv2.Queueemailaddress {
	outboundEmailAddress := d.Get("outbound_email_address").([]interface{})
	if len(outboundEmailAddress) > 0 {
		settingsMap := outboundEmailAddress[0].(map[string]interface{})

		inboundRoute := &platformclientv2.Inboundroute{
			Id: platformclientv2.String(settingsMap["route_id"].(string)),
		}
		return &platformclientv2.Queueemailaddress{
			Domain: &platformclientv2.Domainentityref{Id: platformclientv2.String(settingsMap["domain_id"].(string))},
			Route:  &inboundRoute,
		}
	}
	return nil
}

func buildSdkAllOutboundEmailAddresses(d *schema.ResourceData) *[]platformclientv2.Queueemailaddress {
	allOutboundEmailAddresses, ok := d.GetOk("all_outbound_email_addresses")
	if !ok {
		return nil
	}

	addressList := allOutboundEmailAddresses.([]interface{})
	emailAddresses := make([]platformclientv2.Queueemailaddress, 0, len(addressList))
	for _, address := range addressList {
		settingsMap, ok := address.(map[string]interface{})
		if !ok {
			continue
		}

		inboundRoute := &platformclientv2.Inboundroute{
			Id: platformclientv2.String(settingsMap["route_id"].(string)),
		}
		emailAddresses = append(emailAddresses, platformclientv2.Queueemailaddress{
			Domain: &platformclientv2.Domainentityref{Id: platformclientv2.String(settingsMap["domain_id"].(string))},
			Route:  &inboundRoute,
		})
	}

	return &emailAddresses
}

func constructAgentOwnedRouting(d *schema.ResourceData) *platformclientv2.Agentownedrouting {
	if agentOwnedRouting, ok := d.Get("agent_owned_routing").([]interface{}); ok {
		if len(agentOwnedRouting) > 0 {
			return buildAgentOwnedRouting(agentOwnedRouting)
		}
	}
	return nil
}

// Flatten Functions

func flattenMediaEmailSetting(settings *platformclientv2.Emailmediasettings) []interface{} {
	settingsMap := make(map[string]interface{})

	settingsMap["alerting_timeout_sec"] = *settings.AlertingTimeoutSeconds
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_answer", settings.EnableAutoAnswer)
	settingsMap["service_level_percentage"] = *settings.ServiceLevel.Percentage
	settingsMap["service_level_duration_ms"] = *settings.ServiceLevel.DurationMs
	resourcedata.SetMapValueIfNotNil(settingsMap, "auto_answer_alert_tone_seconds", settings.AutoAnswerAlertToneSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "manual_answer_alert_tone_seconds", settings.ManualAnswerAlertToneSeconds)
	return []interface{}{settingsMap}
}

func flattenMediaSetting(settings *platformclientv2.Mediasettings) []interface{} {
	settingsMap := make(map[string]interface{})

	resourcedata.SetMapValueIfNotNil(settingsMap, "alerting_timeout_sec", settings.AlertingTimeoutSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_answer", settings.EnableAutoAnswer)
	if settings.ServiceLevel != nil {
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_percentage", settings.ServiceLevel.Percentage)
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_duration_ms", settings.ServiceLevel.DurationMs)
	}
	resourcedata.SetMapValueIfNotNil(settingsMap, "auto_answer_alert_tone_seconds", settings.AutoAnswerAlertToneSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "manual_answer_alert_tone_seconds", settings.ManualAnswerAlertToneSeconds)
	return []interface{}{settingsMap}
}

func flattenMediaSettingsMessagePreserveOrder(settings *platformclientv2.Messagemediasettings, configOrder []interface{}) []any {
	if settings == nil {
		return nil
	}
	settingsMap := make(map[string]any)

	resourcedata.SetMapValueIfNotNil(settingsMap, "alerting_timeout_sec", settings.AlertingTimeoutSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_answer", settings.EnableAutoAnswer)
	if settings.ServiceLevel != nil {
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_percentage", settings.ServiceLevel.Percentage)
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_duration_ms", settings.ServiceLevel.DurationMs)
	}
	if settings.SubTypeSettings != nil {
		settingsMap["sub_type_settings"] = flattenSubTypeSettingsWithOrder(*settings.SubTypeSettings, configOrder)
	}

	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_inactivity_timeout", settings.EnableInactivityTimeout)

	if settings.InactivityTimeoutSettings != nil {
		settingsMap["inactivity_timeout_settings"] = flattenInactivityTimeoutSettings(settings.InactivityTimeoutSettings)
	}

	return []any{settingsMap}
}

func flattenMediaSettingsMessage(settings *platformclientv2.Messagemediasettings) []any {
	if settings == nil {
		return nil
	}
	settingsMap := make(map[string]any)

	resourcedata.SetMapValueIfNotNil(settingsMap, "alerting_timeout_sec", settings.AlertingTimeoutSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_answer", settings.EnableAutoAnswer)
	if settings.ServiceLevel != nil {
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_percentage", settings.ServiceLevel.Percentage)
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_duration_ms", settings.ServiceLevel.DurationMs)
	}
	if settings.SubTypeSettings != nil {
		settingsMap["sub_type_settings"] = flattenSubTypeSettings(*settings.SubTypeSettings)
	}

	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_inactivity_timeout", settings.EnableInactivityTimeout)

	if settings.InactivityTimeoutSettings != nil {
		settingsMap["inactivity_timeout_settings"] = flattenInactivityTimeoutSettings(settings.InactivityTimeoutSettings)
	}

	return []any{settingsMap}
}

func flattenInactivityTimeoutSettings(settings *platformclientv2.Inactivitytimeoutsettings) []interface{} {
	if settings == nil {
		return nil
	}
	settingsMap := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(settingsMap, "timeout_seconds", settings.TimeoutSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "action_type", settings.ActionType)
	resourcedata.SetMapReferenceValueIfNotNil(settingsMap, "flow_id", settings.FlowId)
	return []interface{}{settingsMap}
}

func flattenSubTypeSettings(subType map[string]platformclientv2.Messagesubtypesettings) []interface{} {
	if subType == nil {
		return nil
	}

	subTypeList := make([]interface{}, 0, len(subType))
	for key, value := range subType {
		subTypeMap := make(map[string]interface{})
		resourcedata.SetMapValueIfNotNil(subTypeMap, "media_type", &key)
		resourcedata.SetMapValueIfNotNil(subTypeMap, "enable_auto_answer", value.EnableAutoAnswer)
		resourcedata.SetMapValueIfNotNil(subTypeMap, "enable_inactivity_timeout", value.EnableInactivityTimeout)
		subTypeList = append(subTypeList, subTypeMap)
	}
	return subTypeList
}

func flattenSubTypeSettingsWithOrder(subType map[string]platformclientv2.Messagesubtypesettings, configOrder []interface{}) []interface{} {
	if subType == nil {
		return nil
	}

	// Build a map of media_type -> flattened settings from the API response
	apiMap := make(map[string]map[string]interface{})
	for key, value := range subType {
		subTypeMap := make(map[string]interface{})
		resourcedata.SetMapValueIfNotNil(subTypeMap, "media_type", &key)
		resourcedata.SetMapValueIfNotNil(subTypeMap, "enable_auto_answer", value.EnableAutoAnswer)
		resourcedata.SetMapValueIfNotNil(subTypeMap, "enable_inactivity_timeout", value.EnableInactivityTimeout)
		apiMap[key] = subTypeMap
	}

	// If we have config order, preserve it — only return items that are in the config
	if len(configOrder) > 0 {
		result := make([]interface{}, 0, len(configOrder))

		// Return items in the config's order, using API values
		for _, item := range configOrder {
			if m, ok := item.(map[string]interface{}); ok {
				if mediaType, ok := m["media_type"].(string); ok {
					if apiItem, exists := apiMap[mediaType]; exists {
						result = append(result, apiItem)
					} else {
						// Item is in config but not in API response — keep config values
						result = append(result, m)
					}
				}
			}
		}

		return result
	}

	// No config order available, return all API items in sorted order
	keys := make([]string, 0, len(subType))
	for key := range subType {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	subTypeList := make([]interface{}, 0, len(subType))
	for _, key := range keys {
		subTypeList = append(subTypeList, apiMap[key])
	}
	return subTypeList
}

func flattenCannedResponse(cannedResponse *platformclientv2.Cannedresponselibraries) []interface{} {
	if cannedResponse == nil {
		return nil
	}
	cannedResponseList := make([]interface{}, 0)
	cannedResponseMap := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(cannedResponseMap, "mode", cannedResponse.Mode)
	if cannedResponse.LibraryIds != nil {
		cannedResponseMap["library_ids"] = lists.StringListToSet(*cannedResponse.LibraryIds)
	}
	cannedResponseList = append(cannedResponseList, cannedResponseMap)

	return cannedResponseList
}

func flattenDefaultScripts(sdkScripts map[string]platformclientv2.Script) map[string]interface{} {
	if len(sdkScripts) == 0 {
		return nil
	}

	results := make(map[string]interface{})
	for k, v := range sdkScripts {
		results[k] = *v.Id
	}
	return results
}

func flattenDirectRouting(settings *platformclientv2.Directrouting) []interface{} {
	settingsMap := make(map[string]interface{})

	if settings.BackupQueueId != nil {
		settingsMap["backup_queue_id"] = *settings.BackupQueueId
	}
	if settings.AgentWaitSeconds != nil {
		settingsMap["agent_wait_seconds"] = *settings.AgentWaitSeconds
	}
	if settings.WaitForAgent != nil {
		settingsMap["wait_for_agent"] = *settings.WaitForAgent
	}

	if settings.CallMediaSettings != nil {
		callSettings := *settings.CallMediaSettings
		settingsMap["call_use_agent_address_outbound"] = *callSettings.UseAgentAddressOutbound
	}
	if settings.EmailMediaSettings != nil {
		emailSettings := *settings.EmailMediaSettings
		settingsMap["email_use_agent_address_outbound"] = *emailSettings.UseAgentAddressOutbound
	}
	if settings.MessageMediaSettings != nil {
		messageSettings := *settings.MessageMediaSettings
		settingsMap["message_use_agent_address_outbound"] = *messageSettings.UseAgentAddressOutbound
	}

	return []interface{}{settingsMap}
}

func flattenAgentOwnedRouting(settings *platformclientv2.Agentownedrouting) []interface{} {
	settingsMap := make(map[string]interface{})

	settingsMap["max_owned_callback_delay_hours"] = *settings.MaxOwnedCallbackDelayHours
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_agent_owned_callbacks", settings.EnableAgentOwnedCallbacks)
	settingsMap["max_owned_callback_hours"] = *settings.MaxOwnedCallbackHours

	return []interface{}{settingsMap}
}

func flattenMediaSettingCallback(settings *platformclientv2.Callbackmediasettings) []interface{} {
	settingsMap := make(map[string]interface{})

	resourcedata.SetMapValueIfNotNil(settingsMap, "alerting_timeout_sec", settings.AlertingTimeoutSeconds)
	if settings.ServiceLevel != nil {
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_percentage", settings.ServiceLevel.Percentage)
		resourcedata.SetMapValueIfNotNil(settingsMap, "service_level_duration_ms", settings.ServiceLevel.DurationMs)
	}
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_answer", settings.EnableAutoAnswer)
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_auto_dial_and_end", settings.EnableAutoDialAndEnd)
	resourcedata.SetMapValueIfNotNil(settingsMap, "auto_end_delay_seconds", settings.AutoEndDelaySeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "auto_dial_delay_seconds", settings.AutoDialDelaySeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "mode", settings.Mode)
	resourcedata.SetMapValueIfNotNil(settingsMap, "auto_answer_alert_tone_seconds", settings.AutoAnswerAlertToneSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "manual_answer_alert_tone_seconds", settings.ManualAnswerAlertToneSeconds)
	resourcedata.SetMapValueIfNotNil(settingsMap, "pacing_modifier", settings.PacingModifier)
	resourcedata.SetMapValueIfNotNil(settingsMap, "live_voice_reaction_type", settings.LiveVoiceReactionType)
	resourcedata.SetMapReferenceValueIfNotNil(settingsMap, "live_voice_flow_id", settings.LiveVoiceFlow)
	resourcedata.SetMapValueIfNotNil(settingsMap, "answering_machine_reaction_type", settings.AnsweringMachineReactionType)
	resourcedata.SetMapReferenceValueIfNotNil(settingsMap, "answering_machine_flow_id", settings.AnsweringMachineFlow)
	resourcedata.SetMapValueIfNotNil(settingsMap, "max_retry_count", settings.MaxRetryCount)
	resourcedata.SetMapValueIfNotNil(settingsMap, "retry_delay_seconds", settings.RetryDelaySeconds)
	resourcedata.SetMapReferenceValueIfNotNil(settingsMap, "edge_group_id", settings.EdgeGroup)
	resourcedata.SetMapReferenceValueIfNotNil(settingsMap, "site_id", settings.Site)
	resourcedata.SetMapValueIfNotNil(settingsMap, "enable_agent_reservation", settings.EnableAgentReservation)
	resourcedata.SetMapValueIfNotNil(settingsMap, "max_callback_delay_hours", settings.MaxCallbackDelayHours)

	return []interface{}{settingsMap}
}

func flattenRoutingRules(sdkRoutingRules *[]platformclientv2.Routingrule) []interface{} {
	rules := make([]interface{}, len(*sdkRoutingRules))
	for i, sdkRule := range *sdkRoutingRules {
		ruleSettings := make(map[string]interface{})

		resourcedata.SetMapValueIfNotNil(ruleSettings, "operator", sdkRule.Operator)
		resourcedata.SetMapValueIfNotNil(ruleSettings, "threshold", sdkRule.Threshold)
		resourcedata.SetMapValueIfNotNil(ruleSettings, "wait_seconds", sdkRule.WaitSeconds)

		rules[i] = ruleSettings
	}
	return rules
}

func flattenConditionalGroupRoutingRules(queue *platformclientv2.Queue) []interface{} {
	if queue.ConditionalGroupRouting == nil || len(*queue.ConditionalGroupRouting.Rules) == 0 {
		return nil
	}

	rules := make([]interface{}, len(*queue.ConditionalGroupRouting.Rules))
	for i, rule := range *queue.ConditionalGroupRouting.Rules {
		ruleSettings := make(map[string]interface{})

		resourcedata.SetMapValueIfNotNil(ruleSettings, "wait_seconds", rule.WaitSeconds)
		resourcedata.SetMapValueIfNotNil(ruleSettings, "operator", rule.Operator)
		resourcedata.SetMapValueIfNotNil(ruleSettings, "condition_value", rule.ConditionValue)
		resourcedata.SetMapValueIfNotNil(ruleSettings, "metric", rule.Metric)

		// The first rule is assumed to apply to this queue, so queue_id should be omitted if the conditional grouping routing rule
		//is the first one being looked at.
		if rule.Queue != nil && i > 0 {
			ruleSettings["queue_id"] = *rule.Queue.Id
		}

		if rule.Groups != nil {
			ruleSettings["groups"] = FlattenCGRGroups(*rule.Groups)
		}

		rules[i] = ruleSettings
	}

	return rules
}

func FlattenCGRGroups(sdkGroups []platformclientv2.Membergroup) *schema.Set {
	groupSet := schema.NewSet(schema.HashResource(memberGroupResource), []interface{}{})
	for _, sdkGroup := range sdkGroups {
		groupMap := make(map[string]interface{})
		resourcedata.SetMapValueIfNotNil(groupMap, "member_group_id", sdkGroup.Id)
		resourcedata.SetMapValueIfNotNil(groupMap, "member_group_type", sdkGroup.VarType)
		groupSet.Add(groupMap)
	}
	return groupSet
}

func flattenQueueMemberGroupsList(queue *platformclientv2.Queue, groupType *string) *schema.Set {
	var groupIds []string

	if queue == nil || queue.MemberGroups == nil {
		return nil
	}

	for _, memberGroup := range *queue.MemberGroups {
		if strings.Compare(*memberGroup.VarType, *groupType) == 0 {
			groupIds = append(groupIds, *memberGroup.Id)
		}
	}

	if groupIds != nil {
		return lists.StringListToSet(groupIds)
	}

	return nil
}

func FlattenCgaSimpleMetric(simpleMetric *platformclientv2.Conditionalgroupactivationsimplemetric) []interface{} {
	if simpleMetric == nil {
		return nil
	}

	simpleMetricMap := make(map[string]interface{})
	resourcedata.SetMapValueIfNotNil(simpleMetricMap, "metric", simpleMetric.Metric)
	resourcedata.SetMapReferenceValueIfNotNil(simpleMetricMap, "queue_id", simpleMetric.Queue)

	return []interface{}{simpleMetricMap}
}

func FlattenCgaRuleConditions(conditions *[]platformclientv2.Conditionalgroupactivationcondition) []interface{} {
	if conditions == nil || len(*conditions) == 0 {
		return nil
	}

	conditionsOut := make([]interface{}, 0)

	for _, condition := range *conditions {
		conditionOut := make(map[string]interface{})

		resourcedata.SetMapInterfaceArrayWithFuncIfNotNil(conditionOut, "simple_metric", condition.SimpleMetric, FlattenCgaSimpleMetric)
		resourcedata.SetMapValueIfNotNil(conditionOut, "operator", condition.Operator)
		resourcedata.SetMapValueIfNotNil(conditionOut, "value", condition.Value)
		conditionsOut = append(conditionsOut, conditionOut)
	}
	return conditionsOut
}

func FlattenCgaRuleGroups(groups *[]platformclientv2.Membergroup) *schema.Set {
	groupSet := schema.NewSet(schema.HashResource(memberGroupResource), []interface{}{})
	if groups == nil || len(*groups) == 0 {
		return groupSet
	}

	for _, group := range *groups {
		groupOut := make(map[string]interface{})
		resourcedata.SetMapValueIfNotNil(groupOut, "member_group_id", group.Id)
		resourcedata.SetMapValueIfNotNil(groupOut, "member_group_type", group.VarType)
		groupSet.Add(groupOut)
	}
	return groupSet
}

func FlattenCgaRules(rules *[]platformclientv2.Conditionalgroupactivationrule) []interface{} {
	if rules == nil || len(*rules) == 0 {
		return nil
	}

	rulesOut := make([]interface{}, 0)

	for _, rule := range *rules {

		ruleOut := make(map[string]interface{})

		resourcedata.SetMapValueIfNotNil(ruleOut, "condition_expression", rule.ConditionExpression)
		resourcedata.SetMapInterfaceArrayWithFuncIfNotNil(ruleOut, "conditions", rule.Conditions, FlattenCgaRuleConditions)

		if rule.Groups != nil {
			ruleOut["groups"] = FlattenCgaRuleGroups(rule.Groups)
		}

		rulesOut = append(rulesOut, ruleOut)
	}
	return rulesOut
}

func FlattenConditionalGroupActivation(sdkCga *platformclientv2.Conditionalgroupactivation) []interface{} {
	cgaMap := make(map[string]interface{})

	// convert pilot rule
	if sdkCga.PilotRule != nil {

		pilotRuleMap := make(map[string]interface{})

		resourcedata.SetMapInterfaceArrayWithFuncIfNotNil(pilotRuleMap, "conditions", sdkCga.PilotRule.Conditions, FlattenCgaRuleConditions)
		resourcedata.SetMapValueIfNotNil(pilotRuleMap, "condition_expression", sdkCga.PilotRule.ConditionExpression)

		cgaMap["pilot_rule"] = []interface{}{pilotRuleMap}
	}

	// convert numbered rules
	if sdkCga.Rules != nil {
		cgaMap["rules"] = FlattenCgaRules(sdkCga.Rules)
	}

	return []interface{}{cgaMap}
}

/*
The flattenBullseyeRings function maps the data retrieved from our SDK call over to the bullseye_ring attribute within the provider.
You might notice in the code that we are always mapping all but the last item in the list of rings retrieved by the API.  The reason for this
is that when you submit a list of bullseye_rings to the API, the API will always take the last item in the list and use it to drive default behavior
This is a change from earlier parts of the API where you could define 6 bullseye rings and there would always be six.  Now when you define bullseye rings,
the public API will take the list item in the list and make it the default and it will not show up on the screen.  To get around this you needed
to always add a dumb bullseye ring block.  Now, we automatically add one for you.  We only except a maximum of 5 bullseyes_ring blocks, but we will always
remove the last block returned by the API.

Correction to the above comment:

The last ring (identified as the default/dummy ring) can have member groups attached.
PS reported this in DEVTOOLING-1167: the last ring is being missed, causing member groups assigned to the bullseye to be omitted.
This happens when only the export process from the source is managed by CX code and import of the source is managed manually.
If import is done outside Terraform, no dummy ring is added (as in buildSdkBullseyeSettings). So during subsequent export, valid ring with member groups is skipped due to the omission in the flatten function.
This is corrected in the flatten function below; the last ring is no longer omitted and buildSdkBullseyeSettings is also corrected.
*/
func flattenBullseyeRings(sdkRings *[]platformclientv2.Ring) []interface{} {
	rings := make([]interface{}, len(*sdkRings))
	for i, sdkRing := range *sdkRings {
		if i < len(*sdkRings) {
			ringSettings := make(map[string]interface{})
			if sdkRing.ExpansionCriteria != nil {
				for _, criteria := range *sdkRing.ExpansionCriteria {
					if *criteria.VarType == bullseyeExpansionTypeTimeout {
						ringSettings["expansion_timeout_seconds"] = *criteria.Threshold
						break
					}
				}
			}

			if sdkRing.Actions != nil && sdkRing.Actions.SkillsToRemove != nil {
				skillIds := make([]interface{}, len(*sdkRing.Actions.SkillsToRemove))
				for s, skill := range *sdkRing.Actions.SkillsToRemove {
					skillIds[s] = *skill.Id
				}
				ringSettings["skills_to_remove"] = schema.NewSet(schema.HashString, skillIds)
			}

			if sdkRing.MemberGroups != nil {
				memberGroups := schema.NewSet(schema.HashResource(memberGroupResource), []interface{}{})

				for _, memberGroup := range *sdkRing.MemberGroups {
					memberGroupMap := make(map[string]interface{})
					memberGroupMap["member_group_id"] = *memberGroup.Id
					memberGroupMap["member_group_type"] = *memberGroup.VarType

					memberGroups.Add(memberGroupMap)
				}

				ringSettings["member_groups"] = memberGroups
			}
			rings[i] = ringSettings
		}
	}
	return rings
}

func FlattenQueueEmailAddress(settings platformclientv2.Queueemailaddress) map[string]interface{} {
	settingsMap := make(map[string]interface{})

	if settings.Domain != nil && settings.Domain.Id != nil {
		settingsMap["domain_id"] = *settings.Domain.Id
	}

	if settings.Route != nil {
		if route := *settings.Route; route != nil && route.Id != nil {
			settingsMap["route_id"] = *route.Id
		}
	}

	return settingsMap
}

func flattenAllOutboundEmailAddresses(addresses *[]platformclientv2.Queueemailaddress) []interface{} {
	if addresses == nil {
		return nil
	}

	addressList := make([]interface{}, 0, len(*addresses))
	for _, address := range *addresses {
		addressList = append(addressList, FlattenQueueEmailAddress(address))
	}
	return addressList
}

func flattenQueueMembers(queueID string, memberBy string, sdkConfig *platformclientv2.Configuration) ([]interface{}, diag.Diagnostics) {
	members, err := getRoutingQueueMembers(queueID, memberBy, sdkConfig)
	if err != nil {
		return nil, err
	}

	memberList := make([]interface{}, 0, len(members))
	for _, member := range members {
		memberMap := make(map[string]interface{})
		memberMap["user_id"] = *member.Id
		memberMap["ring_num"] = *member.RingNumber
		memberList = append(memberList, memberMap)
	}

	return memberList, nil
}

func flattenQueueWrapupCodes(ctx context.Context, queueID string, proxy *RoutingQueueProxy) ([]string, diag.Diagnostics) {
	codes, resp, err := proxy.getAllRoutingQueueWrapupCodes(ctx, queueID)
	codeIds := getWrapupCodeIds(codes)

	if err != nil {
		return nil, util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("failed to query wrapup codes for queue %s", queueID), resp)
	}

	return codeIds, nil
}

func wrapupCodesFromConfig(codesConfig interface{}) []string {
	switch v := codesConfig.(type) {
	case []interface{}:
		return lists.InterfaceListToStrings(v)
	case *schema.Set:
		if ids := lists.SetToStringList(v); ids != nil {
			return *ids
		}
		return nil
	case []string:
		return v
	default:
		return nil
	}
}

// organizeStringIdsForRead keeps config order when config and API have the same IDs (order-insensitive).
func organizeStringIdsForRead(schemaList, apiList []string) []string {
	if lists.AreEquivalent(schemaList, apiList) {
		return schemaList
	}
	return apiList
}

func memberUserIds(members []interface{}) []string {
	ids := make([]string, 0, len(members))
	for _, member := range members {
		memberMap, ok := member.(map[string]interface{})
		if !ok {
			continue
		}
		if userID, ok := memberMap["user_id"].(string); ok && userID != "" {
			ids = append(ids, userID)
		}
	}
	return ids
}

// organizeMembersForRead keeps config order when membership (user_id set) matches the API.
func organizeMembersForRead(schemaMembers, apiMembers []interface{}) []interface{} {
	if lists.AreEquivalent(memberUserIds(schemaMembers), memberUserIds(apiMembers)) {
		return schemaMembers
	}
	return apiMembers
}

// emailAddressKeys returns a "domain_id|route_id" key per entry, used to compare the config and
// API lists ignoring order.
func emailAddressKeys(addresses []interface{}) []string {
	keys := make([]string, 0, len(addresses))
	for _, address := range addresses {
		addrMap, ok := address.(map[string]interface{})
		if !ok {
			continue
		}
		domainID, _ := addrMap["domain_id"].(string)
		routeID, _ := addrMap["route_id"].(string)
		keys = append(keys, domainID+"|"+routeID)
	}
	return keys
}

// organizeAllOutboundEmailAddressesForRead keeps the config's declared order when the set of
// {domain_id, route_id} pairs matches the API result. all_outbound_email_addresses is a TypeList
// (order-sensitive) — the API does not guarantee order, so without this the state would flip to the
// API order and produce a perpetual plan diff. Mirrors organizeMembersForRead; we keep TypeList
// (not TypeSet) intentionally due to the gRPC TypeSet state-corruption issue (DEVTOOLING-1533).
func organizeAllOutboundEmailAddressesForRead(schemaAddresses, apiAddresses []interface{}) []interface{} {
	if lists.AreEquivalent(emailAddressKeys(schemaAddresses), emailAddressKeys(apiAddresses)) {
		return schemaAddresses
	}
	return apiAddresses
}

// clearBullseyeRingMemberGroups clears member groups from bullseye rings before the main update.
// The Genesys Cloud API rejects removing rings that have members attached. This function issues
// a preliminary PUT that keeps the current ring count but sets MemberGroups to nil on all rings,
// satisfying the API prerequisite. The caller's updateQueue.Bullseye (which holds the desired
// final state — nil for all-rings-removed, or non-nil for partial removal) is left untouched.
func clearBullseyeRingMemberGroups(ctx context.Context, d *schema.ResourceData, updateQueue *platformclientv2.Queuerequest, proxy *RoutingQueueProxy) diag.Diagnostics {
	currentQueue, resp, err := proxy.getRoutingQueueById(ctx, d.Id(), true)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to get queue %s error: %s", d.Id(), err), resp)
	}
	if currentQueue.Bullseye == nil || currentQueue.Bullseye.Rings == nil {
		return nil
	}

	hasMemberGroups := false
	for _, ring := range *currentQueue.Bullseye.Rings {
		if ring.MemberGroups != nil && len(*ring.MemberGroups) > 0 {
			hasMemberGroups = true
			break
		}
	}

	if !hasMemberGroups {
		log.Printf("No member_groups found in bullseye rings for queue %s", d.Id())
		return nil
	}
	log.Printf("Clearing member_groups from bullseye rings in queue %s", d.Id())

	clearedRings := make([]platformclientv2.Ring, len(*currentQueue.Bullseye.Rings))
	for i, ring := range *currentQueue.Bullseye.Rings {
		clearedRings[i] = ring
		clearedRings[i].MemberGroups = nil
	}

	clearQueue := *updateQueue
	clearQueue.Bullseye = &platformclientv2.Bullseye{
		Rings: &clearedRings,
	}

	_, resp, err = proxy.updateRoutingQueue(ctx, d.Id(), &clearQueue)
	if err != nil {
		return util.BuildAPIDiagnosticError(ResourceType, fmt.Sprintf("Failed to clear member_groups from bullseye rings in queue %s error: %s", d.Id(), err), resp)
	}

	log.Printf("Cleared member_groups from bullseye rings in queue %s", d.Id())
	return nil
}

// Generate Functions

func GenerateRoutingQueueResourceBasic(resourceLabel string, name string, nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_routing_queue" "%s" {
		name = "%s"
		%s
	}
	`, resourceLabel, name, strings.Join(nestedBlocks, "\n"))
}

func GenerateRoutingQueueResource(
	resourceLabel string,
	name string,
	desc string,
	acwWrapupPrompt string,
	acwTimeout string,
	skillEvalMethod string,
	autoAnswerOnly string,
	callingPartyName string,
	callingPartyNumber string,
	enableTranscription string,
	suppressInQueueCallRecording string,
	enableAudioMonitoring string,
	enableManualAssignment string,
	scoringMethod string,
	lastAgentRoutingMode string,
	peerId string,
	sourceQueueId string,
	nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_routing_queue" "%s" {
		name = "%s"
		description = "%s"
		acw_wrapup_prompt = %s
		acw_timeout_ms = %s
		skill_evaluation_method = %s
		auto_answer_only = %s
		calling_party_name = %s
		calling_party_number = %s
		enable_transcription = %s
		scoring_method = %s
		last_agent_routing_mode = %s
		peer_id = %s
		source_queue_id = %s
        suppress_in_queue_call_recording = %s
		enable_audio_monitoring = %s
  		enable_manual_assignment = %s
		%s
	}
	`, resourceLabel,
		name,
		desc,
		acwWrapupPrompt,
		acwTimeout,
		skillEvalMethod,
		autoAnswerOnly,
		callingPartyName,
		callingPartyNumber,
		enableTranscription,
		scoringMethod,
		lastAgentRoutingMode,
		peerId,
		sourceQueueId,
		suppressInQueueCallRecording,
		enableAudioMonitoring,
		enableManualAssignment,
		strings.Join(nestedBlocks, "\n"))
}

// GenerateRoutingQueueResourceBasicWithDepends Used when testing skills group dependencies.
func GenerateRoutingQueueResourceBasicWithDepends(resourceLabel string, dependsOn string, name string, nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_routing_queue" "%s" {
		depends_on = [%s]
		name = "%s"
		%s
	}
	`, resourceLabel, dependsOn, name, strings.Join(nestedBlocks, "\n"))
}

func GenerateAgentOwnedRouting(attrName string, enableAgentOwnedCallBacks string, maxOwnedCallBackHours string, maxOwnedCallBackDelayHours string) string {
	return fmt.Sprintf(`%s {
		enable_agent_owned_callbacks = %s
		max_owned_callback_hours = %s
		max_owned_callback_delay_hours = %s
	}
	`, attrName, enableAgentOwnedCallBacks, maxOwnedCallBackHours, maxOwnedCallBackDelayHours)
}

func GenerateMediaSettings(attrName string, alertingTimeout string, enableAutoAnswer string, slPercent string, slDurationMs string, nestedBlocks ...string) string {
	return fmt.Sprintf(`%s {
		alerting_timeout_sec = %s
		enable_auto_answer = %s
		service_level_percentage = %s
		service_level_duration_ms = %s
		%s
	}
	`, attrName, alertingTimeout, enableAutoAnswer, slPercent, slDurationMs, strings.Join(nestedBlocks, "\n"))
}

func GenerateMediaSettingsCallBack(attrName string, alertingTimeout string, enableAutoAnswer string, slPercent string, slDurationMs string, enableAutoDial string, autoEndDelay string, autoDailDelay string, nestedBlocks ...string) string {
	return fmt.Sprintf(`%s {
		alerting_timeout_sec = %s
		enable_auto_answer = %s
		service_level_percentage = %s
		service_level_duration_ms = %s
		enable_auto_dial_and_end = %s
		auto_end_delay_seconds = %s
		auto_dial_delay_seconds = %s
		%s
	}
	`, attrName, alertingTimeout, enableAutoAnswer, slPercent, slDurationMs, enableAutoDial, autoEndDelay, autoDailDelay, strings.Join(nestedBlocks, "\n"))
}

func GenerateMediaSettingsMessage(attrName string, alertingTimeout string, enableAutoAnswer string, slPercent string, slDurationMs string, enableInactivityTimeout string, nestedBlocks ...string) string {
	return fmt.Sprintf(`%s {
		alerting_timeout_sec = %s
		enable_auto_answer = %s
		service_level_percentage = %s
		service_level_duration_ms = %s
		enable_inactivity_timeout = %s
		%s
	}
	`, attrName, alertingTimeout, enableAutoAnswer, slPercent, slDurationMs, enableInactivityTimeout, strings.Join(nestedBlocks, "\n"))
}

func GenerateInactivityTimeoutSettings(timeoutSeconds string, actionType string) string {
	return fmt.Sprintf(`inactivity_timeout_settings {
		timeout_seconds = %s
		action_type = "%s"
	}
	`, timeoutSeconds, actionType)
}

func GenerateRoutingRules(operator string, threshold string, waitSeconds string) string {
	return fmt.Sprintf(`routing_rules {
		operator = "%s"
		threshold = %s
		wait_seconds = %s
	}
	`, operator, threshold, waitSeconds)
}

func GenerateDefaultScriptIDs(chat, email string) string {
	return fmt.Sprintf(`default_script_ids = {
		CHAT  = "%s"
		EMAIL = "%s"
	}`, chat, email)
}

func GenerateBullseyeSettings(expTimeout string, skillsToRemove ...string) string {
	return fmt.Sprintf(`bullseye_rings {
		expansion_timeout_seconds = %s
		skills_to_remove = [%s]
	}
	`, expTimeout, strings.Join(skillsToRemove, ", "))
}

func GenerateConditionalGroupRoutingRules(queueId, operator, metric, conditionValue, waitSeconds string, nestedBlocks ...string) string {
	return fmt.Sprintf(`conditional_group_routing_rules {
		queue_id        = %s
		operator        = "%s"
		metric          = "%s"
		condition_value = %s
		wait_seconds    = %s
		%s
	}
	`, queueId, operator, metric, conditionValue, waitSeconds, strings.Join(nestedBlocks, "\n"))
}

func GenerateConditionalGroupRoutingRuleGroup(groupId, groupType string) string {
	return fmt.Sprintf(`groups {
		member_group_id   = %s
		member_group_type = "%s"
	}
	`, groupId, groupType)
}

func GenerateConditionalGroupActivation(groupId string) string {
	// leave the queue ID fields empty for simplicity.  the backend will default to the current queue.
	return fmt.Sprintf(
		`conditional_group_activation {
			pilot_rule {
				condition_expression = "C1"
				conditions {
					simple_metric {
						metric		= "EstimatedWaitTime"
					}
					operator        = "GreaterThan"
					value 			= 30
				}
			}
			rules {
				condition_expression = "C1 or C2"
				conditions {
					simple_metric {
						metric		= "EstimatedWaitTime"
					}
					operator        = "GreaterThan"
					value 			= 60
				}
				conditions {
					simple_metric {
						metric		= "EstimatedWaitTime"
					}
					operator        = "LessThan"
					value 			= 90
				}
				groups {
					member_group_id   = %s
					member_group_type = "GROUP"
				}
			}
		}
		`, groupId)
}

func GenerateBullseyeSettingsWithMemberGroup(expTimeout, memberGroupId, memberGroupType string, skillsToRemove ...string) string {
	return fmt.Sprintf(`bullseye_rings {
		expansion_timeout_seconds = %s
		skills_to_remove = [%s]
		member_groups {
			member_group_id = %s
			member_group_type = "%s"
		}
	}
	`, expTimeout, strings.Join(skillsToRemove, ", "), memberGroupId, memberGroupType)
}

func GenerateMemberBlock(userID, ringNum string) string {
	return fmt.Sprintf(`members {
		user_id = %s
		ring_num = %s
	}
	`, userID, ringNum)
}

func GenerateQueueWrapupCodes(wrapupCodes ...string) string {
	return fmt.Sprintf(`
		wrapup_codes = [%s]
	`, strings.Join(wrapupCodes, ", "))
}

func getRoutingQueueFromResourceData(d *schema.ResourceData) platformclientv2.Queue {
	skillGroups := buildMemberGroupList(d, "skill_groups", "SKILLGROUP")
	groups := buildMemberGroupList(d, "groups", "GROUP")
	teams := buildMemberGroupList(d, "teams", "TEAM")
	memberGroups := append(*skillGroups, *groups...)
	memberGroups = append(memberGroups, *teams...)
	division := d.Get("division_id").(string)

	return platformclientv2.Queue{
		Name:        platformclientv2.String(d.Get("name").(string)),
		Description: platformclientv2.String(d.Get("description").(string)),
		Division: &platformclientv2.Division{
			Id: &division,
		},
		MediaSettings:                buildSdkMediaSettings(d),
		RoutingRules:                 buildSdkRoutingRules(d),
		Bullseye:                     buildSdkBullseyeSettings(d),
		AcwSettings:                  buildSdkAcwSettings(d),
		AgentOwnedRouting:            constructAgentOwnedRouting(d),
		SkillEvaluationMethod:        platformclientv2.String(d.Get("skill_evaluation_method").(string)),
		QueueFlow:                    util.BuildSdkDomainEntityRef(d, "queue_flow_id"),
		EmailInQueueFlow:             util.BuildSdkDomainEntityRef(d, "email_in_queue_flow_id"),
		MessageInQueueFlow:           util.BuildSdkDomainEntityRef(d, "message_in_queue_flow_id"),
		WhisperPrompt:                util.BuildSdkDomainEntityRef(d, "whisper_prompt_id"),
		OnHoldPrompt:                 util.BuildSdkDomainEntityRef(d, "on_hold_prompt_id"),
		AutoAnswerOnly:               platformclientv2.Bool(d.Get("auto_answer_only").(bool)),
		CallingPartyName:             platformclientv2.String(d.Get("calling_party_name").(string)),
		CallingPartyNumber:           platformclientv2.String(d.Get("calling_party_number").(string)),
		DefaultScripts:               buildSdkDefaultScriptsMap(d),
		OutboundMessagingAddresses:   buildSdkQueueMessagingAddresses(d),
		EnableTranscription:          platformclientv2.Bool(d.Get("enable_transcription").(bool)),
		SuppressInQueueCallRecording: platformclientv2.Bool(d.Get("suppress_in_queue_call_recording").(bool)),
		EnableAudioMonitoring:        platformclientv2.Bool(d.Get("enable_audio_monitoring").(bool)),
		EnableManualAssignment:       platformclientv2.Bool(d.Get("enable_manual_assignment").(bool)),
		DirectRouting:                buildSdkDirectRouting(d),
		MemberGroups:                 &memberGroups,
		PeerId:                       platformclientv2.String(d.Get("peer_id").(string)),
		DefaultMediaLanguage:         platformclientv2.String(d.Get("default_media_language").(string)),
		ScoringMethod:                platformclientv2.String(d.Get("scoring_method").(string)),
		LastAgentRoutingMode:         platformclientv2.String(d.Get("last_agent_routing_mode").(string)),
	}
}

/*
The below code is used during unit tests to go back to the singleton proxy approach
so that we can continue to mock proxy methods
*/

const unitTestsAreActiveEnv string = "TF_UNIT_ROUTING_QUEUE_TESTS"

func setRoutingQueueUnitTestsEnvVar() error {
	return os.Setenv(unitTestsAreActiveEnv, "true")
}

func unsetRoutingQueueUnitTestsEnvVar() error {
	return os.Unsetenv(unitTestsAreActiveEnv)
}

func isRoutingQueueUnitTestsActive() bool {
	_, isSet := os.LookupEnv(unitTestsAreActiveEnv)
	return isSet
}
