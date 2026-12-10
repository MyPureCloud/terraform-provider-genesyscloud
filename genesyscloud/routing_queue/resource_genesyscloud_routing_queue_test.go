package routing_queue

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	userPrompt "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_user_prompt"
	authDivision "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/auth_division"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	responseManagementLibrary "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/responsemanagement_library"
	routingSkill "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill"
	routingSkillGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill_group"
	routingWrapupcode "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_wrapupcode"
	edgeGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_edge_group"
	tbs "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_trunkbasesettings"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/user"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	featureToggles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/feature_toggles"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/testrunner"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
)

var (
	mu sync.Mutex
)

func TestAccResourceRoutingQueueBasic(t *testing.T) {
	var (
		queueResourceLabel1      = "test-queue"
		queueName1               = "Terraform Test Queue1-" + uuid.NewString()
		queueName2               = "Terraform Test Queue2-" + uuid.NewString()
		queueDesc1               = "This is a test"
		queueDesc2               = "This is still a test"
		alertTimeout1            = "7"
		alertTimeout2            = "58"
		slPercent1               = "0.5"
		slPercent2               = "0.9"
		slDuration1              = "1000"
		slDuration2              = "10000"
		wrapupPromptOptional     = "OPTIONAL"
		wrapupPromptMandTimeout  = "MANDATORY_TIMEOUT"
		routingRuleOpAny         = "ANY"
		routingRuleOpMeetsThresh = "MEETS_THRESHOLD"
		skillEvalAll             = "ALL"
		skillEvalBest            = "BEST"
		callingPartyName         = "Acme"
		callingPartyNumber       = "3173416548"
		scoringMethod            = "TimestampAndPriority"
		queueSkillResourceLabel  = "test-queue-skill"
		queueSkillName           = "Terraform Skill " + uuid.NewString()

		bullseyeMemberGroupLabel = "test-group"
		bullseyeMemberGroupType  = "GROUP"
		testUserResourceLabel    = "user_resource1"
		testUserName             = "nameUser1" + uuid.NewString()
		testUserEmail            = uuid.NewString() + "@examplestest.com"
		callbackHours            = "7"
		callbackHours2           = "7"
		callbackModeAgentFirst   = "AgentFirst"
		userID                   string
		groupName                = "MySeries6Groupv20_" + uuid.NewString()

		// Inactivity timeout settings
		inactivityTimeoutSeconds1 = "600"
		inactivityTimeoutSeconds2 = "1200"
		inactivityActionType1     = "DISCONNECT"
		inactivityActionType2     = "DISCONNECT"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: generateUserWithCustomAttrs(testUserResourceLabel, testUserEmail, testUserName) + routingSkill.GenerateRoutingSkillResource(queueSkillResourceLabel, queueSkillName) +
					group.GenerateGroupResource(
						bullseyeMemberGroupLabel,
						groupName,
						strconv.Quote("TestGroupForSeries6"),
						util.NullValue, // Default type
						util.NullValue, // Default visibility
						util.NullValue, // Default rules_visible
						group.GenerateGroupOwners("genesyscloud_user."+testUserResourceLabel+".id"),
					) + GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName1,
					queueDesc1,
					util.NullValue,               // MANDATORY_TIMEOUT
					"200000",                     // acw_timeout
					util.NullValue,               // ALL
					util.NullValue,               // auto_answer_only true
					util.NullValue,               // No calling party name
					util.NullValue,               // No calling party number
					util.NullValue,               // enable_audio_monitoring false
					util.FalseValue,              // suppress_in_queue_call_recording false
					util.NullValue,               // enable_manual_assignment false
					util.NullValue,               // enable_transcription false
					strconv.Quote(scoringMethod), // scoring Method
					strconv.Quote("Disabled"),    // last_agent_routing_mode
					util.NullValue,
					util.NullValue,
					GenerateAgentOwnedRouting("agent_owned_routing", util.TrueValue, callbackHours, callbackHours),
					GenerateMediaSettings("media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettingsCallBack("media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1, util.TrueValue, slDuration1, slDuration1, "mode="+strconv.Quote(callbackModeAgentFirst)),
					GenerateMediaSettings("media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_email", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
					GenerateMediaSettingsMessage("media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1, util.TrueValue,
						GenerateInactivityTimeoutSettings(inactivityTimeoutSeconds1, inactivityActionType1),
					),
					GenerateBullseyeSettingsWithMemberGroup(alertTimeout1, "genesyscloud_group."+bullseyeMemberGroupLabel+".id", bullseyeMemberGroupType, "genesyscloud_routing_skill."+queueSkillResourceLabel+".id"),
					GenerateBullseyeSettings(alertTimeout1),
					GenerateRoutingRules(routingRuleOpAny, "50", util.NullValue),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "description", queueDesc1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_wrapup_prompt", wrapupPromptMandTimeout),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_timeout_ms", "200000"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "skill_evaluation_method", skillEvalAll),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "auto_answer_only", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "suppress_in_queue_call_recording", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_audio_monitoring", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_manual_assignment", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_transcription", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_callback.0.mode", callbackModeAgentFirst),
					provider.TestDefaultHomeDivision("genesyscloud_routing_queue."+queueResourceLabel1),
					validateMediaSettings(queueResourceLabel1, "media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_email", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.enable_inactivity_timeout", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.inactivity_timeout_settings.0.timeout_seconds", inactivityTimeoutSeconds1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.inactivity_timeout_settings.0.action_type", inactivityActionType1),
					validateBullseyeSettings(queueResourceLabel1, 1, alertTimeout1, "genesyscloud_routing_skill."+queueSkillResourceLabel),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "bullseye_rings.1.expansion_timeout_seconds", alertTimeout1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "bullseye_rings.1.skills_to_remove.#", "0"),
					validateRoutingRules(queueResourceLabel1, 0, routingRuleOpAny, "50", "5"),
					validateAgentOwnedRouting(queueResourceLabel1, "agent_owned_routing", util.TrueValue, callbackHours, callbackHours),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["genesyscloud_user."+testUserResourceLabel]
						if !ok {
							return fmt.Errorf("not found: %s", "genesyscloud_user."+testUserResourceLabel)
						}
						userID = rs.Primary.ID
						log.Printf("User ID: %s\n", userID) // Print user ID
						return nil
					},
				),
			},
			{
				// Update
				Config: routingSkill.GenerateRoutingSkillResource(queueSkillResourceLabel, queueSkillName) + GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName2,
					queueDesc2,
					strconv.Quote(wrapupPromptOptional),
					util.NullValue, // acw_timeout
					strconv.Quote(skillEvalBest),
					util.FalseValue, // auto_answer_only false
					strconv.Quote(callingPartyName),
					strconv.Quote(callingPartyNumber),
					util.TrueValue, // suppress_in_queue_call_recording true
					util.TrueValue, // enable_audio_monitoring true
					util.TrueValue, // enable_manual_assignment true
					util.TrueValue, // enable_transcription true
					strconv.Quote(scoringMethod),
					strconv.Quote("QueueMembersOnly"), // last_agent_routing_mode
					util.NullValue,
					util.NullValue,
					GenerateAgentOwnedRouting("agent_owned_routing", util.TrueValue, callbackHours2, callbackHours2),
					GenerateMediaSettings("media_settings_call", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					GenerateMediaSettings("media_settings_callback", alertTimeout2, util.TrueValue, slPercent2, slDuration2, "mode = "+util.NullValue),
					GenerateMediaSettings("media_settings_chat", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					GenerateMediaSettings("media_settings_email", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					GenerateMediaSettingsMessage("media_settings_message", alertTimeout2, util.FalseValue, slPercent2, slDuration2, util.TrueValue,
						GenerateInactivityTimeoutSettings(inactivityTimeoutSeconds2, inactivityActionType2),
					),
					GenerateBullseyeSettings(alertTimeout2),
					GenerateBullseyeSettings(alertTimeout2),
					GenerateBullseyeSettings(alertTimeout2),
					GenerateRoutingRules(routingRuleOpMeetsThresh, "90", "30"),
					GenerateRoutingRules(routingRuleOpAny, "45", "15"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName2),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "description", queueDesc2),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_wrapup_prompt", wrapupPromptOptional),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "skill_evaluation_method", skillEvalBest),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "auto_answer_only", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "calling_party_name", callingPartyName),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "calling_party_number", callingPartyNumber),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "scoring_method", scoringMethod),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "last_agent_routing_mode", "QueueMembersOnly"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "suppress_in_queue_call_recording", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_manual_assignment", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_audio_monitoring", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_transcription", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_callback"+".0.mode", callbackModeAgentFirst),
					provider.TestDefaultHomeDivision("genesyscloud_routing_queue."+queueResourceLabel1),
					validateMediaSettings(queueResourceLabel1, "media_settings_call", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					validateMediaSettings(queueResourceLabel1, "media_settings_callback", alertTimeout2, util.TrueValue, slPercent2, slDuration2),
					validateMediaSettings(queueResourceLabel1, "media_settings_chat", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					validateMediaSettings(queueResourceLabel1, "media_settings_email", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					validateMediaSettings(queueResourceLabel1, "media_settings_message", alertTimeout2, util.FalseValue, slPercent2, slDuration2),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.enable_inactivity_timeout", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.inactivity_timeout_settings.0.timeout_seconds", inactivityTimeoutSeconds2),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_message.0.inactivity_timeout_settings.0.action_type", inactivityActionType2),
					validateBullseyeSettings(queueResourceLabel1, 3, alertTimeout2, ""),
					validateRoutingRules(queueResourceLabel1, 0, routingRuleOpMeetsThresh, "90", "30"),
					validateRoutingRules(queueResourceLabel1, 1, routingRuleOpAny, "45", "15"),
					validateAgentOwnedRouting(queueResourceLabel1, "agent_owned_routing", util.TrueValue, callbackHours2, callbackHours2),
					func(s *terraform.State) error {
						time.Sleep(3 * time.Second) // Wait for 3 seconds for resources to get deleted properly
						return nil
					},
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel1,
				ImportState:       true,
				ImportStateVerify: true,
				Check: resource.ComposeTestCheckFunc(
					checkUserDeleted(userID),
				),
			},
		},
		CheckDestroy: testVerifyQueuesAndUsersDestroyed,
	})
}

