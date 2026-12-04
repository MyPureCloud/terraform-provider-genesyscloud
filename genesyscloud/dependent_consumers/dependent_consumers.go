package dependent_consumers

import (
	"sort"
	"strings"
	"sync"
)

var (
	dependentConsumerMap map[string]string
	flowTypeObjectMap    map[string]string
	dependentOnce        sync.Once
	flowTypeOnce         sync.Once
)

func SetDependentObjectMaps() map[string]string {
	dependentOnce.Do(func() {
		dependentConsumerMap = make(map[string]string)
		dependentConsumerMap["ACDLANGUAGE"] = "genesyscloud_routing_language"
		dependentConsumerMap["ACDSKILL"] = "genesyscloud_routing_skill"
		dependentConsumerMap["ACDWRAPUPCODE"] = "genesyscloud_routing_wrapupcode"
		dependentConsumerMap["BOTFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["COMPOSERSCRIPT"] = "genesyscloud_script"
		dependentConsumerMap["COMMONMODULEFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["CONTACTLIST"] = "genesyscloud_outbound_contact_list"
		dependentConsumerMap["CUSTOMERSEGMENT"] = "genesyscloud_journey_segment"
		dependentConsumerMap["DATAACTION"] = "genesyscloud_integration_action"
		dependentConsumerMap["DATATABLE"] = "genesyscloud_architect_datatable"
		dependentConsumerMap["DIVISION"] = "genesyscloud_auth_division"
		dependentConsumerMap["EMAILROUTE"] = "genesyscloud_routing_email_route"
		dependentConsumerMap["EMERGENCYGROUP"] = "genesyscloud_architect_emergencygroup"
		dependentConsumerMap["FLOWMILESTONE"] = "genesyscloud_flow_milestone"
		dependentConsumerMap["FLOWOUTCOME"] = "genesyscloud_flow_outcome"
		dependentConsumerMap["GRAMMAR"] = "genesyscloud_architect_grammar"
		dependentConsumerMap["GROUP"] = "genesyscloud_group"
		dependentConsumerMap["INBOUNDCALLFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INBOUNDEMAILFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INBOUNDCHATFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INBOUNDSHORTMESSAGEFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INQUEUECALLFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INQUEUEEMAILFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["INQUEUESHORTMESSAGEFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["IVRCONFIGURATION"] = "genesyscloud_architect_ivr"
		dependentConsumerMap["KNOWLEDGEBASE"] = "genesyscloud_knowledge_knowledgebase"
		dependentConsumerMap["KNOWLEDGEBASEDOCUMENT"] = "genesyscloud_knowledge_document"
		dependentConsumerMap["OAUTHCLIENT"] = "genesyscloud_oauth_client"
		dependentConsumerMap["OUTBOUNDCALLFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["QUEUE"] = "genesyscloud_routing_queue"
		dependentConsumerMap["RECORDINGPOLICY"] = "genesyscloud_recording_media_retention_policy"
		dependentConsumerMap["RESPONSE"] = "genesyscloud_responsemanagement_response"
		dependentConsumerMap["SCHEDULE"] = "genesyscloud_architect_schedules"
		dependentConsumerMap["SCHEDULEGROUP"] = "genesyscloud_architect_schedulegroups"
		dependentConsumerMap["SECUREACTION"] = "genesyscloud_integration_action"
		dependentConsumerMap["SECURECALLFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["SURVEYFORM"] = "genesyscloud_quality_forms_survey"
		dependentConsumerMap["SURVEYINVITEFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["USER"] = "genesyscloud_user"
		dependentConsumerMap["USERPROMPT"] = "genesyscloud_architect_user_prompt"
		dependentConsumerMap["UTILIZATIONLABEL"] = "genesyscloud_routing_utilization_label"
		dependentConsumerMap["VOICEFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["VOICEMAILFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["WORKFLOW"] = "genesyscloud_flow"
		dependentConsumerMap["WORKITEMFLOW"] = "genesyscloud_flow"
	})
	return dependentConsumerMap
}

func SetFlowTypeObjectMaps() map[string]string {
	flowTypeOnce.Do(func() {
		flowTypeObjectMap = make(map[string]string)
		flowTypeObjectMap["BOT"] = "BOTFLOW"
		flowTypeObjectMap["COMMONMODULE"] = "COMMONMODULEFLOW"
		flowTypeObjectMap["DIGITALBOT"] = "DIGITALBOTFLOW"
		flowTypeObjectMap["INBOUNDCALL"] = "INBOUNDCALLFLOW"
		flowTypeObjectMap["INBOUNDCHAT"] = "INBOUNDCHATFLOW"
		flowTypeObjectMap["INBOUNDEMAIL"] = "INBOUNDEMAILFLOW"
		flowTypeObjectMap["INBOUNDSHORTMESSAGE"] = "INBOUNDSHORTMESSAGEFLOW"
		flowTypeObjectMap["INQUEUECALL"] = "INQUEUECALLFLOW"
		flowTypeObjectMap["INQUEUEEMAIL"] = "INQUEUEEMAILFLOW"
		flowTypeObjectMap["INQUEUESHORTMESSAGE"] = "INQUEUESHORTMESSAGEFLOW"
		flowTypeObjectMap["OUTBOUNDCALL"] = "OUTBOUNDCALLFLOW"
		flowTypeObjectMap["SECURECALL"] = "SECURECALLFLOW"
		flowTypeObjectMap["SURVEYINVITE"] = "SURVEYINVITEFLOW"
		flowTypeObjectMap["VOICE"] = "VOICEFLOW"
		flowTypeObjectMap["VOICEMAIL"] = "VOICEMAILFLOW"
		flowTypeObjectMap["WORKFLOW"] = "WORKFLOW"
		flowTypeObjectMap["WORKITEM"] = "WORKITEMFLOW"
	})
	return flowTypeObjectMap
}

// UnmappedDependencyTypes lists Architect dependency tracking types
// (GET /api/v2/architect/dependencytracking/types) that are intentionally NOT
// in dependentConsumerMap, keyed by the uppercased type id, with the reason.
// The sync acceptance test fails when the API returns a type that is neither
// mapped nor listed here, so every new type gets an explicit decision.
var UnmappedDependencyTypes = map[string]string{
	// No Terraform resource for these object types.
	"FLOWACTION":   "built-in flow action, not a configurable object",
	"FLOWDATATYPE": "built-in flow data type, not a configurable object",
	"IMAGE":        "no Terraform resource",
	"NLUDOMAIN":    "no Terraform resource",
	"STTENGINE":    "built-in speech-to-text engine",
	"SYSTEMPROMPT": "built-in system prompt",
	"TTSENGINE":    "built-in text-to-speech engine",
	"TTSVOICE":     "built-in text-to-speech voice",
	// Removed on purpose.
	"LANGUAGE": "static language identifiers (en-us, ...), not routing languages; see #2379",
	"WIDGET":   "widget resource was removed; see #1654",
	// Known gaps: a resource exists or may exist, but no mapping decision has been made yet.
	"CONVERSATIONCUSTOMATTRIBUTESCHEMA": "TODO: decide whether to map",
	"EMAILSENDFLOW":                     "TODO: flow type not in the pinned SDK or SetFlowTypeObjectMaps; decide whether to map to genesyscloud_flow",
	"DIGITALBOTFLOW":                    "TODO: decide whether to map to genesyscloud_flow",
	"RESPONSEASSET":                     "TODO: decide whether to map to genesyscloud_responsemanagement_responseasset",
	"VOICESURVEYFLOW":                   "TODO: decide whether to map to genesyscloud_flow",
	"WORKTYPE":                          "TODO: decide whether to map to genesyscloud_task_management_worktype",
}

// FindUnhandledDependencyTypes returns the dependency tracking type ids that are
// neither mapped in consumerMap nor listed in ignored. Ids are compared
// uppercased, because the types API returns camelCase ids (e.g. "utilizationLabel")
// while consumed-resource responses and the map use uppercase (e.g. "UTILIZATIONLABEL").
func FindUnhandledDependencyTypes(apiTypeIds []string, consumerMap, ignored map[string]string) []string {
	var unhandled []string
	seen := make(map[string]bool)
	for _, id := range apiTypeIds {
		key := strings.ToUpper(id)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if _, ok := consumerMap[key]; ok {
			continue
		}
		if _, ok := ignored[key]; ok {
			continue
		}
		unhandled = append(unhandled, key)
	}
	sort.Strings(unhandled)
	return unhandled
}
