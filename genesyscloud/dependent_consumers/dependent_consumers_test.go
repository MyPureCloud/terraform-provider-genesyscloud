package dependent_consumers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetDependentObjectMaps(t *testing.T) {
	result := SetDependentObjectMaps()

	assert.NotNil(t, result)
	assert.Greater(t, len(result), 0)

	// Test key mappings
	assert.Equal(t, "genesyscloud_routing_language", result["ACDLANGUAGE"])
	assert.Equal(t, "genesyscloud_routing_skill", result["ACDSKILL"])
	assert.Equal(t, "genesyscloud_flow", result["BOTFLOW"])
	assert.Equal(t, "genesyscloud_script", result["COMPOSERSCRIPT"])
	assert.Equal(t, "genesyscloud_integration_action", result["DATAACTION"])
	assert.Equal(t, "genesyscloud_user", result["USER"])

	// Types tracked by Architect dependency tracking (division, surveyForm, utilizationLabel)
	assert.Equal(t, "genesyscloud_auth_division", result["DIVISION"])
	assert.Equal(t, "genesyscloud_quality_forms_survey", result["SURVEYFORM"])
	assert.Equal(t, "genesyscloud_routing_utilization_label", result["UTILIZATIONLABEL"])
	// Journey segments are tracked under CUSTOMERSEGMENT.
	assert.Equal(t, "genesyscloud_journey_segment", result["CUSTOMERSEGMENT"])
}

func TestUnitFindUnhandledDependencyTypes(t *testing.T) {
	consumerMap := map[string]string{"QUEUE": "genesyscloud_routing_queue", "UTILIZATIONLABEL": "genesyscloud_routing_utilization_label"}
	ignored := map[string]string{"TTSENGINE": "built-in"}

	// camelCase ids from the types API match uppercase map keys; duplicates and empty ids are dropped.
	got := FindUnhandledDependencyTypes(
		[]string{"queue", "utilizationLabel", "ttsEngine", "journeySegment", "newType", "newType", ""},
		consumerMap, ignored)
	assert.Equal(t, []string{"JOURNEYSEGMENT", "NEWTYPE"}, got)

	assert.Empty(t, FindUnhandledDependencyTypes([]string{"queue", "ttsEngine"}, consumerMap, ignored))
}

func TestUnitMappedAndUnmappedDependencyTypesDoNotOverlap(t *testing.T) {
	// A type cannot be both mapped and ignored; that would hide a stale ignore entry.
	consumerMap := SetDependentObjectMaps()
	for key := range UnmappedDependencyTypes {
		_, mapped := consumerMap[key]
		assert.False(t, mapped, "%s is in both dependentConsumerMap and UnmappedDependencyTypes", key)
	}
}

func TestUnitAllTypesFromSandboxOrgAreHandled(t *testing.T) {
	// Snapshot of GET /api/v2/architect/dependencytracking/types from a sandbox org.
	// The live check is TestAccDependentConsumerMapInSyncWithDependencyTrackingTypes.
	snapshot := []string{
		"acdLanguage", "acdSkill", "acdWrapupCode", "botFlow", "commonModuleFlow", "composerScript",
		"contactList", "conversationCustomAttributeSchema", "customerSegment", "dataAction", "dataTable", "digitalBotFlow",
		"division", "emailRoute", "emailSendFlow", "emergencyGroup", "flowAction", "flowDataType", "flowMilestone",
		"flowOutcome", "grammar", "group", "image", "inboundCallFlow", "inboundChatFlow", "inboundEmailFlow",
		"inboundShortMessageFlow", "inqueueCallFlow", "inqueueEmailFlow", "inqueueShortMessageFlow",
		"ivrConfiguration", "knowledgeBase", "knowledgeBaseDocument", "language", "nluDomain", "oAuthClient",
		"outboundCallFlow", "queue", "recordingPolicy", "response", "responseAsset", "schedule",
		"scheduleGroup", "secureAction", "secureCallFlow", "sttEngine", "surveyForm", "surveyInviteFlow",
		"systemPrompt", "ttsEngine", "ttsVoice", "user", "userPrompt", "utilizationLabel", "voiceSurveyFlow",
		"voicemailFlow", "widget", "workItemFlow", "workflow", "worktype",
	}
	assert.Empty(t, FindUnhandledDependencyTypes(snapshot, SetDependentObjectMaps(), UnmappedDependencyTypes))
}

func TestSetDependentObjectMaps_Idempotent(t *testing.T) {
	result1 := SetDependentObjectMaps()
	result2 := SetDependentObjectMaps()

	assert.Equal(t, result1, result2)
	assert.Equal(t, len(result1), len(result2))
}

func TestSetFlowTypeObjectMaps(t *testing.T) {
	result := SetFlowTypeObjectMaps()

	assert.NotNil(t, result)
	assert.Greater(t, len(result), 0)

	// Test key mappings
	assert.Equal(t, "BOTFLOW", result["BOT"])
	assert.Equal(t, "INBOUNDCALLFLOW", result["INBOUNDCALL"])
	assert.Equal(t, "INQUEUEEMAILFLOW", result["INQUEUEEMAIL"])
	assert.Equal(t, "VOICEFLOW", result["VOICE"])
	assert.Equal(t, "WORKITEMFLOW", result["WORKITEM"])
}

func TestSetFlowTypeObjectMaps_Idempotent(t *testing.T) {
	result1 := SetFlowTypeObjectMaps()
	result2 := SetFlowTypeObjectMaps()

	assert.Equal(t, result1, result2)
	assert.Equal(t, len(result1), len(result2))
}

func TestSetFlowTypeObjectMaps_CorrectInqueueEmailMapping(t *testing.T) {
	result := SetFlowTypeObjectMaps()

	// Verify the correct mapping
	assert.Equal(t, "INQUEUEEMAILFLOW", result["INQUEUEEMAIL"])
}

func TestDependentObjectMaps_ThreadSafe(t *testing.T) {
	// Run concurrent calls to verify sync.Once works
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			result := SetDependentObjectMaps()
			assert.NotNil(t, result)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestFlowTypeObjectMaps_ThreadSafe(t *testing.T) {
	// Run concurrent calls to verify sync.Once works
	done := make(chan bool)

	for i := 0; i < 10; i++ {
		go func() {
			result := SetFlowTypeObjectMaps()
			assert.NotNil(t, result)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