func TestAccResourceRoutingQueueConditionalRouting(t *testing.T) {
	if exists := featureToggles.CSGToggleExists(); exists {
		t.Skip("conditional group routing is deprecated in this resource, skipping test")
	}
	const lastAgentRoutingModeComputedValue = "AnyAgent"
	var (
		queueResourceLabel1     = "test-queue"
		queueName1              = "Terraform Test Queue1-" + uuid.NewString()
		queueDesc1              = "This is a test"
		alertTimeout1           = "7"
		slPercent1              = "0.5"
		slDuration1             = "1000"
		wrapupPromptMandTimeout = "MANDATORY_TIMEOUT"
		skillEvalAll            = "ALL"

		skillGroupResourceLabel = "skillgroup"
		skillGroupName          = "test skillgroup " + uuid.NewString()

		group1ResourceLabel = "group_1"
		group1NameAttr      = "terraform test group" + uuid.NewString()

		queueResourceLabel2 = "test-queue-2"
		queueName2          = "Terraform Test Queue2-" + uuid.NewString()

		conditionalGroupRouting1Operator       = "LessThanOrEqualTo"
		conditionalGroupRouting1Metric         = "EstimatedWaitTime"
		conditionalGroupRouting1ConditionValue = "0"
		conditionalGroupRouting1WaitSeconds    = "20"
		conditionalGroupRouting1GroupType      = "SKILLGROUP"

		conditionalGroupRouting2Operator       = "GreaterThanOrEqualTo"
		conditionalGroupRouting2Metric         = "EstimatedWaitTime"
		conditionalGroupRouting2ConditionValue = "5"
		conditionalGroupRouting2WaitSeconds    = "15"
		conditionalGroupRouting2GroupType      = "GROUP"
		testUserResourceLabel                  = "user_resource1"
		testUserName                           = "nameUser1" + uuid.NewString()
		testUserEmail                          = uuid.NewString() + "@example.com"
		callbackModeAgentFirst                 = "AgentFirst"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					time.Sleep(30 * time.Second)
				},
				// Create
				Config: routingSkillGroup.GenerateRoutingSkillGroupResourceBasic(
					skillGroupResourceLabel,
					skillGroupName,
					"description",
				) + GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName1,
					queueDesc1,
					util.NullValue,                        // MANDATORY_TIMEOUT
					"200000",                              // acw_timeout
					util.NullValue,                        // ALL
					util.NullValue,                        // auto_answer_only true
					util.NullValue,                        // No calling party name
					util.NullValue,                        // No calling party number
					util.NullValue,                        // enable_transcription false
					util.FalseValue,                       // suppress_in_queue_call_recording false
					util.NullValue,                        // enable_audio_monitoring false
					util.NullValue,                        // enable_manual_assignment false
					strconv.Quote("TimestampAndPriority"), // scoring_method
					util.NullValue,                        // last_agent_routing_mode
					util.NullValue,
					util.NullValue,
					GenerateMediaSettings(
						"media_settings_call",
						alertTimeout1,
						util.TrueValue,
						slPercent1,
						slDuration1),
					GenerateMediaSettings(
						"media_settings_callback",
						alertTimeout1,
						util.TrueValue,
						slPercent1,
						slDuration1,
						"mode="+strconv.Quote(callbackModeAgentFirst)),
					GenerateMediaSettings(
						"media_settings_chat",
						alertTimeout1,
						util.FalseValue,
						slPercent1,
						slDuration1),
					GenerateMediaSettings(
						"media_settings_email",
						alertTimeout1,
						util.TrueValue,
						slPercent1,
						slDuration1),
					GenerateMediaSettings(
						"media_settings_message",
						alertTimeout1,
						util.TrueValue, slPercent1,
						slDuration1),
					GenerateConditionalGroupRoutingRules(
						util.NullValue,                         // queue_id (queue_id in the first rule should be omitted)
						conditionalGroupRouting1Operator,       // operator
						conditionalGroupRouting1Metric,         // metric
						conditionalGroupRouting1ConditionValue, // condition_value
						conditionalGroupRouting1WaitSeconds,    // wait_seconds
						GenerateConditionalGroupRoutingRuleGroup(
							"genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id", // group_id
							conditionalGroupRouting1GroupType,                                 // group_type
						),
					),
					"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "description", queueDesc1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_wrapup_prompt", wrapupPromptMandTimeout),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_timeout_ms", "200000"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "skill_evaluation_method", skillEvalAll),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "auto_answer_only", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "suppress_in_queue_call_recording", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_audio_monitoring", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_manual_assignment", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_transcription", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "last_agent_routing_mode", lastAgentRoutingModeComputedValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.operator", conditionalGroupRouting1Operator),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.metric", conditionalGroupRouting1Metric),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.condition_value", conditionalGroupRouting1ConditionValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.wait_seconds", conditionalGroupRouting1WaitSeconds),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.groups.#", "1"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.groups.0.member_group_type", "SKILLGROUP"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.groups.0.member_group_id", "genesyscloud_routing_skill_group."+skillGroupResourceLabel, "id"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_callback"+".0.mode", callbackModeAgentFirst),
					provider.TestDefaultHomeDivision("genesyscloud_routing_queue."+queueResourceLabel1),
					validateMediaSettings(queueResourceLabel1, "media_settings_call", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_callback", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_email", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_message", alertTimeout1, util.TrueValue, slPercent1, slDuration1),
				),
			},
			{
				// Update
				Config: generateUserWithCustomAttrs(
					testUserResourceLabel,
					testUserEmail,
					testUserName,
				) + group.GenerateBasicGroupResource(
					group1ResourceLabel,
					group1NameAttr,
					group.GenerateGroupOwners("genesyscloud_user."+testUserResourceLabel+".id"),
				) + generateRoutingQueueResourceBasic(
					queueResourceLabel2,
					queueName2,
				) + routingSkillGroup.GenerateRoutingSkillGroupResourceBasic(
					skillGroupResourceLabel,
					skillGroupName,
					"description",
				) + GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName1,
					queueDesc1,
					util.NullValue,                        // MANDATORY_TIMEOUT
					"200000",                              // acw_timeout
					util.NullValue,                        // ALL
					util.NullValue,                        // auto_answer_only true
					util.NullValue,                        // No calling party name
					util.NullValue,                        // No calling party number
					util.NullValue,                        // enable_transcription false
					util.FalseValue,                       // suppress_in_queue_call_recording false
					util.NullValue,                        // enable_audio_monitoring false
					util.NullValue,                        // enable_manual_assignment false
					strconv.Quote("TimestampAndPriority"), // scoring_method
					strconv.Quote("Disabled"),             // last_agent_routing_mode
					util.NullValue,
					util.NullValue,
					GenerateMediaSettings("media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1, "mode="+strconv.Quote(callbackModeAgentFirst)),
					GenerateMediaSettings("media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_email", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateConditionalGroupRoutingRules(
						util.NullValue,                         // queue_id (queue_id in the first rule should be omitted)
						conditionalGroupRouting1Operator,       // operator
						conditionalGroupRouting1Metric,         // metric
						conditionalGroupRouting1ConditionValue, // condition_value
						conditionalGroupRouting1WaitSeconds,    // wait_seconds
						GenerateConditionalGroupRoutingRuleGroup(
							"genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id", // group_id
							conditionalGroupRouting1GroupType,                                 // group_type
						),
					),
					GenerateConditionalGroupRoutingRules(
						"genesyscloud_routing_queue."+queueResourceLabel2+".id", // queue_id
						conditionalGroupRouting2Operator,                        // operator
						conditionalGroupRouting2Metric,                          // metric
						conditionalGroupRouting2ConditionValue,                  // condition_value
						conditionalGroupRouting2WaitSeconds,                     // wait_seconds
						GenerateConditionalGroupRoutingRuleGroup(
							"genesyscloud_group."+group1ResourceLabel+".id", // group_id
							"GROUP", // group_type
						),
					),
					"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
					fmt.Sprintf("groups = [genesyscloud_group.%s.id]", group1ResourceLabel),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "description", queueDesc1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_wrapup_prompt", wrapupPromptMandTimeout),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_timeout_ms", "200000"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "skill_evaluation_method", skillEvalAll),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "auto_answer_only", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "suppress_in_queue_call_recording", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_audio_monitoring", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_manual_assignment", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_transcription", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "last_agent_routing_mode", "Disabled"),

					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.operator", conditionalGroupRouting1Operator),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.metric", conditionalGroupRouting1Metric),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.condition_value", conditionalGroupRouting1ConditionValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.wait_seconds", conditionalGroupRouting1WaitSeconds),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.groups.0.member_group_type", conditionalGroupRouting1GroupType),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.0.groups.0.member_group_id", "genesyscloud_routing_skill_group."+skillGroupResourceLabel, "id"),

					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.operator", conditionalGroupRouting2Operator),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.metric", conditionalGroupRouting2Metric),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.condition_value", conditionalGroupRouting2ConditionValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.wait_seconds", conditionalGroupRouting2WaitSeconds),

					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.groups.#", "1"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.groups.0.member_group_type", "GROUP"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "conditional_group_routing_rules.1.groups.0.member_group_id", "genesyscloud_group."+group1ResourceLabel, "id"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_callback"+".0.mode", callbackModeAgentFirst),
					provider.TestDefaultHomeDivision("genesyscloud_routing_queue."+queueResourceLabel1),
					validateMediaSettings(queueResourceLabel1, "media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_email", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
				),
				PreventPostDestroyRefresh: true,
			},
			{
				Config: GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName1,
					queueDesc1,
					util.NullValue,  // MANDATORY_TIMEOUT
					"200000",        // acw_timeout
					util.NullValue,  // ALL
					util.NullValue,  // auto_answer_only true
					util.NullValue,  // No calling party name
					util.NullValue,  // No calling party number
					util.NullValue,  // enable_transcription false
					util.FalseValue, // suppress_in_queue_call_recording false
					util.NullValue,  // enable_audio_monitoring false
					util.NullValue,  // enable_manual_assignment false
					strconv.Quote("TimestampAndPriority"),
					util.NullValue,
					util.NullValue,
					util.NullValue,
					GenerateMediaSettings("media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1, "mode="+strconv.Quote(callbackModeAgentFirst)),
					GenerateMediaSettings("media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_email", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateConditionalGroupRoutingRules(
						util.NullValue,                         // queue_id (queue_id in the first rule should be omitted)
						conditionalGroupRouting1Operator,       // operator
						conditionalGroupRouting1Metric,         // metric
						conditionalGroupRouting1ConditionValue, // condition_value
						conditionalGroupRouting1WaitSeconds,    // wait_seconds
						GenerateConditionalGroupRoutingRuleGroup(
							"genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id", // group_id
							conditionalGroupRouting1GroupType,                                 // group_type
						),
					),
					GenerateConditionalGroupRoutingRules(
						"genesyscloud_routing_queue."+queueResourceLabel2+".id", // queue_id
						conditionalGroupRouting2Operator,                        // operator
						conditionalGroupRouting2Metric,                          // metric
						conditionalGroupRouting2ConditionValue,                  // condition_value
						conditionalGroupRouting2WaitSeconds,                     // wait_seconds
						GenerateConditionalGroupRoutingRuleGroup(
							"genesyscloud_group."+group1ResourceLabel+".id", // group_id
							conditionalGroupRouting2GroupType,               // group_type
						),
					),
					"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
					"groups = [genesyscloud_group."+group1ResourceLabel+".id]",
				),
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel1,
				ImportState:       true,
				ImportStateVerify: true,
				Destroy:           true,
			},
		},
		CheckDestroy: func(state *terraform.State) error {
			time.Sleep(45 * time.Second)
			return testVerifyQueuesAndUsersDestroyed(state)
		},
	})
}

