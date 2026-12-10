package routing_queue

// @team: Assignment
// @chat: #genesys-cloud-acd-routing
// @pm: Rob Blane
// @jira: AS
// @description: Routing configuration service for queues, skills, wrapup codes, and utilization settings. Manages how contacts are distributed to agents based on skills, capacity, and routing rules across all interaction channels.

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/mypurecloud/platform-client-sdk-go/v204/platformclientv2"
	architectFlow "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_flow"
	architectUserPrompt "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/architect_user_prompt"
	authDivision "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/auth_division"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/group"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
	responseManagementLibrary "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/responsemanagement_library"
	routingSkill "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill"
	routingSkillGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_skill_group"
	routingWrapupcode "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/routing_wrapupcode"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/scripts"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/team"
	edgeGroup "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_edge_group"
	telephonyProvidersEdgesSite "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/telephony_providers_edges_site"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/user"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util"
	featureToggles "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/util/feature_toggles"
)

const ResourceType = "genesyscloud_routing_queue"

func SetRegistrar(regInstance registrar.Registrar) {
	regInstance.RegisterResource(ResourceType, ResourceRoutingQueue())
	regInstance.RegisterDataSource(ResourceType, DataSourceRoutingQueue())
	regInstance.RegisterExporter(ResourceType, RoutingQueueExporter())
}