func TestAccResourceRoutingQueueParToCGR(t *testing.T) {
	var (
		queueResourceLabel1     = "test-queue"
		queueName1              = "Terraform Test Queue1-" + uuid.NewString()
		queueDesc1              = "This is a test"
		alertTimeout1           = "7"
		slPercent1              = "0.5"
		slDuration1             = "1000"
		wrapupPromptMandTimeout = "MANDATORY_TIMEOUT"
		routingRuleOpAny        = "ANY"
		skillEvalAll            = "ALL"
		callbackHours           = "7"
		scoringMethod           = "TimestampAndPriority"
		lastAgentRoutingMode    = "Disabled"
		skillGroupResourceLabel = "skillgroup"
		skillGroupName          = "test skillgroup " + uuid.NewString()
		callbackModeAgentFirst  = "AgentFirst"
	)

	// Create CGR queue with routing rules
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: routingSkillGroup.GenerateRoutingSkillGroupResourceBasic(
					skillGroupResourceLabel,
					skillGroupName,
					"description",
				) + GenerateRoutingQueueResource(
					queueResourceLabel1,
					queueName1,
					queueDesc1,
					util.NullValue,  // MANDATORY_TIMEOUT
					"200000",        // acw_timeout
					util.NullValue,  // ALL
					util.NullValue,  // auto_answer_only true
					util.NullValue,  // No calling party name
					util.NullValue,  // No calling party number
					util.NullValue,  // enable_transcription false
					util.FalseValue, // suppress_in_queue_call_recording false
					util.NullValue,  // enable_audio_monitoring false

					util.NullValue, // enable_manual_assignment false
					strconv.Quote(scoringMethod),
					strconv.Quote(lastAgentRoutingMode), // last_agent_routing_mode
					util.NullValue,
					util.NullValue,
					GenerateAgentOwnedRouting("agent_owned_routing", util.TrueValue, callbackHours, callbackHours),
					GenerateMediaSettings("media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1, "mode="+strconv.Quote(callbackModeAgentFirst)),
					GenerateMediaSettings("media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_email", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateMediaSettings("media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					GenerateRoutingRules(routingRuleOpAny, "50", "6"),
					"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "description", queueDesc1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_wrapup_prompt", wrapupPromptMandTimeout),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "acw_timeout_ms", "200000"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "skill_evaluation_method", skillEvalAll),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "auto_answer_only", util.TrueValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_audio_monitoring", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_manual_assignment", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "suppress_in_queue_call_recording", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "last_agent_routing_mode", lastAgentRoutingMode),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "enable_transcription", util.FalseValue),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "media_settings_callback"+".0.mode", callbackModeAgentFirst),
					provider.TestDefaultHomeDivision("genesyscloud_routing_queue."+queueResourceLabel1),
					validateMediaSettings(queueResourceLabel1, "media_settings_call", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_callback", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_chat", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_email", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateMediaSettings(queueResourceLabel1, "media_settings_message", alertTimeout1, util.FalseValue, slPercent1, slDuration1),
					validateAgentOwnedRouting(queueResourceLabel1, "agent_owned_routing", util.TrueValue, callbackHours, callbackHours),
					validateRoutingRules(queueResourceLabel1, 0, routingRuleOpAny, "50", "6"),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel1,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueFlows(t *testing.T) {
	var (
		queueResourceLabel1   = "test-queue"
		queueName1            = "Terraform Test Queue1-" + uuid.NewString()
		queueResourceFullPath = ResourceType + "." + queueResourceLabel1

		queueFlowResourceLabel1          = "test_flow1"
		queueFlowResourceLabel2          = "test_flow2"
		emailInQueueFlowResourceLabel1   = "email_test_flow1"
		emailInQueueFlowResourceLabel2   = "email_test_flow2"
		messageInQueueFlowResourceLabel1 = "message_test_flow1"
		messageInQueueFlowResourceLabel2 = "message_test_flow2"
		inqueueCallFlowName              = "TF Test inqueueCall Flow " + uuid.NewString()
		inqueueEmailFlowName             = "TF Test inqueueEmail Flow " + uuid.NewString()
		inqueueShortMessageFlowName      = "TF Test inqueueShortMessage Flow " + uuid.NewString()
		queueFlowFilePath1               = filepath.Join(testrunner.RootDir, "examples/resources/genesyscloud_flow/inboundcall_flow_example.yaml")
		queueFlowFilePath2               = filepath.Join(testrunner.RootDir, "examples/resources/genesyscloud_flow/inboundcall_flow_example2.yaml")
		queueFlowFilePath3               = filepath.Join(testrunner.RootDir, "examples/resources/genesyscloud_flow/inboundcall_flow_example3.yaml")

		queueFlowInqueueCallConfig    = getBasicInQueueCallFlow(inqueueCallFlowName)
		inQueueShortMessageFlowConfig = getBasicInQueueShortMessageFlow(inqueueShortMessageFlowName)

		//variables for testing 'on_hold_prompt_id'
		userPromptResourceLabel1    = "test-user_prompt_1"
		userPromptName1             = "TestUserPrompt_1" + strings.Replace(uuid.NewString(), "-", "", -1)
		userPromptDescription1      = "Test description"
		userPromptResourceLang1     = "en-us"
		userPromptResourceText1     = "This is a test greeting!"
		userPromptResourceFileName2 = testrunner.GetTestDataPath("resource", userPrompt.ResourceType, "test-prompt-02.wav")
		userPromptResourceTTS1      = "This is a test greeting!"
		userPromptAsset1            = userPrompt.UserPromptResourceStruct{
			Language:        userPromptResourceLang1,
			Tts_string:      strconv.Quote(userPromptResourceTTS1),
			Text:            util.NullValue,
			Filename:        util.NullValue,
			FileContentHash: util.NullValue,
		}
		userPromptAsset2 = userPrompt.UserPromptResourceStruct{
			Language:        userPromptResourceLang1,
			Tts_string:      util.NullValue,
			Text:            strconv.Quote(userPromptResourceText1),
			Filename:        strconv.Quote(userPromptResourceFileName2),
			FileContentHash: userPromptResourceFileName2,
		}

		userPromptResources1 = []*userPrompt.UserPromptResourceStruct{&userPromptAsset1}
		userPromptResources2 = []*userPrompt.UserPromptResourceStruct{&userPromptAsset2}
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

	emailInQueueFlowInboundcallConfig2 := getBasicInQueueEmailFlow(inqueueEmailFlowName, homeDivisionName)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: architectFlow.GenerateFlowResource(
					queueFlowResourceLabel1,
					queueFlowFilePath1,
					queueFlowInqueueCallConfig,
					false,
				) + architectFlow.GenerateFlowResource(
					emailInQueueFlowResourceLabel1,
					queueFlowFilePath2,
					emailInQueueFlowInboundcallConfig2,
					false,
				) + architectFlow.GenerateFlowResource(
					messageInQueueFlowResourceLabel1,
					queueFlowFilePath3,
					inQueueShortMessageFlowConfig,
					false,
				) + userPrompt.GenerateUserPromptResource(&userPrompt.UserPromptStruct{
					ResourceLabel: userPromptResourceLabel1,
					Name:          userPromptName1,
					Description:   strconv.Quote(userPromptDescription1),
					Resources:     userPromptResources1,
				}) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName1,
					"queue_flow_id = genesyscloud_flow."+queueFlowResourceLabel1+".id",
					"email_in_queue_flow_id = genesyscloud_flow."+emailInQueueFlowResourceLabel1+".id",
					"message_in_queue_flow_id = genesyscloud_flow."+messageInQueueFlowResourceLabel1+".id",
					"on_hold_prompt_id = genesyscloud_architect_user_prompt."+userPromptResourceLabel1+".id",
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "queue_flow_id", "genesyscloud_flow."+queueFlowResourceLabel1, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "email_in_queue_flow_id", "genesyscloud_flow."+emailInQueueFlowResourceLabel1, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "message_in_queue_flow_id", "genesyscloud_flow."+messageInQueueFlowResourceLabel1, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "on_hold_prompt_id", "genesyscloud_architect_user_prompt."+userPromptResourceLabel1, "id"),
				),
			},
			{
				// Update queue fields to null before deleting re-creating flows to avoid errors
				Config: architectFlow.GenerateFlowResource(
					queueFlowResourceLabel1,
					queueFlowFilePath1,
					queueFlowInqueueCallConfig,
					false,
				) + architectFlow.GenerateFlowResource(
					emailInQueueFlowResourceLabel1,
					queueFlowFilePath2,
					emailInQueueFlowInboundcallConfig2,
					false,
				) + architectFlow.GenerateFlowResource(
					messageInQueueFlowResourceLabel1,
					queueFlowFilePath3,
					inQueueShortMessageFlowConfig,
					false,
				) + userPrompt.GenerateUserPromptResource(&userPrompt.UserPromptStruct{
					ResourceLabel: userPromptResourceLabel1,
					Name:          userPromptName1,
					Description:   strconv.Quote(userPromptDescription1),
					Resources:     userPromptResources1,
				}) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName1,
					"queue_flow_id = null",
					"email_in_queue_flow_id = null",
					"message_in_queue_flow_id = null",
					"on_hold_prompt_id = null",
				),
			},
			{
				// Create the new (v2) flows first, but keep the queue flow references null.
				// This lets the flows finish publishing and propagate to the routing service
				// before the queue tries to reference them. Referencing a flow in the same
				// apply that creates it causes a 400 "flow is not active/published" error
				// due to publish -> routing-service propagation lag.
				Config: architectFlow.GenerateFlowResource(
					queueFlowResourceLabel2,
					queueFlowFilePath1,
					queueFlowInqueueCallConfig,
					false,
				) + architectFlow.GenerateFlowResource(
					emailInQueueFlowResourceLabel2,
					queueFlowFilePath2,
					emailInQueueFlowInboundcallConfig2,
					false,
				) + architectFlow.GenerateFlowResource(
					messageInQueueFlowResourceLabel2,
					queueFlowFilePath3,
					inQueueShortMessageFlowConfig,
					false,
				) + userPrompt.GenerateUserPromptResource(&userPrompt.UserPromptStruct{
					ResourceLabel: userPromptResourceLabel1,
					Name:          userPromptName1,
					Description:   strconv.Quote(userPromptDescription1),
					Resources:     userPromptResources2,
				}) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName1,
					"queue_flow_id = null",
					"email_in_queue_flow_id = null",
					"message_in_queue_flow_id = null",
					"on_hold_prompt_id = null",
				),
			},
			{
				// Now that the v2 flows exist and have had time to become active/published,
				// update the queue to reference them. The PreConfig sleep waits for the
				// publish state to propagate to the routing service.
				PreConfig: func() {
					// Wait for the newly created flows to be fully published and active
					// (propagated to the routing service) before referencing them. The
					// publish -> routing-service propagation delay is variable and has been
					// observed to exceed 45-60s, so wait longer here.
					time.Sleep(90 * time.Second)
				},
				Config: architectFlow.GenerateFlowResource(
					queueFlowResourceLabel2,
					queueFlowFilePath1,
					queueFlowInqueueCallConfig,
					false,
				) + architectFlow.GenerateFlowResource(
					emailInQueueFlowResourceLabel2,
					queueFlowFilePath2,
					emailInQueueFlowInboundcallConfig2,
					false,
				) + architectFlow.GenerateFlowResource(
					messageInQueueFlowResourceLabel2,
					queueFlowFilePath3,
					inQueueShortMessageFlowConfig,
					false,
				) + userPrompt.GenerateUserPromptResource(&userPrompt.UserPromptStruct{
					ResourceLabel: userPromptResourceLabel1,
					Name:          userPromptName1,
					Description:   strconv.Quote(userPromptDescription1),
					Resources:     userPromptResources2,
				}) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName1,
					"queue_flow_id = genesyscloud_flow."+queueFlowResourceLabel2+".id",
					"email_in_queue_flow_id = genesyscloud_flow."+emailInQueueFlowResourceLabel2+".id",
					"message_in_queue_flow_id = genesyscloud_flow."+messageInQueueFlowResourceLabel2+".id",
					"on_hold_prompt_id = genesyscloud_architect_user_prompt."+userPromptResourceLabel1+".id",
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "queue_flow_id", "genesyscloud_flow."+queueFlowResourceLabel2, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "email_in_queue_flow_id", "genesyscloud_flow."+emailInQueueFlowResourceLabel2, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "message_in_queue_flow_id", "genesyscloud_flow."+messageInQueueFlowResourceLabel2, "id"),
					resource.TestCheckResourceAttrPair(queueResourceFullPath, "on_hold_prompt_id", "genesyscloud_architect_user_prompt."+userPromptResourceLabel1, "id"),
				),
			},
			{
				// Import/Read
				ResourceName:      queueResourceFullPath,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueSkillgroupMembers(t *testing.T) {
	var (
		queueResourceLabel = "test-queue"
		queueName          = "tf test queue" + uuid.NewString()

		user1ResourceLabel = "user1"
		user1Name          = "user " + uuid.NewString()
		user1Email         = "user" + strings.Replace(uuid.NewString(), "-", "", -1) + "@example.com"

		user2ResourceLabel = "user2"
		user2Name          = "user " + uuid.NewString()
		user2Email         = "user" + strings.Replace(uuid.NewString(), "-", "", -1) + "@example.com"

		skillResourceLabel = "test-skill"
		skillName          = "Skill " + uuid.NewString()

		skillGroupResourceLabel = "test-skill-group"
		skillGroupName          = "tf test skillgroup " + uuid.NewString()
	)

	skillGroupConfig := fmt.Sprintf(`
	resource "genesyscloud_routing_skill_group" "%s" {
		name = "%s"
		skill_conditions = jsonencode(
			[
			  {
				"routingSkillConditions" : [
				  {
					"routingSkill" : "%s",
					"comparator" : "GreaterThan",
					"proficiency" : 2,
					"childConditions" : [{
					  "routingSkillConditions" : [],
					  "languageSkillConditions" : [],
					  "operation" : "And"
					}]
				  }
				],
				"languageSkillConditions" : [],
				"operation" : "And"
			}]
		)

		depends_on = [ genesyscloud_routing_skill.%s ]
	}
	`, skillGroupResourceLabel, skillGroupName, skillName, skillResourceLabel)

	user2Config := fmt.Sprintf(`
	resource "genesyscloud_user" "%s" {
		email = "%s"
		name = "%s"
		routing_skills {
			skill_id    = genesyscloud_routing_skill.%s.id
			proficiency = 4.5
		}
	}
	`, user2ResourceLabel, user2Email, user2Name, skillResourceLabel)

	/*
		Assign 1 user to the queue via the members set
		Assign 1 members based on a skill group
		Confirm that the length of `skill_groups` and `members` both equal 1
	*/
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					time.Sleep(10 * time.Second)
				},
				Config: routingSkill.GenerateRoutingSkillResource(
					skillResourceLabel,
					skillName,
				) + skillGroupConfig + user2Config +
					user.GenerateBasicUserResource(
						user1ResourceLabel,
						user1Email,
						user1Name,
					) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMemberBlock("genesyscloud_user."+user1ResourceLabel+".id", util.NullValue),
					fmt.Sprintf("skill_groups = [genesyscloud_routing_skill_group.%s.id]", skillGroupResourceLabel),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "skill_groups.#", "1"),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "members.#", "1"),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueMembers(t *testing.T) {
	var (
		queueResourceLabel        = "test-queue-members"
		queueName                 = "Terraform Test Queue3-" + uuid.NewString()
		queueMemberResourceLabel1 = "test-queue-user1"
		queueMemberResourceLabel2 = "test-queue-user2"
		queueMemberEmail1         = "terraform1-" + uuid.NewString() + "@queue1.com"
		queueMemberEmail2         = "terraform2-" + uuid.NewString() + "@queue2.com"
		queueMemberName1          = "Henry Terraform Test"
		queueMemberName2          = "Amanda Terraform Test"
		defaultQueueRingNum       = "1"
		queueRingNum              = "3"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create users
				Config: user.GenerateBasicUserResource(
					queueMemberResourceLabel1,
					queueMemberEmail1,
					queueMemberName1,
				) + user.GenerateBasicUserResource(
					queueMemberResourceLabel2,
					queueMemberEmail2,
					queueMemberName2,
				),
			},
			{
				PreConfig: func() {
					time.Sleep(30 * time.Second)
				},
				// Create queue also
				Config: user.GenerateBasicUserResource(
					queueMemberResourceLabel1,
					queueMemberEmail1,
					queueMemberName1,
				) + user.GenerateBasicUserResource(
					queueMemberResourceLabel2,
					queueMemberEmail2,
					queueMemberName2,
				) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMemberBlock("genesyscloud_user."+queueMemberResourceLabel1+".id", util.NullValue),
				),
				Check: resource.ComposeTestCheckFunc(
					validateMember("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_user."+queueMemberResourceLabel1, defaultQueueRingNum),
				),
			},
			{
				PreConfig: func() {
					time.Sleep(10 * time.Second)
				},
				// Update with another queue member and modify rings
				Config: user.GenerateBasicUserResource(
					queueMemberResourceLabel1,
					queueMemberEmail1,
					queueMemberName1,
				) + user.GenerateBasicUserResource(
					queueMemberResourceLabel2,
					queueMemberEmail2,
					queueMemberName2,
				) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMemberBlock("genesyscloud_user."+queueMemberResourceLabel1+".id", queueRingNum),
					GenerateMemberBlock("genesyscloud_user."+queueMemberResourceLabel2+".id", queueRingNum),
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
				),
				Check: resource.ComposeTestCheckFunc(
					validateMember("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_user."+queueMemberResourceLabel1, queueRingNum),
					validateMember("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_user."+queueMemberResourceLabel2, queueRingNum),
				),
			},
			{
				// Remove a queue member
				Config: user.GenerateBasicUserResource(
					queueMemberResourceLabel2,
					queueMemberEmail2,
					queueMemberName2,
				) + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMemberBlock("genesyscloud_user."+queueMemberResourceLabel2+".id", queueRingNum),
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
				),
				Check: resource.ComposeTestCheckFunc(
					validateMember("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_user."+queueMemberResourceLabel2, queueRingNum),
				),
				Destroy: true,
			},
			{
				// Remove all queue members
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
					GenerateBullseyeSettings("10"),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "members.%"),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel,
				ImportState:       true,
				ImportStateVerify: true,
				Destroy:           true,
			},
		},
		CheckDestroy: testVerifyQueuesAndUsersDestroyed,
	})
}