var (
	memberGroupResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"member_group_id": {
				Description: "ID (GUID) for Group, SkillGroup, Team",
				Type:        schema.TypeString,
				Required:    true,
			},
			"member_group_type": {
				Description:  "The type of the member group. Accepted values: TEAM, GROUP, SKILLGROUP",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"TEAM", "GROUP", "SKILLGROUP"}, false),
			},
		},
	}
	cannedResponseLibrariesResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"mode": {
				Description:  "The association mode of canned response libraries to queue.Valid values: All, SelectedOnly, None.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"All", "SelectedOnly", "None"}, false),
			},
			"library_ids": {
				Description: "Set of canned response library IDs associated with the queue. Populate this field only when the mode is set to SelectedOnly.",
				Optional:    true,
				Type:        schema.TypeSet,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}

	agentOwnedRoutingResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"enable_agent_owned_callbacks": {
				Description: "Indicates if Agent Owned Callbacks are enabled for the queue.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"max_owned_callback_hours": {
				Description: "The max amount of time a callback can be owned (in hours). Allowable range 1 - 168 hour(s) (inclusive).",
				Type:        schema.TypeInt,
				Optional:    true,
			},
			"max_owned_callback_delay_hours": {
				Description: "The max amount of time a callback can be scheduled out into the future (in hours). Allowable range 1 - 720 hour(s) (inclusive).",
				Type:        schema.TypeInt,
				Optional:    true,
			},
		},
	}
	subTypeSettingsResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"media_type": {
				Description: "The media subtype key (e.g. webmessaging, instagram, whatsapp).",
				Type:        schema.TypeString,
				Required:    true,
			},
			"enable_auto_answer": {
				Description: "Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.",
				Required:    true,
				Type:        schema.TypeBool,
			},
			"enable_inactivity_timeout": {
				Description: "Indicates if inactivity timeout is enabled for the given subtype.",
				Optional:    true,
				Type:        schema.TypeBool,
			},
		},
	}
	queueMediaSettingsResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alerting_timeout_sec": {
				Description:  "Alerting timeout in seconds. Must be >= 7. Defaults to 8 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      8,
				ValidateFunc: validation.IntAtLeast(7),
			},
			"enable_auto_answer": {
				Description: "Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"service_level_percentage": {
				Description:  "The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeFloat,
				Optional:     true,
				Default:      0.8,
				ValidateFunc: validation.FloatBetween(0, 1),
			},
			"service_level_duration_ms": {
				Description:  "Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      20000,
				ValidateFunc: validation.IntAtLeast(1000),
			},
			"auto_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for an auto-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
			"manual_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for a manual-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
		},
	}

	// Chat media settings (defaults: alertingTimeout 30, serviceLevel 0.8 / 20000)
	queueMediaSettingsChatResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alerting_timeout_sec": {
				Description:  "Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      30,
				ValidateFunc: validation.IntAtLeast(7),
			},
			"enable_auto_answer": {
				Description: "Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"service_level_percentage": {
				Description:  "The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeFloat,
				Optional:     true,
				Default:      0.8,
				ValidateFunc: validation.FloatBetween(0, 1),
			},
			"service_level_duration_ms": {
				Description:  "Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      20000,
				ValidateFunc: validation.IntAtLeast(1000),
			},
			"auto_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for an auto-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
			"manual_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for a manual-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
		},
	}

	// Email media settings (defaults: alertingTimeout 300, serviceLevel 0.8 / 86400000)
	queueMediaSettingsEmailResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alerting_timeout_sec": {
				Description:  "Alerting timeout in seconds. Must be >= 7. Defaults to 300 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      300,
				ValidateFunc: validation.IntAtLeast(7),
			},
			"enable_auto_answer": {
				Description: "Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"service_level_percentage": {
				Description:  "The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeFloat,
				Optional:     true,
				Default:      0.8,
				ValidateFunc: validation.FloatBetween(0, 1),
			},
			"service_level_duration_ms": {
				Description:  "Service Level target in milliseconds. Must be >= 1000. Defaults to 86400000 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      86400000,
				ValidateFunc: validation.IntAtLeast(1000),
			},
			"auto_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for an auto-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
			"manual_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for a manual-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
		},
	}
	queueMediaSettingsMessageResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alerting_timeout_sec": {
				Description:  "Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      30,
				ValidateFunc: validation.IntAtLeast(7),
			},
			"sub_type_settings": {
				Description: "Map of media subtype to media subtype specific settings.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        subTypeSettingsResource,
			},
			"enable_auto_answer": {
				Description: "Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"service_level_percentage": {
				Description:  "The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeFloat,
				Optional:     true,
				Default:      0.8,
				ValidateFunc: validation.FloatBetween(0, 1),
			},
			"service_level_duration_ms": {
				Description:  "Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      20000,
				ValidateFunc: validation.IntAtLeast(1000),
			},
			"enable_inactivity_timeout": {
				Description: "Indicates if inactivity timeout is enabled for all subtypes. The API does not enforce this, so its essentially a no-op. You should drive this configuration via the \"sub_type_settings\" configuration for each media type",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"inactivity_timeout_settings": {
				Description: "Inactivity timeout settings for messages.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Elem:        inactivityTimeoutSettingsResource,
			},
		},
	}

	queueCallbackMediaSettingsResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"alerting_timeout_sec": {
				Description:  "Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      30,
				ValidateFunc: validation.IntAtLeast(7),
			},
			"enable_auto_answer":        queueMediaSettingsResource.Schema["enable_auto_answer"],
			"service_level_percentage":  queueMediaSettingsResource.Schema["service_level_percentage"],
			"service_level_duration_ms": queueMediaSettingsResource.Schema["service_level_duration_ms"],
			"mode": {
				Description:  "The mode callbacks will use on this queue.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"AgentFirst", "CustomerFirst"}, false),
			},
			"enable_auto_dial_and_end": {
				Description: "Flag to enable Auto-Dial and Auto-End automation for callbacks on this queue.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"auto_dial_delay_seconds": {
				Description: "Time in seconds after agent connects to callback before outgoing call is auto-dialed. Allowable values in range 0 - 1200 seconds. Defaults to 300 seconds.",
				Type:        schema.TypeInt,
				Optional:    true,
			},
			"auto_end_delay_seconds": {
				Description: "Time in seconds after agent disconnects from the outgoing call before the encasing callback is auto-ended. Allowable values in range 0 - 1200 seconds. Defaults to 300 seconds.",
				Type:        schema.TypeInt,
				Optional:    true,
			},
			"auto_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for an auto-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
			"manual_answer_alert_tone_seconds": {
				Description: "How long to play the alerting tone for a manual-answer interaction.",
				Type:        schema.TypeFloat,
				Optional:    true,
			},
			"pacing_modifier": {
				Description:  "Controls the maximum number of outbound calls at one time when mode is CustomerFirst.",
				Type:         schema.TypeFloat,
				Optional:     true,
				ValidateFunc: validation.FloatAtLeast(1),
			},
			"live_voice_reaction_type": {
				Description: "The action to take if a live voice is detected during the outbound call of a customer first callback. Valid values include: HangUp, TransferToQueue, TransferToFlow",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"live_voice_flow_id": {
				Description: "The inbound flow to transfer to if a live voice is detected during the outbound call of a customer first callback.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"answering_machine_reaction_type": {
				Description: "The action to take if an answering machine is detected during the outbound call of a customer first callback. Valid values include: HangUp, TransferToQueue, TransferToFlow",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"answering_machine_flow_id": {
				Description: "The inbound flow to transfer to if an answering machine is detected during the outbound call of a customer first callback when answeringMachineReactionType is set to TransferToFlow.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"max_retry_count": {
				Description:  "Maximum number of retries that should be attempted to try and connect a customer first callback to a customer when the initial callback attempt did not connect.",
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(0, 20),
			},
			"retry_delay_seconds": {
				Description:  "Delay in seconds between each retry of a customer first callback.",
				Type:         schema.TypeInt,
				Optional:     true,
				ValidateFunc: validation.IntBetween(60, 86400),
			},
			"edge_group_id": {
				Description: "The identifier of the edge group that will place the calls. Can be set to specify a custom edge group instead of the default one.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"site_id": {
				Description: "The identifier of the site to be used for dialing. If omitted, the default telephony site for the organization is used.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}

	queueMemberResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"user_id": {
				Description: "User ID",
				Type:        schema.TypeString,
				Required:    true,
			},
			"ring_num": {
				Description:  "Ring number between 1 and 6 for this user in the queue.",
				Type:         schema.TypeInt,
				Optional:     true,
				Default:      1,
				ValidateFunc: validation.IntBetween(1, 6),
			},
		},
	}

	directRoutingResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"backup_queue_id": {
				Description: "ID of another queue to be used as the default backup if an agent does not have their Backup Settings configured. If not set, the current queue will be used as backup, but with Direct Routing criteria removed from the conversation.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"agent_wait_seconds": {
				Description: "Time (in seconds) that a Direct Routing interaction will wait for Direct Routing agent before going to selected backup. Valid range [60, 864000].",
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     60,
			},
			"wait_for_agent": {
				Description: "Flag indicating if Direct Routing interactions should wait for Direct Routing agent or go immediately to selected backup.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"call_use_agent_address_outbound": {
				Description: "Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for calls.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"email_use_agent_address_outbound": {
				Description: "Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for emails.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"message_use_agent_address_outbound": {
				Description: "Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for messages.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
		},
	}

	cgaSimpleMetric = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"metric": {
				Description:  "The queue metric being evaluated.  Valid values: EstimatedWaitTime, ServiceLevel, IdleAgentCount.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"EstimatedWaitTime", "ServiceLevel", "IdleAgentCount"}, false),
			},
			"queue_id": {
				Description: "The queue being evaluated for this rule.  If null, the current queue will be used.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
		},
	}

	cgaCondition = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"simple_metric": {
				Description: "Instructs this condition to evaluate a simple queue-level metric.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Required:    true,
				Elem:        cgaSimpleMetric,
			},
			"operator": {
				Description:  "The operator used to compare the actual value against the threshold value. Valid values: GreaterThan, GreaterThanOrEqualTo, LessThan, LessThanOrEqualTo, EqualTo, NotEqualTo.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"GreaterThan", "LessThan", "GreaterThanOrEqualTo", "LessThanOrEqualTo", "EqualTo", "NotEqualTo"}, false),
			},
			"value": {
				Description: "The threshold value, beyond which a rule evaluates as true.",
				Type:        schema.TypeFloat,
				Required:    true,
			},
		},
	}

	conditionalGroupActivationResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"pilot_rule": {
				Description: "The pilot rule for this queue, which executes periodically to determine queue health.",
				Type:        schema.TypeList,
				Optional:    true,
				MinItems:    1,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"condition_expression": {
							Description: "A string expression that defines the relationships of conditions in this rule.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"conditions": {
							Description: "The list of conditions used in this rule.",
							Type:        schema.TypeList,
							Required:    true,
							MinItems:    1,
							MaxItems:    10,
							Elem:        cgaCondition,
						},
					},
				},
			},
			"rules": {
				Description: "The set of rules to be periodically executed on the queue (if the pilot rule evaluates as true or there is no pilot rule).",
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				MaxItems:    5,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"condition_expression": {
							Description: "A string expression that defines the relationships of conditions in this rule.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"conditions": {
							Description: "The list of conditions used in this rule.",
							Type:        schema.TypeList,
							Required:    true,
							MinItems:    1,
							MaxItems:    10,
							Elem:        cgaCondition,
						},
						"groups": {
							Description: "The group(s) to activate if the rule evaluates as true.",
							Type:        schema.TypeSet,
							Required:    true,
							MinItems:    1,
							MaxItems:    5,
							Elem:        memberGroupResource,
						},
					},
				},
			},
		},
	}

	inactivityTimeoutSettingsResource = &schema.Resource{
		Schema: map[string]*schema.Schema{
			"timeout_seconds": {
				Description: "Timeout in seconds for inactivity on the interaction.",
				Type:        schema.TypeInt,
				Required:    true,
			},
			"action_type": {
				Description:  "Action to take when timeout occurs. Valid values: DISCONNECT, SEND_TO_ARCHITECT_FLOW.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"DISCONNECT", "SEND_TO_ARCHITECT_FLOW"}, false),
			},
			"flow_id": {
				Description: "Flow ID for architect flow action.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}
)

// validateAllOutboundEmailAddresses enforces the API contract that, when all_outbound_email_addresses
// is set, the default outbound_email_address must also be set and must be one of the entries in the
// list. Catching this at plan time gives a clear error instead of the opaque API 400
// "Default outbound email address missing from outbound email address list".
//
// This only applies when the OEA feature toggle (ENABLE_STANDALONE_EMAIL_ADDRESS) is off, i.e. when
// outbound_email_address is managed on the queue itself.
func validateAllOutboundEmailAddresses(_ context.Context, d *schema.ResourceDiff, _ interface{}) error {
	if featureToggles.OEAToggleExists() {
		return nil
	}

	allAddresses := d.Get("all_outbound_email_addresses").([]interface{})
	if len(allAddresses) == 0 {
		return nil
	}

	outboundEmailAddress := d.Get("outbound_email_address").([]interface{})
	if len(outboundEmailAddress) == 0 {
		return fmt.Errorf("outbound_email_address (the default outbound email address) must be set when all_outbound_email_addresses is used, and must match one of its entries")
	}

	defaultAddr, ok := outboundEmailAddress[0].(map[string]interface{})
	if !ok {
		return nil
	}
	defaultDomain, _ := defaultAddr["domain_id"].(string)
	defaultRoute, _ := defaultAddr["route_id"].(string)

	for _, addr := range allAddresses {
		addrMap, ok := addr.(map[string]interface{})
		if !ok {
			continue
		}
		if addrMap["domain_id"] == defaultDomain && addrMap["route_id"] == defaultRoute {
			return nil // default is present in the list
		}
	}

	return fmt.Errorf("outbound_email_address (domain_id %q, route_id %q) must be one of the entries in all_outbound_email_addresses", defaultDomain, defaultRoute)
}

func ResourceRoutingQueue() *schema.Resource {
	return &schema.Resource{
		Description: "Genesys Cloud Routing Queue",

		CreateContext: provider.CreateWithPooledClient(createRoutingQueue),
		ReadContext:   provider.ReadWithPooledClient(readRoutingQueue),
		UpdateContext: provider.UpdateWithPooledClient(updateRoutingQueue),
		DeleteContext: provider.DeleteWithPooledClient(deleteRoutingQueue),
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		CustomizeDiff: validateAllOutboundEmailAddresses,
		SchemaVersion: 3,
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 1,
				Type:    resourceRoutingQueueV1().CoreConfigSchema().ImpliedType(),
				Upgrade: stateUpgraderRoutingQueueV1ToV2,
			},
			{
				Version: 2,
				Type:    resourceRoutingQueueV2().CoreConfigSchema().ImpliedType(),
				Upgrade: stateUpgraderRoutingQueueV2ToV3,
			},
		},
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Queue name.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"division_id": {
				Description: "The division to which this queue will belong. If not set, the home division will be used.",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"description": {
				Description: "Queue description.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"media_settings_call": {
				Description: "Call media settings.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        queueMediaSettingsResource,
			},
			"agent_owned_routing": {
				Description: "The Agent Owned Routing settings for the queue.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        agentOwnedRoutingResource,
			},
			"canned_response_libraries": {
				Description: "Canned response library IDs and mode with which they are associated with the queue.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Elem:        cannedResponseLibrariesResource,
			},
			"media_settings_callback": {
				Description: "Callback media settings.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        queueCallbackMediaSettingsResource,
			},
			"media_settings_chat": {
				Description: "Chat media settings.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        queueMediaSettingsChatResource,
			},
			"media_settings_email": {
				Description: "Email media settings.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        queueMediaSettingsEmailResource,
			},
			"media_settings_message": {
				Description: "Message media settings.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Computed:    true,
				Elem:        queueMediaSettingsMessageResource,
			},
			"routing_rules": {
				Description: "The routing rules for the queue, used for routing to known or preferred agents.",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    6,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"operator": {
							Description:  "Matching operator (MEETS_THRESHOLD | ANY). MEETS_THRESHOLD matches any agent with a score at or above the rule's threshold. ANY matches all specified agents, regardless of score.",
							Type:         schema.TypeString,
							Optional:     true,
							Default:      "MEETS_THRESHOLD",
							ValidateFunc: validation.StringInSlice([]string{"MEETS_THRESHOLD", "ANY"}, false),
						},
						"threshold": {
							Description: "Threshold required for routing attempt (generally an agent score). Ignored for operator ANY.",
							Type:        schema.TypeInt,
							Optional:    true,
						},
						"wait_seconds": {
							Description:  "Seconds to wait in this rule before moving to the next.",
							Type:         schema.TypeFloat,
							Optional:     true,
							Default:      5,
							ValidateFunc: validation.FloatBetween(2, 259200),
						},
					},
				},
			},
			"bullseye_rings": {
				Description: "The bullseye ring settings for the queue.",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    6,
				MinItems:    2,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"expansion_timeout_seconds": {
							Description:  "Seconds to wait in this ring before moving to the next.",
							Type:         schema.TypeFloat,
							Required:     true,
							ValidateFunc: validation.FloatBetween(0, 259200),
						},
						"skills_to_remove": {
							Description: "Skill IDs to remove on ring exit.",
							Type:        schema.TypeSet,
							Optional:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
						"member_groups": {
							Type:     schema.TypeSet,
							Optional: true,
							Elem:     memberGroupResource,
						},
					},
				},
			},
			"conditional_group_activation": {
				Description: "The Conditional Group Activation settings for the queue.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Elem:        conditionalGroupActivationResource,
			},
			"conditional_group_routing_rules": {
				Description: "The Conditional Group Routing settings for the queue. **Important:** conditional_group_routing_rules is deprecated in genesyscloud_routing_queue. CGR is now a standalone resource, please set ENABLE_STANDALONE_CGR in your environment variables to enable and use genesyscloud_routing_queue_conditional_group_routing. When ENABLE_STANDALONE_CGR is set, this attribute will not be read or exported. The two approaches are mutually exclusive to prevent duplicate data during org exports.",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    5,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"queue_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: `The ID of the queue being evaluated for this rule. For rule 1, this is always the current queue, so no queue id should be specified for the first rule. If the queue references itself, it will be automatically removed during export (the API interprets null as "use the current queue").`,
						},
						"operator": {
							Description:  "The operator that compares the actual value against the condition value. Valid values: GreaterThan, GreaterThanOrEqualTo, LessThan, LessThanOrEqualTo.",
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.StringInSlice([]string{"GreaterThan", "LessThan", "GreaterThanOrEqualTo", "LessThanOrEqualTo"}, false),
						},
						"metric": {
							Description: "The queue metric being evaluated. Valid values: EstimatedWaitTime, ServiceLevel",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "EstimatedWaitTime",
						},
						"condition_value": {
							Description:  "The limit value, beyond which a rule evaluates as true.",
							Type:         schema.TypeFloat,
							Optional:     true,
							ValidateFunc: validation.FloatBetween(0, 259200),
						},
						"wait_seconds": {
							Description:  "The number of seconds to wait in this rule, if it evaluates as true, before evaluating the next rule. For the final rule, this is ignored, so need not be specified.",
							Type:         schema.TypeInt,
							Optional:     true,
							Default:      2,
							ValidateFunc: validation.IntBetween(0, 259200),
						},
						"groups": {
							Type:        schema.TypeSet,
							Required:    true,
							MinItems:    1,
							Description: "The group(s) to activate if the rule evaluates as true.",
							Elem:        memberGroupResource,
						},
					},
				},
			},
			"acw_wrapup_prompt": {
				Description:  "This field controls how the UI prompts the agent for a wrapup (MANDATORY | OPTIONAL | MANDATORY_TIMEOUT | MANDATORY_FORCED_TIMEOUT | AGENT_REQUESTED).",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "MANDATORY_TIMEOUT",
				ValidateFunc: validation.StringInSlice([]string{"MANDATORY", "OPTIONAL", "MANDATORY_TIMEOUT", "MANDATORY_FORCED_TIMEOUT", "AGENT_REQUESTED"}, false),
			},
			"acw_timeout_ms": {
				Description:  "The amount of time the agent can stay in ACW (Min: 1 sec, Max: 60 min). Can only be used when ACW is AGENT_REQUESTED, MANDATORY_TIMEOUT or MANDATORY_FORCED_TIMEOUT.",
				Type:         schema.TypeInt,
				Optional:     true,
				Computed:     true, // Default may be set by server
				ValidateFunc: validation.IntBetween(0, 86400000),
			},
			"skill_evaluation_method": {
				Description:  "The skill evaluation method to use when routing conversations (NONE | BEST | ALL).",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "ALL",
				ValidateFunc: validation.StringInSlice([]string{"NONE", "BEST", "ALL"}, false),
			},
			"queue_flow_id": {
				Description: "The in-queue flow ID to use for call conversations waiting in queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"email_in_queue_flow_id": {
				Description: "The in-queue flow ID to use for email conversations waiting in queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"message_in_queue_flow_id": {
				Description: "The in-queue flow ID to use for message conversations waiting in queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"whisper_prompt_id": {
				Description: "The prompt ID used for whisper on the queue, if configured.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"on_hold_prompt_id": {
				Description: "The audio to be played when calls on this queue are on hold. If not configured, the default on-hold music will play.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"auto_answer_only": {
				Description: "Specifies whether the configured whisper should play for all ACD calls, or only for those which are auto-answered.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"enable_transcription": {
				Description: "Indicates whether voice transcription is enabled for this queue.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"suppress_in_queue_call_recording": {
				Description: "Indicates whether recording in-queue calls is suppressed for this queue.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"enable_audio_monitoring": {
				Description: "Indicates whether audio monitoring is enabled for this queue.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"peer_id": {
				Description: "The ID of an associated external queue",
				Optional:    true,
				Type:        schema.TypeString,
			},
			"default_media_language": {
				Description: "The canonical language code (e.g. en-US) used for the default media language on the queue.",
				Optional:    true,
				Type:        schema.TypeString,
			},
			"source_queue_id": {
				Description: "The id of an existing queue to copy the settings (does not include GPR settings) from when creating a new queue.",
				Optional:    true,
				Type:        schema.TypeString,
			},
			"enable_manual_assignment": {
				Description: "Indicates whether manual assignment is enabled for this queue.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"calling_party_name": {
				Description: "The name to use for caller identification for outbound calls from this queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"calling_party_number": {
				Description: "The phone number to use for caller identification for outbound calls from this queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"scoring_method": {
				Description:  "The Scoring Method for the queue. Defaults to TimestampAndPriority.",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "TimestampAndPriority",
				ValidateFunc: validation.StringInSlice([]string{"TimestampAndPriority", "PriorityOnly"}, false),
			},
			"default_script_ids": {
				Description:      "The default script IDs for each communication type. Communication types: (CALL | CALLBACK | CHAT | COBROWSE | EMAIL | MESSAGE | SOCIAL_EXPRESSION | VIDEO | SCREENSHARE)",
				Type:             schema.TypeMap,
				ValidateDiagFunc: validateMapCommTypes,
				Optional:         true,
				Elem:             &schema.Schema{Type: schema.TypeString},
			},
			"outbound_messaging_sms_address_id": {
				Description: "The unique ID of the outbound messaging SMS address for the queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"outbound_messaging_open_messaging_recipient_id": {
				Description: "The unique ID of the outbound messaging open messaging recipient for the queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"outbound_messaging_whatsapp_recipient_id": {
				Description: "The unique ID of the outbound messaging whatsapp recipient for the queue.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"outbound_email_address": {
				Description: "The outbound email address settings for this queue. **Note**: outbound_email_address is deprecated in genesyscloud_routing_queue. OEA is now a standalone resource, please set ENABLE_STANDALONE_EMAIL_ADDRESS in your environment variables to enable and use genesyscloud_routing_queue_outbound_email_address",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"domain_id": {
							Description: "Unique ID of the email domain. e.g. \"test.example.com\"",
							Type:        schema.TypeString,
							Required:    true,
						},
						"route_id": {
							Description: "Unique ID of the email route.",
							Type:        schema.TypeString,
							Required:    true,
						},
					},
				},
			},
			"all_outbound_email_addresses": {
				Description: "The list of all outbound email addresses (domain + route) assigned to the queue. Supports multiple email domains/routes, unlike the deprecated single outbound_email_address block. Requires the multiple outbound email addresses feature to be enabled on the org. When set, outbound_email_address (the default outbound email address) must also be set and must be one of the entries in this list.",
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"domain_id": {
							Description: "Unique ID of the email domain. e.g. \"test.example.com\"",
							Type:        schema.TypeString,
							Required:    true,
						},
						"route_id": {
							Description: "Unique ID of the email route.",
							Type:        schema.TypeString,
							Required:    true,
						},
					},
				},
			},
			"ignore_members": {
				Description:   "If true, queue members will not be managed through Terraform state or API updates. This provides backwards compatibility for configurations where queue members are managed outside of Terraform.",
				Type:          schema.TypeBool,
				Optional:      true,
				ConflictsWith: []string{"members"},
			},
			"members": {
				Description: "Users in the queue. If not set, this resource will not manage members. If a user is already assigned to this queue via a group, attempting to assign them using this field will cause an error to be thrown.",
				// TypeList instead of TypeSet: SDK gRPC forces planned TypeSet into state on apply
				// errors even when d.Partial(true) is set (DEVTOOLING-1533).
				Type:     schema.TypeList,
				Optional: true,
				Elem:     queueMemberResource,
				DiffSuppressFunc: func(_, _, _ string, d *schema.ResourceData) bool {
					return d.Get("ignore_members").(bool)
				},
			},
			"wrapup_codes": {
				Description: "IDs of wrapup codes assigned to this queue. If not set, this resource will not manage wrapup codes.",
				// TypeList instead of TypeSet: same SDK TypeSet-on-error state corruption (DEVTOOLING-1533).
				Type:     schema.TypeList,
				Optional: true,
				Computed: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"direct_routing": {
				Description: "The Direct Routing settings for the queue.",
				Type:        schema.TypeList,
				MaxItems:    1,
				Optional:    true,
				Elem:        directRoutingResource,
			},
			"skill_groups": {
				Description: "List of skill group ids assigned to the queue.",
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"groups": {
				Description: "List of group ids assigned to the queue",
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"teams": {
				Description: "List of ids assigned to the queue",
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"last_agent_routing_mode": {
				Description:  "The Last Agent Routing Mode for the queue.",
				Type:         schema.TypeString,
				Computed:     true,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Disabled", "QueueMembersOnly", "AnyAgent"}, false),
			},
		},
	}
}

// resetScriptCacheOnList wraps the queue listing functions so the default_script_ids script cache is
// reset whenever an export run starts listing queues, by either function.
func resetScriptCacheOnList(cache *resourceExporter.ScriptPublishedCache, getAll resourceExporter.GetAllResourcesFunc, getByIds resourceExporter.GetResourcesByIdsFunc) (resourceExporter.GetAllResourcesFunc, resourceExporter.GetResourcesByIdsFunc) {
	wrappedGetAll := func(ctx context.Context) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
		cache.Reset()
		return getAll(ctx)
	}
	wrappedGetByIds := func(ctx context.Context, ids []string) (resourceExporter.ResourceIDMetaMap, diag.Diagnostics) {
		cache.Reset()
		return getByIds(ctx, ids)
	}
	return wrappedGetAll, wrappedGetByIds
}