func TestAccResourceRoutingQueueWrapupCodes(t *testing.T) {
	var (
		queueResourceLabel       = "test-queue-wrapup"
		queueName                = "Terraform Test Queue-" + uuid.NewString()
		wrapupCodeResourceLabel1 = "test-wrapup-1"
		wrapupCodeResourceLabel2 = "test-wrapup-2"
		wrapupCodeResourceLabel3 = "test-wrapup-3"
		wrapupCodeName1          = "Terraform Test Code1-" + uuid.NewString()
		wrapupCodeName2          = "Terraform Test Code2-" + uuid.NewString()
		wrapupCodeName3          = "Terraform Test Code3-" + uuid.NewString()
		divResourceLabel         = "test-division"
		divName                  = "terraform-" + uuid.NewString()
		description              = "Terraform wrapup code description"
	)
	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create with two wrapup codes
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					"division_id = genesyscloud_auth_division."+divResourceLabel+".id",
					GenerateQueueWrapupCodes("genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel1+".id",
						"genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2+".id"),
				) + authDivision.GenerateAuthDivisionBasic(divResourceLabel, divName) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel1,
					wrapupCodeName1,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel2,
					wrapupCodeName2,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				),
				Check: resource.ComposeTestCheckFunc(
					validateQueueWrapupCode("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel1),
					validateQueueWrapupCode("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2),
				),
			},
			{
				// Update with another wrapup code
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					"division_id = genesyscloud_auth_division."+divResourceLabel+".id",
					GenerateQueueWrapupCodes(
						"genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel1+".id",
						"genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2+".id",
						"genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel3+".id"),
				) + authDivision.GenerateAuthDivisionBasic(divResourceLabel, divName) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel1,
					wrapupCodeName1,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel2,
					wrapupCodeName2,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel3,
					wrapupCodeName3,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				),
				Check: resource.ComposeTestCheckFunc(
					validateQueueWrapupCode("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel1),
					validateQueueWrapupCode("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2),
				),
			},
			{
				// Remove two wrapup codes
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					"division_id = genesyscloud_auth_division."+divResourceLabel+".id",
					GenerateQueueWrapupCodes("genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2+".id"),
				) + authDivision.GenerateAuthDivisionBasic(divResourceLabel, divName) + routingWrapupcode.GenerateRoutingWrapupcodeResource(
					wrapupCodeResourceLabel2,
					wrapupCodeName2,
					"genesyscloud_auth_division."+divResourceLabel+".id",
					description,
				),
				Check: resource.ComposeTestCheckFunc(
					validateQueueWrapupCode("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_wrapupcode."+wrapupCodeResourceLabel2),
				),
			},
			{
				// Remove all wrapup codes
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					"division_id = genesyscloud_auth_division."+divResourceLabel+".id",
					GenerateQueueWrapupCodes(),
				) + authDivision.GenerateAuthDivisionBasic(divResourceLabel, divName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "wrapup_codes.%"),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueDirectRouting(t *testing.T) {
	var (
		queueResourceLabel1 = "test-queue-direct"
		queueResourceLabel2 = "test-queue"
		queueName1          = "Terraform Test Queue1-" + uuid.NewString()
		queueName2          = "Terraform Test Queue2-" + uuid.NewString()
		queueName3          = "Terraform Test Queue3-" + uuid.NewString()
		agentWaitSeconds1   = "200"
		waitForAgent1       = "true"
		agentWaitSeconds2   = "300"
		waitForAgent2       = "false"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: generateRoutingQueueResourceBasic(queueResourceLabel2, queueName2) +
					generateRoutingQueueResourceBasicWithDepends(
						queueResourceLabel1,
						"genesyscloud_routing_queue."+queueResourceLabel2,
						queueName1,
						generateDirectRouting(
							agentWaitSeconds1, // agentWaitSeconds
							waitForAgent1,     // waitForAgent
							"true",            // callUseAgentAddressOutbound
							"true",            // emailUseAgentAddressOutbound
							"true",            // messageUseAgentAddressOutbound
							"backup_queue_id = genesyscloud_routing_queue."+queueResourceLabel2+".id",
						),
					),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					validateDirectRouting(queueResourceLabel1, agentWaitSeconds1, waitForAgent1, "true", "true", "true"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "direct_routing.0.backup_queue_id", "genesyscloud_routing_queue."+queueResourceLabel2, "id"),
				),
			},
			{
				// Update
				Config: generateRoutingQueueResourceBasic(queueResourceLabel2, queueName3) +
					generateRoutingQueueResourceBasicWithDepends(
						queueResourceLabel1,
						"genesyscloud_routing_queue."+queueResourceLabel2,
						queueName1,
						generateDirectRouting(
							agentWaitSeconds2, // agentWaitSeconds
							waitForAgent2,     // waitForAgent
							"true",            // callUseAgentAddressOutbound
							"true",            // emailUseAgentAddressOutbound
							"true",            // messageEnabled
							"backup_queue_id = genesyscloud_routing_queue."+queueResourceLabel2+".id",
						),
					),
				Check: resource.ComposeTestCheckFunc(
					validateDirectRouting(queueResourceLabel1, agentWaitSeconds2, waitForAgent2, "true", "true", "true"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "direct_routing.0.backup_queue_id", "genesyscloud_routing_queue."+queueResourceLabel2, "id"),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel1,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueDirectRoutingNoBackup(t *testing.T) {
	var (
		queueResourceLabel1 = "test-queue-direct"
		queueName1          = "Terraform Test Queue1-" + uuid.NewString()
		queueName2          = "Terraform Test Queue2-" + uuid.NewString()
		agentWaitSeconds1   = "200"
		waitForAgent1       = "true"
		agentWaitSeconds2   = "300"
		waitForAgent2       = "false"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: generateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName1,
					generateDirectRouting(
						agentWaitSeconds1, // agentWaitSeconds
						waitForAgent1,     // waitForAgent
						"true",            // callUseAgentAddressOutbound
						"true",            // emailUseAgentAddressOutbound
						"true",            // messageUseAgentAddressOutbound
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel1, "name", queueName1),
					validateDirectRouting(queueResourceLabel1, agentWaitSeconds1, waitForAgent1, "true", "true", "true"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "direct_routing.0.backup_queue_id", "genesyscloud_routing_queue."+queueResourceLabel1, "id"), // set to itself by Backend logic
				),
			},
			{
				// Update
				Config: generateRoutingQueueResourceBasic(
					queueResourceLabel1,
					queueName2,
					generateDirectRouting(
						agentWaitSeconds2, // agentWaitSeconds
						waitForAgent2,     // waitForAgent
						"true",            // callUseAgentAddressOutbound
						"true",            // emailUseAgentAddressOutbound
						"true",            // messageEnabled
					),
				),
				Check: resource.ComposeTestCheckFunc(
					validateDirectRouting(queueResourceLabel1, agentWaitSeconds2, waitForAgent2, "true", "true", "true"),
					resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+queueResourceLabel1, "direct_routing.0.backup_queue_id", "genesyscloud_routing_queue."+queueResourceLabel1, "id"), // set to itself by Backend logic
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel1,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueCallbackCustomerFirst(t *testing.T) {
	var (
		queueResourceLabel        = "test-queue-callback-customer-first"
		queueName                 = "Terraform Test Queue CustomerFirst-" + uuid.NewString()
		alertTimeout              = "7"
		slPercent                 = "0.5"
		slDuration                = "1000"
		liveVoiceReactionType     = "TransferToQueue"
		answerMachineReactionType = "HangUp"
		callbackModeCustomerFirst = "CustomerFirst"
		maxRetryCount1            = "3"
		retryDelaySeconds1        = "300"
		maxRetryCount2            = "0"
		retryDelaySeconds2        = "60"
		pacingModifier            = "1.5"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMediaSettingsCallBack(
						"media_settings_callback",
						alertTimeout,
						util.FalseValue,
						slPercent,
						slDuration,
						util.FalseValue,
						"0",
						"0",
						"mode = "+strconv.Quote(callbackModeCustomerFirst),
						"live_voice_reaction_type = "+strconv.Quote(liveVoiceReactionType),
						"answering_machine_reaction_type = "+strconv.Quote(answerMachineReactionType),
						"pacing_modifier = "+pacingModifier,
						"max_retry_count = "+maxRetryCount1,
						"retry_delay_seconds = "+retryDelaySeconds1,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "name", queueName),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.mode", callbackModeCustomerFirst),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.live_voice_reaction_type", liveVoiceReactionType),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.answering_machine_reaction_type", answerMachineReactionType),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.pacing_modifier", pacingModifier),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.max_retry_count", maxRetryCount1),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.retry_delay_seconds", retryDelaySeconds1),
					validateMediaSettings(queueResourceLabel, "media_settings_callback", alertTimeout, util.FalseValue, slPercent, slDuration),
				),
			},
			{
				// Update
				Config: GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMediaSettingsCallBack(
						"media_settings_callback",
						alertTimeout,
						util.FalseValue,
						slPercent,
						slDuration,
						util.FalseValue,
						"0",
						"0",
						"mode = "+strconv.Quote(callbackModeCustomerFirst),
						"live_voice_reaction_type = "+strconv.Quote(liveVoiceReactionType),
						"answering_machine_reaction_type = "+strconv.Quote(answerMachineReactionType),
						"pacing_modifier = "+pacingModifier,
						"max_retry_count = "+maxRetryCount2,
						"retry_delay_seconds = "+retryDelaySeconds2,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "name", queueName),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.mode", callbackModeCustomerFirst),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.live_voice_reaction_type", liveVoiceReactionType),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.answering_machine_reaction_type", answerMachineReactionType),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.pacing_modifier", pacingModifier),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.max_retry_count", maxRetryCount2),
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "media_settings_callback.0.retry_delay_seconds", retryDelaySeconds2),
					validateMediaSettings(queueResourceLabel, "media_settings_callback", alertTimeout, util.FalseValue, slPercent, slDuration),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func TestAccResourceRoutingQueueCallbackEdgeGroupAndSite(t *testing.T) {
	t.Parallel()
	var (
		queueResourceLabel     = "test-queue-callback-edgegroup-site"
		queueName              = "TF Queue EdgeGroup Site " + uuid.NewString()
		alertTimeout           = "7"
		slPercent              = "0.5"
		slDuration             = "1000"
		callbackMode           = "CustomerFirst"
		maxCallbackDelayHours1 = "168"
		maxCallbackDelayHours2 = "336"

		// Edge group prerequisites
		trunkBaseResourceLabel = "trunk_base_for_eg"
		trunkBaseName          = "TF Trunk Base " + uuid.NewString()
		edgeGroupResourceLabel = "edge_group_for_queue"
		edgeGroupName          = "TF Edge Group " + uuid.NewString()
	)

	// Look up any managed site (no hardcoded name — works in all regions)
	siteID, err := getManagedSiteId()
	if err != nil {
		t.Skipf("Skipping test: could not find a managed site: %v", err)
	}

	// Trunk base settings (required dependency for edge group)
	trunkBaseConfig := tbs.GenerateTrunkBaseSettingsResourceWithCustomAttrs(
		trunkBaseResourceLabel,
		trunkBaseName,
		"",
		"phone_connections_webrtc.json",
		"PHONE",
		false,
	)

	// Edge group resource
	edgeGroupConfig := edgeGroup.GenerateEdgeGroupResourceWithCustomAttrs(
		edgeGroupResourceLabel,
		edgeGroupName,
		"test edge group for routing queue callback",
		false,
		false,
		edgeGroup.GeneratePhoneTrunkBaseIds("genesyscloud_telephony_providers_edges_trunkbasesettings."+trunkBaseResourceLabel+".id"),
	)

	edgeGroupRef := "genesyscloud_telephony_providers_edges_edge_group." + edgeGroupResourceLabel + ".id"
	queuePath := "genesyscloud_routing_queue." + queueResourceLabel

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Step 1: Create with edge_group_id
				Config: trunkBaseConfig + edgeGroupConfig + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMediaSettingsCallBack(
						"media_settings_callback",
						alertTimeout,
						util.FalseValue,
						slPercent,
						slDuration,
						util.FalseValue,
						"0",
						"0",
						"mode = "+strconv.Quote(callbackMode),
						"live_voice_reaction_type = "+strconv.Quote("TransferToQueue"),
						"answering_machine_reaction_type = "+strconv.Quote("HangUp"),
						"edge_group_id = "+edgeGroupRef,
						"enable_agent_reservation = "+util.TrueValue,
						"max_callback_delay_hours = "+maxCallbackDelayHours1,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(queuePath, "name", queueName),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.mode", callbackMode),
					resource.TestCheckResourceAttrPair(queuePath, "media_settings_callback.0.edge_group_id",
						"genesyscloud_telephony_providers_edges_edge_group."+edgeGroupResourceLabel, "id"),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.enable_agent_reservation", util.TrueValue),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.max_callback_delay_hours", maxCallbackDelayHours1),
				),
			},
			{
				// Step 2: Update — switch from edge_group_id to site_id, and flip/change the two
				// new fields to prove they round-trip on update too (not just create). Flipping
				// enable_agent_reservation to false in particular proves the build side force-sends
				// an explicit false instead of silently dropping it (see GetNillableValueFromMap's
				// allowZeroValue usage in buildSdkMediaSettingCallback).
				Config: trunkBaseConfig + edgeGroupConfig + GenerateRoutingQueueResourceBasic(
					queueResourceLabel,
					queueName,
					GenerateMediaSettingsCallBack(
						"media_settings_callback",
						alertTimeout,
						util.FalseValue,
						slPercent,
						slDuration,
						util.FalseValue,
						"0",
						"0",
						"mode = "+strconv.Quote(callbackMode),
						"live_voice_reaction_type = "+strconv.Quote("TransferToQueue"),
						"answering_machine_reaction_type = "+strconv.Quote("HangUp"),
						"site_id = "+strconv.Quote(siteID),
						"enable_agent_reservation = "+util.FalseValue,
						"max_callback_delay_hours = "+maxCallbackDelayHours2,
					),
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(queuePath, "name", queueName),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.mode", callbackMode),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.site_id", siteID),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.edge_group_id", ""),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.enable_agent_reservation", util.FalseValue),
					resource.TestCheckResourceAttr(queuePath, "media_settings_callback.0.max_callback_delay_hours", maxCallbackDelayHours2),
				),
			},
			{
				// Step 3: Import/Read
				ResourceName:      queuePath,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

// getManagedSiteId returns the ID of any managed site in the org.
// Does not hardcode a site name — works across all regions and CI environments.
func getManagedSiteId() (string, error) {
	sdkConfig, err := provider.AuthorizeSdk()
	if err != nil {
		return "", fmt.Errorf("error authorizing SDK: %v", err)
	}
	api := platformclientv2.NewTelephonyProvidersEdgeApiWithConfig(sdkConfig)
	data, _, err := api.GetTelephonyProvidersEdgesSites(1, 1, "", "", "", "", true, nil)
	if err != nil {
		return "", fmt.Errorf("error querying managed sites: %v", err)
	}
	if data.Entities == nil || len(*data.Entities) == 0 {
		return "", fmt.Errorf("no managed site found in this org")
	}
	return *(*data.Entities)[0].Id, nil
}

func TestAccResourceRoutingQueueCannedResponseLibraryIds(t *testing.T) {
	t.Parallel()
	var (
		resourceLabel = "queue_with_lib_ids"
		queueNameAttr = "tf test queue" + uuid.NewString()
		queueFullPath = ResourceType + "." + resourceLabel

		library1Label        = "lib1"
		library1NameAttr     = "tf test library " + uuid.NewString()
		lib1FullResourcePath = responseManagementLibrary.ResourceType + "." + library1Label

		library2Label        = "lib2"
		library2NameAttr     = "tf test library " + uuid.NewString()
		lib2FullResourcePath = responseManagementLibrary.ResourceType + "." + library2Label

		library3Label        = "lib3"
		library3NameAttr     = "tf test library " + uuid.NewString()
		lib3FullResourcePath = responseManagementLibrary.ResourceType + "." + library3Label
	)

	lib1Config := responseManagementLibrary.GenerateResponseManagementLibraryResource(library1Label, library1NameAttr)
	lib2Config := responseManagementLibrary.GenerateResponseManagementLibraryResource(library2Label, library2NameAttr)
	lib3Config := responseManagementLibrary.GenerateResponseManagementLibraryResource(library3Label, library3NameAttr)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				Config: lib1Config + lib2Config + lib3Config + fmt.Sprintf(`
resource "%s" "%s" {
	name = "%s"
	canned_response_libraries {
		mode        = "SelectedOnly"
		library_ids = [
			%s,
			%s,
			%s
		]
	}
}
`, ResourceType, resourceLabel, queueNameAttr, lib1FullResourcePath+".id", lib2FullResourcePath+".id", lib3FullResourcePath+".id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(queueFullPath, "name", queueNameAttr),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.mode", "SelectedOnly"),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.library_ids.#", "3"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib1FullResourcePath, "id"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib2FullResourcePath, "id"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib3FullResourcePath, "id"),
				),
			},
			// update just the description
			{
				Config: lib1Config + lib2Config + lib3Config + fmt.Sprintf(`
resource "%s" "%s" {
	name        = "%s"
	description = "Foobar"
	canned_response_libraries {
		mode        = "SelectedOnly"
		library_ids = [
			%s,
			%s,
			%s
		]
	}
}
`, ResourceType, resourceLabel, queueNameAttr, lib1FullResourcePath+".id", lib2FullResourcePath+".id", lib3FullResourcePath+".id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(queueFullPath, "name", queueNameAttr),
					resource.TestCheckResourceAttr(queueFullPath, "description", "Foobar"),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.mode", "SelectedOnly"),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.library_ids.#", "3"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib1FullResourcePath, "id"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib2FullResourcePath, "id"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib3FullResourcePath, "id"),
				),
			},
			// update description and library_ids
			{
				Config: lib1Config + lib2Config + lib3Config + fmt.Sprintf(`
resource "%s" "%s" {
	name        = "%s"
	description = "Foo"
	canned_response_libraries {
		mode        = "SelectedOnly"
		library_ids = [
			%s,
			%s
		]
	}
}
`, ResourceType, resourceLabel, queueNameAttr, lib1FullResourcePath+".id", lib2FullResourcePath+".id"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(queueFullPath, "name", queueNameAttr),
					resource.TestCheckResourceAttr(queueFullPath, "description", "Foo"),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.mode", "SelectedOnly"),
					resource.TestCheckResourceAttr(queueFullPath, "canned_response_libraries.0.library_ids.#", "2"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib1FullResourcePath, "id"),
					util.ValidateResourceAttributeInArray(queueFullPath, "canned_response_libraries.0.library_ids", lib2FullResourcePath, "id"),
				),
			},
			{
				// Import/Read
				ResourceName:      queueFullPath,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testVerifyQueuesDestroyed,
	})
}