func RoutingQueueExporter() *resourceExporter.ResourceExporter {
	// RoutingQueueExporter runs once per provider process, so the script cache is reset whenever an
	// export starts listing queues. This scopes the cached script lookups to one export run.
	scriptCache := resourceExporter.NewScriptPublishedCache()
	getAll := provider.GetAllWithPooledClient(getAllRoutingQueues)
	getByIds := util.ExporterByIdsWithName(ResourceType,
		func(c *platformclientv2.Configuration) func(context.Context, string) (*platformclientv2.Queue, *platformclientv2.APIResponse, error) {
			return func(ctx context.Context, id string) (*platformclientv2.Queue, *platformclientv2.APIResponse, error) {
				return GetRoutingQueueProxy(c).getRoutingQueueById(ctx, id, true)
			}
		},
		func(q *platformclientv2.Queue) *string { return q.Name })

	getAll, getByIds = resetScriptCacheOnList(scriptCache, getAll, getByIds)

	return &resourceExporter.ResourceExporter{
		GetResourcesFunc:      getAll,
		GetResourcesByIdsFunc: getByIds,
		RefAttrs: map[string]*resourceExporter.RefAttrSettings{
			"division_id":                                                {RefType: authDivision.ResourceType},
			"queue_flow_id":                                              {RefType: architectFlow.ResourceType},
			"email_in_queue_flow_id":                                     {RefType: architectFlow.ResourceType},
			"message_in_queue_flow_id":                                   {RefType: architectFlow.ResourceType},
			"whisper_prompt_id":                                          {RefType: architectUserPrompt.ResourceType},
			"on_hold_prompt_id":                                          {RefType: architectUserPrompt.ResourceType},
			"default_script_ids.*":                                       {RefType: scripts.ResourceType},
			"outbound_email_address.route_id":                            {RefType: "genesyscloud_routing_email_route"},  // must be hard-coded to avoid import cycle
			"outbound_email_address.domain_id":                           {RefType: "genesyscloud_routing_email_domain"}, // must be hard-coded to avoid import cycle
			"all_outbound_email_addresses.route_id":                      {RefType: "genesyscloud_routing_email_route"},  // must be hard-coded to avoid import cycle
			"all_outbound_email_addresses.domain_id":                     {RefType: "genesyscloud_routing_email_domain"}, // must be hard-coded to avoid import cycle
			"bullseye_rings.skills_to_remove":                            {RefType: routingSkill.ResourceType},
			"members.user_id":                                            {RefType: user.ResourceType},
			"wrapup_codes":                                               {RefType: routingWrapupcode.ResourceType},
			"skill_groups":                                               {RefType: routingSkillGroup.ResourceType},
			"teams":                                                      {RefType: team.ResourceType},
			"groups":                                                     {RefType: group.ResourceType},
			"conditional_group_routing_rules.queue_id":                   {RefType: ResourceType},
			"direct_routing.backup_queue_id":                             {RefType: ResourceType},
			"canned_response_libraries.library_ids":                      {RefType: responseManagementLibrary.ResourceType},
			"media_settings_callback.live_voice_flow_id":                 {RefType: architectFlow.ResourceType},
			"media_settings_callback.answering_machine_flow_id":          {RefType: architectFlow.ResourceType},
			"media_settings_callback.site_id":                            {RefType: telephonyProvidersEdgesSite.ResourceType},
			"media_settings_callback.edge_group_id":                      {RefType: edgeGroup.ResourceType},
			"media_settings_message.inactivity_timeout_settings.flow_id": {RefType: architectFlow.ResourceType},
			"conditional_group_activation.pilot_rule.conditions.simple_metric.queue_id": {RefType: ResourceType},
			"conditional_group_activation.rules.conditions.simple_metric.queue_id":      {RefType: ResourceType},
		},
		RemoveIfMissing: map[string][]string{
			"outbound_email_address":       {"route_id"},
			"all_outbound_email_addresses": {"route_id"},
			"members":                      {"user_id"},
		},
		RemoveIfSelfReferential: []string{"direct_routing.backup_queue_id", "conditional_group_routing_rules.queue_id", "conditional_group_activation.pilot_rule.conditions.simple_metric.queue_id", "conditional_group_activation.rules.conditions.simple_metric.queue_id"},
		AllowZeroValues: []string{
			"bullseye_rings.expansion_timeout_seconds",
			"conditional_group_activation.rules.conditions.value",
			"conditional_group_activation.pilot_rule.conditions.value",
		},
		CustomAttributeResolver: map[string]*resourceExporter.RefAttrCustomResolver{
			"bullseye_rings.member_groups.member_group_id":              {ResolveRefTypeFunc: resourceExporter.MemberGroupsResolver},
			"conditional_group_routing_rules.groups.member_group_id":    {ResolveRefTypeFunc: resourceExporter.MemberGroupsResolver},
			"conditional_group_activation.rules.groups.member_group_id": {ResolveRefTypeFunc: resourceExporter.MemberGroupsResolver},
			"default_script_ids": {ResolverWithClientConfigFunc: resourceExporter.RemoveUnresolvedScriptGuidsResolver(scriptCache)},
		},
	}
}

func DataSourceRoutingQueue() *schema.Resource {
	return &schema.Resource{
		Description:        "Data source for Genesys Cloud Routing Queues. Select a queue by name.",
		ReadWithoutTimeout: provider.ReadWithPooledClient(dataSourceRoutingQueueRead),
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Queue name.",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}