func addMemberToQueue(queueResourcePath, userResourcePath string) resource.TestCheckFunc {
	getResourceGuidFromState := func(state *terraform.State, resourcePath string) (string, error) {
		resourceState, ok := state.RootModule().Resources[resourcePath]
		if !ok {
			return "", fmt.Errorf("failed to find resourceState %s in state", resourcePath)
		}
		return resourceState.Primary.ID, nil
	}

	return func(state *terraform.State) error {
		sdkConfig, err := provider.AuthorizeSdk()
		if err != nil {
			log.Fatal(err)
		}

		apiInstance := platformclientv2.NewRoutingApiWithConfig(sdkConfig)

		queueID, err := getResourceGuidFromState(state, queueResourcePath)
		if err != nil {
			return err
		}

		userID, err := getResourceGuidFromState(state, userResourcePath)
		if err != nil {
			return err
		}

		log.Printf("adding member %s to queue %s", userID, queueID)

		const deleteMembers = false
		body := []platformclientv2.Writableentity{{Id: &userID}}
		if _, err := apiInstance.PostRoutingQueueMembers(queueID, body, deleteMembers); err != nil {
			return fmt.Errorf("failed to add member to queue %s: %v", queueID, err)
		}

		log.Printf("added member %s to queue %s", userID, queueID)

		time.Sleep(3 * time.Second)
		return nil
	}
}

func testVerifyQueuesDestroyed(state *terraform.State) error {
	routingAPI := platformclientv2.NewRoutingApi()
	for _, rs := range state.RootModule().Resources {
		if rs.Type != "genesyscloud_routing_queue" {
			continue
		}
		queue, resp, err := routingAPI.GetRoutingQueue(rs.Primary.ID, nil, false)
		if queue != nil {
			return fmt.Errorf("queue (%s) still exists", rs.Primary.ID)
		} else if util.IsStatus404(resp) {
			// Queue not found as expected
			continue
		} else {
			// Unexpected error
			return fmt.Errorf("Unexpected error: %s", err)
		}
	}
	// Success. All queues destroyed
	return nil
}

func testVerifyQueuesAndUsersDestroyed(state *terraform.State) error {
	routingAPI := platformclientv2.NewRoutingApi()
	usersAPI := platformclientv2.NewUsersApi()
	for _, rs := range state.RootModule().Resources {
		if rs.Type == "genesyscloud_routing_queue" {
			queue, resp, err := routingAPI.GetRoutingQueue(rs.Primary.ID, nil, false)
			if queue != nil {
				return fmt.Errorf("Queue (%s) still exists", rs.Primary.ID)
			} else if util.IsStatus404(resp) {
				// Queue not found as expected
				continue
			} else {
				// Unexpected error
				return fmt.Errorf("Unexpected error: %s", err)
			}
		}
		if rs.Type == "genesyscloud_user" {
			if err := checkUserDeleted(rs.Primary.ID)(state); err == nil {
				continue
			}
			user, resp, err := usersAPI.GetUser(rs.Primary.ID, nil, "", nil, "")
			if user != nil {
				return fmt.Errorf("User Resource (%s) still exists", rs.Primary.ID)
			} else if util.IsStatus404(resp) {
				// User not found as expected
				continue
			} else {
				// Unexpected error
				return fmt.Errorf("Unexpected error: %s", err)
			}
		}
	}
	// Success. All queues destroyed
	return nil
}

func validateMediaSettings(resourceLabel, settingsAttr, alertingTimeout, enableAutoAnswer, slPercent, slDurationMs string) resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, settingsAttr+".0.alerting_timeout_sec", alertingTimeout),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, settingsAttr+".0.service_level_percentage", slPercent),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, settingsAttr+".0.service_level_duration_ms", slDurationMs),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, settingsAttr+".0.enable_auto_answer", enableAutoAnswer),
	)
}

func validateAgentOwnedRouting(resourceLabel string, agentattr, enableAgentOwnedCallBacks string, maxOwnedCallBackHours string, maxOwnedCallBackDelayHours string) resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, agentattr+".0.enable_agent_owned_callbacks", enableAgentOwnedCallBacks),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, agentattr+".0.max_owned_callback_hours", maxOwnedCallBackHours),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, agentattr+".0.max_owned_callback_delay_hours", maxOwnedCallBackDelayHours),
	)
}

func validateConditionalGroupActivation(queueResourceLabel, groupResourceLabel string) resource.TestCheckFunc {
	// checks that values equal what is defined in resource_genesyscloud_routing_queue_utils.GenerateConditionalGroupActivation()
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.pilot_rule.0.condition_expression", "C1"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.pilot_rule.0.conditions.0.simple_metric.0.metric", "EstimatedWaitTime"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.pilot_rule.0.conditions.0.simple_metric.0.queue_id", ""),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.pilot_rule.0.conditions.0.operator", "GreaterThan"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.pilot_rule.0.conditions.0.value", "30"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.condition_expression", "C1 or C2"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.0.simple_metric.0.metric", "EstimatedWaitTime"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.0.operator", "GreaterThan"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.0.value", "60"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.1.simple_metric.0.metric", "EstimatedWaitTime"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.1.operator", "LessThan"),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.conditions.1.value", "90"),
		resource.TestCheckTypeSetElemNestedAttrs("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.groups.*", map[string]string{
			"member_group_type": "GROUP",
		}),
		resource.TestCheckTypeSetElemAttrPair("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.0.rules.0.groups.*.member_group_id", "genesyscloud_group."+groupResourceLabel, "id"),
	)
}

func generateRoutingQueueResourceBasic(resourceLabel string, name string, nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_routing_queue" "%s" {
		name = "%s"
		%s
	}
	`, resourceLabel, name, strings.Join(nestedBlocks, "\n"))
}

// Used when testing skills group dependencies.
func generateRoutingQueueResourceBasicWithDepends(resourceLabel string, dependsOn string, name string, nestedBlocks ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_routing_queue" "%s" {
		depends_on = [%s]
		name = "%s"
		%s
	}
	`, resourceLabel, dependsOn, name, strings.Join(nestedBlocks, "\n"))
}

func generateDirectRouting(
	agentWaitSeconds string,
	waitForAgent string,
	callUseAgentAddressOutbound string,
	emailUseAgentAddressOutbound string,
	messageUseAgentAddressOutbound string,
	extraArgs ...string) string {
	return fmt.Sprintf(` direct_routing {
		agent_wait_seconds = %s
		wait_for_agent = %s
		call_use_agent_address_outbound = %s
		email_use_agent_address_outbound = %s
		message_use_agent_address_outbound = %s
		%s
	}
	`,
		agentWaitSeconds,
		waitForAgent,
		callUseAgentAddressOutbound,
		emailUseAgentAddressOutbound,
		messageUseAgentAddressOutbound,
		strings.Join(extraArgs, "\n"))
}

func validateRoutingRules(resourceLabel string, ringNum int, operator string, threshold string, waitSec string) resource.TestCheckFunc {
	ringNumStr := strconv.Itoa(ringNum)
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "routing_rules."+ringNumStr+".operator", operator),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "routing_rules."+ringNumStr+".threshold", threshold),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "routing_rules."+ringNumStr+".wait_seconds", waitSec),
	)
}

func validateBullseyeSettings(resourceLabel string, numRings int, timeout string, skillToRemove string) resource.TestCheckFunc {
	var checks []resource.TestCheckFunc
	for i := 0; i < numRings; i++ {
		ringNum := strconv.Itoa(i)
		checks = append(checks,
			resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "bullseye_rings."+ringNum+".expansion_timeout_seconds", timeout))

		if skillToRemove != "" {
			checks = append(checks,
				resource.TestCheckResourceAttrPair("genesyscloud_routing_queue."+resourceLabel, "bullseye_rings."+ringNum+".skills_to_remove.0", skillToRemove, "id"))
		} else {
			checks = append(checks,
				resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "bullseye_rings."+ringNum+".skills_to_remove.#", "0"))
		}
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

func validateMember(queueResourcePath string, userResourcePath string, ringNum string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		queueResource, ok := state.RootModule().Resources[queueResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find queue %s in state", queueResourcePath)
		}
		queueID := queueResource.Primary.ID

		userResource, ok := state.RootModule().Resources[userResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find user %s in state", userResourcePath)
		}
		userID := userResource.Primary.ID

		numMembersAttr, ok := queueResource.Primary.Attributes["members.#"]
		if !ok {
			return fmt.Errorf("No members found for queue %s in state", queueID)
		}

		numMembers, _ := strconv.Atoi(numMembersAttr)
		for i := 0; i < numMembers; i++ {
			if queueResource.Primary.Attributes["members."+strconv.Itoa(i)+".user_id"] == userID {
				if queueResource.Primary.Attributes["members."+strconv.Itoa(i)+".ring_num"] == ringNum {
					// Found user with correct ring
					return nil
				}
				return fmt.Errorf("Member %s found for queue %s with incorrect ring_num", userID, queueID)
			}
		}

		return fmt.Errorf("Member %s not found for queue %s in state", userID, queueID)
	}
}

// Validate groups and skill group fields.
func validateGroups(queueResourcePath string, skillGroupResourcePath string, groupResourcePath string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		skillGroupResource, ok := state.RootModule().Resources[skillGroupResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find skillGroup %s in state", skillGroupResourcePath)
		}

		groupResource, ok := state.RootModule().Resources[groupResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find group %s in state", groupResourcePath)
		}

		queueResource, ok := state.RootModule().Resources[queueResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find queue %s in state", queueResourcePath)
		}

		queueID := queueResource.Primary.ID
		skillGroupID := skillGroupResource.Primary.ID
		groupID := groupResource.Primary.ID

		numSkillGroupAttr, ok := queueResource.Primary.Attributes["skill_groups.#"]
		if !ok {
			return fmt.Errorf("No skill_groups found for queue %s in state", queueID)
		}

		numGroupAttr, ok := queueResource.Primary.Attributes["groups.#"]
		if !ok {
			return fmt.Errorf("No groups found for queue %s in state", queueID)
		}

		foundSkillGroup := false
		numSkillGroups, _ := strconv.Atoi(numSkillGroupAttr)
		for i := 0; i < numSkillGroups; i++ {
			if queueResource.Primary.Attributes["skill_groups."+strconv.Itoa(i)] == skillGroupID {
				foundSkillGroup = true
				break
			}
		}
		if !foundSkillGroup {
			return fmt.Errorf("Skill group id %s not found for queue %s in state", skillGroupID, queueID)
		}

		numGroups, _ := strconv.Atoi(numGroupAttr)
		for i := 0; i < numGroups; i++ {
			if queueResource.Primary.Attributes["groups."+strconv.Itoa(i)] == groupID {
				// Found  group
				return nil
			}
		}
		return fmt.Errorf("Group id %s not found for queue %s in state", groupID, queueID)
	}
}

func validateQueueWrapupCode(queueResourcePath string, codeResourcePath string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		queueResource, ok := state.RootModule().Resources[queueResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find queue %s in state", queueResourcePath)
		}
		queueID := queueResource.Primary.ID

		codeResource, ok := state.RootModule().Resources[codeResourcePath]
		if !ok {
			return fmt.Errorf("Failed to find code %s in state", codeResourcePath)
		}
		codeID := codeResource.Primary.ID

		numCodesAttr, ok := queueResource.Primary.Attributes["wrapup_codes.#"]
		if !ok {
			return fmt.Errorf("No wrapup codes found for queue %s in state", queueID)
		}

		numCodes, _ := strconv.Atoi(numCodesAttr)
		for i := 0; i < numCodes; i++ {
			if queueResource.Primary.Attributes["wrapup_codes."+strconv.Itoa(i)] == codeID {
				// Found wrapup code
				return nil
			}
		}
		return fmt.Errorf("Wrapup code %s not found for queue %s in state", codeID, queueID)
	}
}

func validateDirectRouting(resourceLabel string,
	agentWaitSeconds string,
	waitForAgent string,
	callUseAgentAddressOutbound string,
	emailUseAgentAddressOutbound string,
	messageUseAgentAddressOutbound string) resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "direct_routing.0.agent_wait_seconds", agentWaitSeconds),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "direct_routing.0.wait_for_agent", waitForAgent),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "direct_routing.0.call_use_agent_address_outbound", callUseAgentAddressOutbound),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "direct_routing.0.email_use_agent_address_outbound", emailUseAgentAddressOutbound),
		resource.TestCheckResourceAttr("genesyscloud_routing_queue."+resourceLabel, "direct_routing.0.message_use_agent_address_outbound", messageUseAgentAddressOutbound),
	)
}

func TestAccResourceRoutingQueueSkillGroupsAndConditionalGroupActivation(t *testing.T) {
	var (
		queueResourceLabel      = "test-queue-members-seg"
		queueName               = "Terraform-Test-QueueSkillGroup-" + uuid.NewString()
		groupResourceLabel      = "routing-group"
		groupName               = "group" + uuid.NewString()
		skillGroupResourceLabel = "routing-skill-group"
		skillGroupName          = "Skillgroup" + uuid.NewString()
		skillGroupDescription   = "description-" + uuid.NewString()
		testUserResourceLabel   = "user_resource1"
		testUserName            = "nameUser1" + uuid.NewString()
		testUserEmail           = uuid.NewString() + "@example.com"
	)

	resource.Test(t, resource.TestCase{
		PreCheck:          func() { util.TestAccPreCheck(t) },
		ProviderFactories: provider.GetProviderFactories(providerResources, providerDataSources),
		Steps: []resource.TestStep{
			{
				// Create
				Config: generateUserWithCustomAttrs(testUserResourceLabel, testUserEmail, testUserName) + routingSkillGroup.GenerateRoutingSkillGroupResourceBasic(skillGroupResourceLabel, skillGroupName, skillGroupDescription) +
					group.GenerateBasicGroupResource(groupResourceLabel, groupName,
						group.GenerateGroupOwners("genesyscloud_user."+testUserResourceLabel+".id"),
					) +
					GenerateRoutingQueueResourceBasicWithDepends(
						queueResourceLabel,
						"genesyscloud_routing_skill_group."+skillGroupResourceLabel,
						queueName,
						"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
						"groups = [genesyscloud_group."+groupResourceLabel+".id]",
						GenerateConditionalGroupActivation("genesyscloud_group."+groupResourceLabel+".id"),
					),
				Check: resource.ComposeTestCheckFunc(
					validateGroups("genesyscloud_routing_queue."+queueResourceLabel, "genesyscloud_routing_skill_group."+skillGroupResourceLabel, "genesyscloud_group."+groupResourceLabel),
					validateConditionalGroupActivation(queueResourceLabel, groupResourceLabel),
				),
			},
			{
				// Import/Read
				ResourceName:      "genesyscloud_routing_queue." + queueResourceLabel,
				ImportState:       true,
				ImportStateVerify: true,
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						time.Sleep(30 * time.Second) // Wait for 30 seconds for proper updating
						return nil
					},
				),
			},
			{
				// DEVTOOLING-1658: Remove conditional_group_activation block and verify it is
				// detected as a change and actually removed from state after apply.
				Config: generateUserWithCustomAttrs(testUserResourceLabel, testUserEmail, testUserName) +
					routingSkillGroup.GenerateRoutingSkillGroupResourceBasic(skillGroupResourceLabel, skillGroupName, skillGroupDescription) +
					group.GenerateBasicGroupResource(groupResourceLabel, groupName,
						group.GenerateGroupOwners("genesyscloud_user."+testUserResourceLabel+".id"),
					) +
					GenerateRoutingQueueResourceBasicWithDepends(
						queueResourceLabel,
						"genesyscloud_routing_skill_group."+skillGroupResourceLabel,
						queueName,
						"skill_groups = [genesyscloud_routing_skill_group."+skillGroupResourceLabel+".id]",
						"groups = [genesyscloud_group."+groupResourceLabel+".id]",
						// No GenerateConditionalGroupActivation — block is removed
					),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("genesyscloud_routing_queue."+queueResourceLabel, "conditional_group_activation.#", "0"),
				),
			},
		},
		CheckDestroy: testVerifyQueuesAndUsersDestroyed,
	})
}

func generateUserWithCustomAttrs(resourceLabel string, email string, name string, attrs ...string) string {
	return fmt.Sprintf(`resource "genesyscloud_user" "%s" {
		email = "%s"
		name = "%s"
		%s
	}
	`, resourceLabel, email, name, strings.Join(attrs, "\n"))
}

func checkUserDeleted(id string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		maxAttempts := 30
		for i := 0; i < maxAttempts; i++ {
			log.Printf("Attempt %d of %d: Fetching user with ID: %s\n", i+1, maxAttempts, id)
			deleted, err := isUserDeleted(id)
			if err != nil {
				return err
			}
			if deleted {
				log.Printf("User %s no longer exists", id)
				return nil
			}

			log.Printf("User %s still exists.", id)
			log.Println("Sleeping for 10 seconds")
			time.Sleep(10 * time.Second)
		}
		return fmt.Errorf("user %s was not deleted properly", id)
	}
}

func isUserDeleted(id string) (bool, error) {
	mu.Lock()
	defer mu.Unlock()

	usersAPI := platformclientv2.NewUsersApi()
	// Attempt to get the user
	_, response, err := usersAPI.GetUser(id, nil, "", nil, "")

	// Check if the user is not found (deleted)
	if response != nil && response.StatusCode == 404 {
		return true, nil // User is deleted
	}

	// Handle other errors
	if err != nil {
		log.Printf("Error fetching user: %v", err)
		return false, err
	}

	// If user is found, it means the user is not deleted
	return false, nil
}

func getBasicInQueueCallFlow(name string) string {
	voiceEngineConfig := `textToSpeech:
        defaultEngine:
          voice: Jill`
	// In usw2, validation fails if we reference "Jill" (even though it is there by default in that region when creating a flow via Architect UI)
	// In use1, validation fails if it is not there.
	// To address this, we're adding it conditionally
	if os.Getenv("GENESYSCLOUD_REGION") == "us-west-2" {
		voiceEngineConfig = ""
	}
	return fmt.Sprintf(`
inqueueCall:
  name: %s
  defaultLanguage: en-us
  supportedLanguages:
    en-us:
      defaultLanguageSkill:
        noValue: true
      %s
  settingsInQueueCall:
    holdMusic:
      lit:
        name: PromptSystem.on_hold_music
  settingsActionDefaults:
    playAudioOnSilence:
      timeout:
        lit:
          seconds: 40
    detectSilence:
      timeout:
        lit:
          seconds: 40
    callData:
      processingPrompt:
        noValue: true
    collectInput:
      noEntryTimeout:
        lit:
          seconds: 5
    dialByExtension:
      interDigitTimeout:
        lit:
          seconds: 6
    transferToUser:
      connectTimeout:
        noValue: true
    transferToNumber:
      connectTimeout:
        noValue: true
    transferToGroup:
      connectTimeout:
        noValue: true
    transferToFlowSecure:
      connectTimeout:
        lit:
          seconds: 15
  settingsErrorHandling:
    errorHandling:
      disconnect:
        none: true
    preHandlingAudio:
      tts: Sorry, an error occurred. Please try your call again.
  settingsPrompts:
    ensureAudioInPrompts: false
    promptMediaToValidate:
      - mediaType: audio
      - mediaType: tts
  startUpTaskActions:
    - holdMusic:
        name: Hold Music
        prompt:
          exp: Flow.HoldPrompt
        bargeInEnabled:
          lit: false
        playStyle:
          entirePrompt: true

`, name, voiceEngineConfig)
}

func getBasicInQueueShortMessageFlow(name string) string {
	return fmt.Sprintf(`
inqueueShortMessage:
  name: %s
  defaultLanguage: en-us
  supportedLanguages:
    en-us:
      defaultLanguageSkill:
        noValue: true
  settingsErrorHandling:
    errorHandling:
      endInQueueState:
        none: true
  startUpState:
    name: Initial State
    refId: Initial State_10
    actions:
      - endState:
          name: End State
  periodicState:
    name: Recurring State
    refId: Recurring State_12
    actions:
      - endState:
          name: End State
`, name)
}

func getBasicInQueueEmailFlow(name, divisionName string) string {
	return fmt.Sprintf(`
inqueueEmail:
  name: %s
  division: %s
  defaultLanguage: en-us
  supportedLanguages:
    en-us:
      defaultLanguageSkill:
        noValue: true
  settingsErrorHandling:
    errorHandling:
      endInQueueState:
        none: true
  startUpState:
    name: Initial State
    refId: Initial State_10
    actions:
      - endState:
          name: End State
  periodicState:
    name: Recurring State
    refId: Recurring State_12
    actions:
      - endState:
          name: End State

`, name, divisionName)
}
