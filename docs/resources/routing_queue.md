---
page_title: "genesyscloud_routing_queue Resource - terraform-provider-genesyscloud"
subcategory: ""
description: |-
  Genesys Cloud Routing Queue
---
# genesyscloud_routing_queue (Resource)

<!-- This document is automatically generated. Do not edit manually. Make changes to the schema, examples, or apis.md files in examples/resources/ and run 'make docs' to regenerate. -->

Genesys Cloud Routing Queue

## API Usage

The following Genesys Cloud APIs are used by this resource. Ensure your OAuth Client has been granted the necessary scopes and permissions to perform these operations:

* [GET /api/v2/routing/queues](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-routing-queues)
* [POST /api/v2/routing/queues](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-routing-queues)
* [DELETE /api/v2/routing/queues/{queueId}](https://developer.genesys.cloud/devapps/api-explorer#delete-api-v2-routing-queues--queueId-)
* [GET /api/v2/routing/queues/{queueId}](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-routing-queues--queueId-)
* [PUT /api/v2/routing/queues/{queueId}](https://developer.genesys.cloud/devapps/api-explorer#put-api-v2-routing-queues--queueId-)
* [GET /api/v2/routing/queues/{queueId}/members](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-routing-queues--queueId--members)
* [POST /api/v2/routing/queues/{queueId}/members](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-routing-queues--queueId--members)
* [PATCH /api/v2/routing/queues/{queueId}/members/{memberId}](https://developer.genesys.cloud/devapps/api-explorer#patch-api-v2-routing-queues--queueId--members--memberId-)
* [GET /api/v2/routing/queues/{queueId}/wrapupcodes](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-routing-queues--queueId--wrapupcodes)
* [POST /api/v2/routing/queues/{queueId}/wrapupcodes](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-routing-queues--queueId--wrapupcodes)
* [DELETE /api/v2/routing/queues/{queueId}/wrapupcodes/{codeId}](https://developer.genesys.cloud/devapps/api-explorer#delete-api-v2-routing-queues--queueId--wrapupcodes--codeId-)

## Permissions and Scopes

The following permissions are required to use this resource:

* `routing:queue:add`
* `routing:queue:delete`
* `routing:queue:edit`
* `routing:queue:readonly`
* `routing:queue:view`
* `routing:queueMember:manage`

The following OAuth scopes are required to use this resource:

* `routing`
* `routing:readonly`

## Schema Migration: Routing Queue V1 to V2

### Migration Details

As of v1.61.0 of the provider, the Genesys Cloud Routing Queue resource type includes a schema migration that removes several vestigial attributes from the media settings blocks.

#### Removed Attributes

The following attributes have been removed from the following media settings blocks: `media_settings_call`, `media_settings_email`, `media_settings_chat`, and `media_settings_message`:

- `mode`
- `enable_auto_dial_and_end`
- `auto_dial_delay_seconds`
- `auto_end_delay_seconds`

#### Migration Process

The migration of the state will automatically occur when running terraform init with version 1.61.0 or later of the provider. The migration process:

- Preserves all other existing attributes and their values
- Removes the deprecated attributes listed above from the state
- Maintains the functionality of the queue resource
-

#### Example State Changes

Before migration:

```hcl
resource "genesyscloud_routing_queue" "example" {
  name = "Example Queue"
  media_settings_callback {
    enable_auto_answer        = false
    mode                      = "AgentFirst"
    alerting_timeout_sec      = 30
    auto_end_delay_seconds    = 300
    enable_auto_dial_and_end  = false
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    auto_dial_delay_seconds   = 300
  }
  media_settings_chat {
    enable_auto_answer        = false
    enable_auto_dial_and_end  = false
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 30
  }
  media_settings_message {
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 30
    enable_auto_answer        = false
    enable_auto_dial_and_end  = false
  }
  media_settings_call {
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 8
    enable_auto_answer        = false
    enable_auto_dial_and_end  = false
    service_level_duration_ms = 20000
  }
  media_settings_email {
    enable_auto_dial_and_end  = false
    service_level_duration_ms = 86400000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 300
    enable_auto_answer        = false
  }
  ...
}
```

After migration:

```hcl
resource "genesyscloud_routing_queue" "example" {
  name = "Example Queue"
  media_settings_callback {
    enable_auto_answer        = false
    mode                      = "AgentFirst"
    alerting_timeout_sec      = 30
    auto_end_delay_seconds    = 300
    enable_auto_dial_and_end  = false
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    auto_dial_delay_seconds   = 300
  }
  media_settings_chat {
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 30
  }
  media_settings_message {
    service_level_duration_ms = 20000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 30
  }
  media_settings_call {
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 8
    service_level_duration_ms = 20000
  }
  media_settings_email {
    service_level_duration_ms = 86400000
    service_level_percentage  = 0.8
    alerting_timeout_sec      = 300
  }
}
```

#### Action Required

The state will be automatically upgraded when you run terraform init with version 1.60.0 or later of the provider. After this, you will have to update your config to remove these attributes from the `media_settings_call`, `media_settings_email`, `media_settings_chat`, and `media_settings_message` config blocks as they are no longer supported.

## Example Usage

```terraform
resource "genesyscloud_routing_queue" "example_queue" {
  name                     = "Example Queue"
  division_id              = data.genesyscloud_auth_division_home.home.id
  description              = "This is an example description"
  acw_wrapup_prompt        = "MANDATORY_TIMEOUT"
  acw_timeout_ms           = 300000
  skill_evaluation_method  = "BEST"
  queue_flow_id            = genesyscloud_flow.inqueue_flow.id
  whisper_prompt_id        = genesyscloud_architect_user_prompt.welcome_greeting.id
  auto_answer_only         = true
  enable_transcription     = true
  enable_audio_monitoring  = true
  enable_manual_assignment = true
  calling_party_name       = "Example Inc."
  default_media_language   = "en-US"            # Canonical language code used as the queue's default media language
  last_agent_routing_mode  = "QueueMembersOnly" # Valid values: Disabled, QueueMembersOnly, AnyAgent
  groups                   = [genesyscloud_group.example_group.id, genesyscloud_group.example_group2.id]

  media_settings_call {
    alerting_timeout_sec      = 30
    service_level_percentage  = 0.7
    service_level_duration_ms = 10000
  }
  routing_rules {
    operator     = "MEETS_THRESHOLD"
    threshold    = 9
    wait_seconds = 300
  }

  default_script_ids = {
    EMAIL = genesyscloud_script.example_script.id
    # CHAT  = data.genesyscloud_script.chat.id
  }

  wrapup_codes = [genesyscloud_routing_wrapupcode.win.id]
}

resource "genesyscloud_routing_queue" "example_queue2" {
  name                     = "Example Queue 2"
  division_id              = data.genesyscloud_auth_division_home.home.id
  description              = "This is an example description 2"
  acw_wrapup_prompt        = "MANDATORY_TIMEOUT"
  acw_timeout_ms           = 300000
  skill_evaluation_method  = "BEST"
  queue_flow_id            = genesyscloud_flow.inqueue_flow.id
  whisper_prompt_id        = genesyscloud_architect_user_prompt.welcome_greeting.id
  auto_answer_only         = true
  enable_transcription     = true
  enable_audio_monitoring  = true
  enable_manual_assignment = true
  calling_party_name       = "Example Inc."
  groups                   = [genesyscloud_group.example_group.id, genesyscloud_group.example_group2.id]

  media_settings_call {
    alerting_timeout_sec      = 30
    service_level_percentage  = 0.7
    service_level_duration_ms = 10000
  }
  routing_rules {
    operator     = "MEETS_THRESHOLD"
    threshold    = 9
    wait_seconds = 300
  }

  default_script_ids = {
    EMAIL = genesyscloud_script.example_script.id
    # CHAT  = data.genesyscloud_script.chat.id
  }

  wrapup_codes = [genesyscloud_routing_wrapupcode.win.id]
}

resource "genesyscloud_routing_queue" "example_queue_with_bullseye_ring" {
  name                     = "Example Queue Bullseye"
  division_id              = data.genesyscloud_auth_division_home.home.id
  description              = "This is an example description"
  acw_wrapup_prompt        = "MANDATORY_TIMEOUT"
  acw_timeout_ms           = 300000
  skill_evaluation_method  = "BEST"
  queue_flow_id            = genesyscloud_flow.inqueue_flow.id
  whisper_prompt_id        = genesyscloud_architect_user_prompt.welcome_greeting.id
  auto_answer_only         = true
  enable_transcription     = true
  enable_audio_monitoring  = true
  enable_manual_assignment = true
  calling_party_name       = "Example Inc."

  # outbound_messaging_sms_address_id = "+13179821000"
  outbound_email_address {
    domain_id = genesyscloud_routing_email_domain.example_domain_com.id
    route_id  = genesyscloud_routing_email_route.example_route.id
  }
  media_settings_call {
    alerting_timeout_sec      = 30
    service_level_percentage  = 0.7
    service_level_duration_ms = 10000
  }
  routing_rules {
    operator     = "MEETS_THRESHOLD"
    threshold    = 9
    wait_seconds = 300
  }
  bullseye_rings {
    expansion_timeout_seconds = 15.1
    skills_to_remove          = [genesyscloud_routing_skill.example_skill.id]

    member_groups {
      member_group_id   = genesyscloud_group.bullseye_rings_group1.id
      member_group_type = "GROUP"
    }
    member_groups {
      member_group_id   = genesyscloud_group.bullseye_rings_group2.id
      member_group_type = "GROUP"
    }
  }
  default_script_ids = {
    EMAIL = genesyscloud_script.example_script.id
    # CHAT  = data.genesyscloud_script.chat.id
  }
  members {
    user_id  = genesyscloud_user.queue_user3.id
    ring_num = 2
  }

  wrapup_codes = [genesyscloud_routing_wrapupcode.win.id]
}

resource "genesyscloud_routing_queue" "example_queue_with_conditional_group_activation" {
  name                     = "Example Queue with CGA"
  division_id              = data.genesyscloud_auth_division_home.home.id
  description              = "This is an example description"
  acw_wrapup_prompt        = "MANDATORY_TIMEOUT"
  acw_timeout_ms           = 300000
  skill_evaluation_method  = "ALL"
  queue_flow_id            = genesyscloud_flow.inqueue_flow.id
  whisper_prompt_id        = genesyscloud_architect_user_prompt.welcome_greeting.id
  auto_answer_only         = false
  enable_transcription     = false
  enable_audio_monitoring  = false
  enable_manual_assignment = true
  calling_party_name       = "Example Inc."

  media_settings_call {
    alerting_timeout_sec      = 30
    service_level_percentage  = 0.8
    service_level_duration_ms = 20000
  }
  bullseye_rings {
    expansion_timeout_seconds = 15.1
    member_groups {
      member_group_id   = genesyscloud_group.example_group.id
      member_group_type = "SKILLGROUP"
    }
    member_groups {
      member_group_id   = genesyscloud_group.example_group2.id
      member_group_type = "GROUP"
    }
  }
  conditional_group_activation {
    pilot_rule {
      condition_expression = "C1"
      conditions {
        simple_metric {
          metric = "EstimatedWaitTime"
        }
        operator = "GreaterThan"
        value    = 30
      }
    }
    rules {
      condition_expression = "C1 or C2"
      conditions {
        simple_metric {
          queue_id = genesyscloud_routing_queue.example_queue.id
          metric   = "IdleAgentCount"
        }
        operator = "GreaterThan"
        value    = 10
      }
      conditions {
        simple_metric {
          queue_id = genesyscloud_routing_queue.example_queue.id
          metric   = "EstimatedWaitTime"
        }
        operator = "LessThanOrEqualTo"
        value    = 60
      }
      groups {
        member_group_id   = genesyscloud_group.example_group.id
        member_group_type = "SKILLGROUP"
      }
    }
    rules {
      condition_expression = "C1"
      conditions {
        simple_metric {
          queue_id = genesyscloud_routing_queue.example_queue2.id
          metric   = "IdleAgentCount"
        }
        operator = "GreaterThanOrEqualTo"
        value    = 10
      }
      groups {
        member_group_id   = genesyscloud_group.example_group2.id
        member_group_type = "GROUP"
      }
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) Queue name.

### Optional

- `acw_timeout_ms` (Number) The amount of time the agent can stay in ACW (Min: 1 sec, Max: 60 min). Can only be used when ACW is AGENT_REQUESTED, MANDATORY_TIMEOUT or MANDATORY_FORCED_TIMEOUT.
- `acw_wrapup_prompt` (String) This field controls how the UI prompts the agent for a wrapup (MANDATORY | OPTIONAL | MANDATORY_TIMEOUT | MANDATORY_FORCED_TIMEOUT | AGENT_REQUESTED). Defaults to `MANDATORY_TIMEOUT`.
- `agent_owned_routing` (Block List, Max: 1) The Agent Owned Routing settings for the queue. (see [below for nested schema](#nestedblock--agent_owned_routing))
- `all_outbound_email_addresses` (Block List) The list of all outbound email addresses (domain + route) assigned to the queue. Supports multiple email domains/routes, unlike the deprecated single outbound_email_address block. Requires the multiple outbound email addresses feature to be enabled on the org. When set, outbound_email_address (the default outbound email address) must also be set and must be one of the entries in this list. (see [below for nested schema](#nestedblock--all_outbound_email_addresses))
- `auto_answer_only` (Boolean) Specifies whether the configured whisper should play for all ACD calls, or only for those which are auto-answered. Defaults to `true`.
- `bullseye_rings` (Block List, Max: 6) The bullseye ring settings for the queue. (see [below for nested schema](#nestedblock--bullseye_rings))
- `calling_party_name` (String) The name to use for caller identification for outbound calls from this queue.
- `calling_party_number` (String) The phone number to use for caller identification for outbound calls from this queue.
- `canned_response_libraries` (Block List, Max: 1) Canned response library IDs and mode with which they are associated with the queue. (see [below for nested schema](#nestedblock--canned_response_libraries))
- `conditional_group_activation` (Block List, Max: 1) The Conditional Group Activation settings for the queue. (see [below for nested schema](#nestedblock--conditional_group_activation))
- `conditional_group_routing_rules` (Block List, Max: 5) The Conditional Group Routing settings for the queue. **Important:** conditional_group_routing_rules is deprecated in genesyscloud_routing_queue. CGR is now a standalone resource, please set ENABLE_STANDALONE_CGR in your environment variables to enable and use genesyscloud_routing_queue_conditional_group_routing. When ENABLE_STANDALONE_CGR is set, this attribute will not be read or exported. The two approaches are mutually exclusive to prevent duplicate data during org exports. (see [below for nested schema](#nestedblock--conditional_group_routing_rules))
- `default_media_language` (String) The canonical language code (e.g. en-US) used for the default media language on the queue.
- `default_script_ids` (Map of String) The default script IDs for each communication type. Communication types: (CALL | CALLBACK | CHAT | COBROWSE | EMAIL | MESSAGE | SOCIAL_EXPRESSION | VIDEO | SCREENSHARE)
- `description` (String) Queue description.
- `direct_routing` (Block List, Max: 1) The Direct Routing settings for the queue. (see [below for nested schema](#nestedblock--direct_routing))
- `division_id` (String) The division to which this queue will belong. If not set, the home division will be used.
- `email_in_queue_flow_id` (String) The in-queue flow ID to use for email conversations waiting in queue.
- `enable_audio_monitoring` (Boolean) Indicates whether audio monitoring is enabled for this queue.
- `enable_manual_assignment` (Boolean) Indicates whether manual assignment is enabled for this queue. Defaults to `false`.
- `enable_transcription` (Boolean) Indicates whether voice transcription is enabled for this queue. Defaults to `false`.
- `groups` (Set of String) List of group ids assigned to the queue
- `ignore_members` (Boolean) If true, queue members will not be managed through Terraform state or API updates. This provides backwards compatibility for configurations where queue members are managed outside of Terraform.
- `last_agent_routing_mode` (String) The Last Agent Routing Mode for the queue.
- `media_settings_call` (Block List, Max: 1) Call media settings. (see [below for nested schema](#nestedblock--media_settings_call))
- `media_settings_callback` (Block List, Max: 1) Callback media settings. (see [below for nested schema](#nestedblock--media_settings_callback))
- `media_settings_chat` (Block List, Max: 1) Chat media settings. (see [below for nested schema](#nestedblock--media_settings_chat))
- `media_settings_email` (Block List, Max: 1) Email media settings. (see [below for nested schema](#nestedblock--media_settings_email))
- `media_settings_message` (Block List, Max: 1) Message media settings. (see [below for nested schema](#nestedblock--media_settings_message))
- `members` (Block List) Users in the queue. If not set, this resource will not manage members. If a user is already assigned to this queue via a group, attempting to assign them using this field will cause an error to be thrown. (see [below for nested schema](#nestedblock--members))
- `message_in_queue_flow_id` (String) The in-queue flow ID to use for message conversations waiting in queue.
- `on_hold_prompt_id` (String) The audio to be played when calls on this queue are on hold. If not configured, the default on-hold music will play.
- `outbound_email_address` (Block List, Max: 1) The outbound email address settings for this queue. **Note**: outbound_email_address is deprecated in genesyscloud_routing_queue. OEA is now a standalone resource, please set ENABLE_STANDALONE_EMAIL_ADDRESS in your environment variables to enable and use genesyscloud_routing_queue_outbound_email_address (see [below for nested schema](#nestedblock--outbound_email_address))
- `outbound_messaging_open_messaging_recipient_id` (String) The unique ID of the outbound messaging open messaging recipient for the queue.
- `outbound_messaging_sms_address_id` (String) The unique ID of the outbound messaging SMS address for the queue.
- `outbound_messaging_whatsapp_recipient_id` (String) The unique ID of the outbound messaging whatsapp recipient for the queue.
- `peer_id` (String) The ID of an associated external queue
- `queue_flow_id` (String) The in-queue flow ID to use for call conversations waiting in queue.
- `routing_rules` (Block List, Max: 6) The routing rules for the queue, used for routing to known or preferred agents. (see [below for nested schema](#nestedblock--routing_rules))
- `scoring_method` (String) The Scoring Method for the queue. Defaults to TimestampAndPriority. Defaults to `TimestampAndPriority`.
- `skill_evaluation_method` (String) The skill evaluation method to use when routing conversations (NONE | BEST | ALL). Defaults to `ALL`.
- `skill_groups` (Set of String) List of skill group ids assigned to the queue.
- `source_queue_id` (String) The id of an existing queue to copy the settings (does not include GPR settings) from when creating a new queue.
- `suppress_in_queue_call_recording` (Boolean) Indicates whether recording in-queue calls is suppressed for this queue. Defaults to `true`.
- `teams` (Set of String) List of ids assigned to the queue
- `whisper_prompt_id` (String) The prompt ID used for whisper on the queue, if configured.
- `wrapup_codes` (List of String) IDs of wrapup codes assigned to this queue. If not set, this resource will not manage wrapup codes.

### Read-Only

- `id` (String) The ID of this resource.

<a id="nestedblock--agent_owned_routing"></a>
### Nested Schema for `agent_owned_routing`

Optional:

- `enable_agent_owned_callbacks` (Boolean) Indicates if Agent Owned Callbacks are enabled for the queue.
- `max_owned_callback_delay_hours` (Number) The max amount of time a callback can be scheduled out into the future (in hours). Allowable range 1 - 720 hour(s) (inclusive).
- `max_owned_callback_hours` (Number) The max amount of time a callback can be owned (in hours). Allowable range 1 - 168 hour(s) (inclusive).


<a id="nestedblock--all_outbound_email_addresses"></a>
### Nested Schema for `all_outbound_email_addresses`

Required:

- `domain_id` (String) Unique ID of the email domain. e.g. "test.example.com"
- `route_id` (String) Unique ID of the email route.


<a id="nestedblock--bullseye_rings"></a>
### Nested Schema for `bullseye_rings`

Required:

- `expansion_timeout_seconds` (Number) Seconds to wait in this ring before moving to the next.

Optional:

- `member_groups` (Block Set) (see [below for nested schema](#nestedblock--bullseye_rings--member_groups))
- `skills_to_remove` (Set of String) Skill IDs to remove on ring exit.

<a id="nestedblock--bullseye_rings--member_groups"></a>
### Nested Schema for `bullseye_rings.member_groups`

Required:

- `member_group_id` (String) ID (GUID) for Group, SkillGroup, Team
- `member_group_type` (String) The type of the member group. Accepted values: TEAM, GROUP, SKILLGROUP



<a id="nestedblock--canned_response_libraries"></a>
### Nested Schema for `canned_response_libraries`

Optional:

- `library_ids` (Set of String) Set of canned response library IDs associated with the queue. Populate this field only when the mode is set to SelectedOnly.
- `mode` (String) The association mode of canned response libraries to queue.Valid values: All, SelectedOnly, None.


<a id="nestedblock--conditional_group_activation"></a>
### Nested Schema for `conditional_group_activation`

Required:

- `rules` (Block List, Min: 1, Max: 5) The set of rules to be periodically executed on the queue (if the pilot rule evaluates as true or there is no pilot rule). (see [below for nested schema](#nestedblock--conditional_group_activation--rules))

Optional:

- `pilot_rule` (Block List, Max: 1) The pilot rule for this queue, which executes periodically to determine queue health. (see [below for nested schema](#nestedblock--conditional_group_activation--pilot_rule))

<a id="nestedblock--conditional_group_activation--rules"></a>
### Nested Schema for `conditional_group_activation.rules`

Required:

- `condition_expression` (String) A string expression that defines the relationships of conditions in this rule.
- `conditions` (Block List, Min: 1, Max: 10) The list of conditions used in this rule. (see [below for nested schema](#nestedblock--conditional_group_activation--rules--conditions))
- `groups` (Block Set, Min: 1, Max: 5) The group(s) to activate if the rule evaluates as true. (see [below for nested schema](#nestedblock--conditional_group_activation--rules--groups))

<a id="nestedblock--conditional_group_activation--rules--conditions"></a>
### Nested Schema for `conditional_group_activation.rules.conditions`

Required:

- `operator` (String) The operator used to compare the actual value against the threshold value. Valid values: GreaterThan, GreaterThanOrEqualTo, LessThan, LessThanOrEqualTo, EqualTo, NotEqualTo.
- `simple_metric` (Block List, Min: 1, Max: 1) Instructs this condition to evaluate a simple queue-level metric. (see [below for nested schema](#nestedblock--conditional_group_activation--rules--conditions--simple_metric))
- `value` (Number) The threshold value, beyond which a rule evaluates as true.

<a id="nestedblock--conditional_group_activation--rules--conditions--simple_metric"></a>
### Nested Schema for `conditional_group_activation.rules.conditions.simple_metric`

Required:

- `metric` (String) The queue metric being evaluated.  Valid values: EstimatedWaitTime, ServiceLevel, IdleAgentCount.

Optional:

- `queue_id` (String) The queue being evaluated for this rule.  If null, the current queue will be used.



<a id="nestedblock--conditional_group_activation--rules--groups"></a>
### Nested Schema for `conditional_group_activation.rules.groups`

Required:

- `member_group_id` (String) ID (GUID) for Group, SkillGroup, Team
- `member_group_type` (String) The type of the member group. Accepted values: TEAM, GROUP, SKILLGROUP



<a id="nestedblock--conditional_group_activation--pilot_rule"></a>
### Nested Schema for `conditional_group_activation.pilot_rule`

Required:

- `condition_expression` (String) A string expression that defines the relationships of conditions in this rule.
- `conditions` (Block List, Min: 1, Max: 10) The list of conditions used in this rule. (see [below for nested schema](#nestedblock--conditional_group_activation--pilot_rule--conditions))

<a id="nestedblock--conditional_group_activation--pilot_rule--conditions"></a>
### Nested Schema for `conditional_group_activation.pilot_rule.conditions`

Required:

- `operator` (String) The operator used to compare the actual value against the threshold value. Valid values: GreaterThan, GreaterThanOrEqualTo, LessThan, LessThanOrEqualTo, EqualTo, NotEqualTo.
- `simple_metric` (Block List, Min: 1, Max: 1) Instructs this condition to evaluate a simple queue-level metric. (see [below for nested schema](#nestedblock--conditional_group_activation--pilot_rule--conditions--simple_metric))
- `value` (Number) The threshold value, beyond which a rule evaluates as true.

<a id="nestedblock--conditional_group_activation--pilot_rule--conditions--simple_metric"></a>
### Nested Schema for `conditional_group_activation.pilot_rule.conditions.simple_metric`

Required:

- `metric` (String) The queue metric being evaluated.  Valid values: EstimatedWaitTime, ServiceLevel, IdleAgentCount.

Optional:

- `queue_id` (String) The queue being evaluated for this rule.  If null, the current queue will be used.





<a id="nestedblock--conditional_group_routing_rules"></a>
### Nested Schema for `conditional_group_routing_rules`

Required:

- `groups` (Block Set, Min: 1) The group(s) to activate if the rule evaluates as true. (see [below for nested schema](#nestedblock--conditional_group_routing_rules--groups))

Optional:

- `condition_value` (Number) The limit value, beyond which a rule evaluates as true.
- `metric` (String) The queue metric being evaluated. Valid values: EstimatedWaitTime, ServiceLevel Defaults to `EstimatedWaitTime`.
- `operator` (String) The operator that compares the actual value against the condition value. Valid values: GreaterThan, GreaterThanOrEqualTo, LessThan, LessThanOrEqualTo.
- `queue_id` (String) The ID of the queue being evaluated for this rule. For rule 1, this is always the current queue, so no queue id should be specified for the first rule. If the queue references itself, it will be automatically removed during export (the API interprets null as "use the current queue").
- `wait_seconds` (Number) The number of seconds to wait in this rule, if it evaluates as true, before evaluating the next rule. For the final rule, this is ignored, so need not be specified. Defaults to `2`.

<a id="nestedblock--conditional_group_routing_rules--groups"></a>
### Nested Schema for `conditional_group_routing_rules.groups`

Required:

- `member_group_id` (String) ID (GUID) for Group, SkillGroup, Team
- `member_group_type` (String) The type of the member group. Accepted values: TEAM, GROUP, SKILLGROUP



<a id="nestedblock--direct_routing"></a>
### Nested Schema for `direct_routing`

Optional:

- `agent_wait_seconds` (Number) Time (in seconds) that a Direct Routing interaction will wait for Direct Routing agent before going to selected backup. Valid range [60, 864000]. Defaults to `60`.
- `backup_queue_id` (String) ID of another queue to be used as the default backup if an agent does not have their Backup Settings configured. If not set, the current queue will be used as backup, but with Direct Routing criteria removed from the conversation.
- `call_use_agent_address_outbound` (Boolean) Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for calls. Defaults to `true`.
- `email_use_agent_address_outbound` (Boolean) Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for emails. Defaults to `true`.
- `message_use_agent_address_outbound` (Boolean) Boolean indicating if user Direct Routing addresses should be used outbound on behalf of queue in place of Queue address for messages. Defaults to `true`.
- `wait_for_agent` (Boolean) Flag indicating if Direct Routing interactions should wait for Direct Routing agent or go immediately to selected backup. Defaults to `false`.


<a id="nestedblock--media_settings_call"></a>
### Nested Schema for `media_settings_call`

Optional:

- `alerting_timeout_sec` (Number) Alerting timeout in seconds. Must be >= 7. Defaults to 8 when the media settings block is specified but this value is omitted. Defaults to `8`.
- `auto_answer_alert_tone_seconds` (Number) How long to play the alerting tone for an auto-answer interaction.
- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings. Defaults to `false`.
- `manual_answer_alert_tone_seconds` (Number) How long to play the alerting tone for a manual-answer interaction.
- `service_level_duration_ms` (Number) Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted. Defaults to `20000`.
- `service_level_percentage` (Number) The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted. Defaults to `0.8`.


<a id="nestedblock--media_settings_callback"></a>
### Nested Schema for `media_settings_callback`

Optional:

- `alerting_timeout_sec` (Number) Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted. Defaults to `30`.
- `answering_machine_flow_id` (String) The inbound flow to transfer to if an answering machine is detected during the outbound call of a customer first callback when answeringMachineReactionType is set to TransferToFlow.
- `answering_machine_reaction_type` (String) The action to take if an answering machine is detected during the outbound call of a customer first callback. Valid values include: HangUp, TransferToQueue, TransferToFlow
- `auto_answer_alert_tone_seconds` (Number) How long to play the alerting tone for an auto-answer interaction.
- `auto_dial_delay_seconds` (Number) Time in seconds after agent connects to callback before outgoing call is auto-dialed. Allowable values in range 0 - 1200 seconds. Defaults to 300 seconds.
- `auto_end_delay_seconds` (Number) Time in seconds after agent disconnects from the outgoing call before the encasing callback is auto-ended. Allowable values in range 0 - 1200 seconds. Defaults to 300 seconds.
- `edge_group_id` (String) The identifier of the edge group that will place the calls. Can be set to specify a custom edge group instead of the default one.
- `enable_agent_reservation` (Boolean) The property to enable pre-dial agent reservation. Defaults to `false`.
- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings. Defaults to `false`.
- `enable_auto_dial_and_end` (Boolean) Flag to enable Auto-Dial and Auto-End automation for callbacks on this queue. Defaults to `false`.
- `live_voice_flow_id` (String) The inbound flow to transfer to if a live voice is detected during the outbound call of a customer first callback.
- `live_voice_reaction_type` (String) The action to take if a live voice is detected during the outbound call of a customer first callback. Valid values include: HangUp, TransferToQueue, TransferToFlow
- `manual_answer_alert_tone_seconds` (Number) How long to play the alerting tone for a manual-answer interaction.
- `max_callback_delay_hours` (Number) The max amount of time a callback can be scheduled out into the future, in hours. Allowable values in range 1 - 720 hours (inclusive).
- `max_retry_count` (Number) Maximum number of retries that should be attempted to try and connect a customer first callback to a customer when the initial callback attempt did not connect.
- `mode` (String) The mode callbacks will use on this queue.
- `pacing_modifier` (Number) Controls the maximum number of outbound calls at one time when mode is CustomerFirst.
- `retry_delay_seconds` (Number) Delay in seconds between each retry of a customer first callback.
- `service_level_duration_ms` (Number) Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted. Defaults to `20000`.
- `service_level_percentage` (Number) The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted. Defaults to `0.8`.
- `site_id` (String) The identifier of the site to be used for dialing. If omitted, the default telephony site for the organization is used.


<a id="nestedblock--media_settings_chat"></a>
### Nested Schema for `media_settings_chat`

Optional:

- `alerting_timeout_sec` (Number) Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted. Defaults to `30`.
- `auto_answer_alert_tone_seconds` (Number) How long to play the alerting tone for an auto-answer interaction.
- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings. Defaults to `false`.
- `manual_answer_alert_tone_seconds` (Number) How long to play the alerting tone for a manual-answer interaction.
- `service_level_duration_ms` (Number) Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted. Defaults to `20000`.
- `service_level_percentage` (Number) The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted. Defaults to `0.8`.


<a id="nestedblock--media_settings_email"></a>
### Nested Schema for `media_settings_email`

Optional:

- `alerting_timeout_sec` (Number) Alerting timeout in seconds. Must be >= 7. Defaults to 300 when the media settings block is specified but this value is omitted. Defaults to `300`.
- `auto_answer_alert_tone_seconds` (Number) How long to play the alerting tone for an auto-answer interaction.
- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings. Defaults to `false`.
- `manual_answer_alert_tone_seconds` (Number) How long to play the alerting tone for a manual-answer interaction.
- `service_level_duration_ms` (Number) Service Level target in milliseconds. Must be >= 1000. Defaults to 86400000 when the media settings block is specified but this value is omitted. Defaults to `86400000`.
- `service_level_percentage` (Number) The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted. Defaults to `0.8`.


<a id="nestedblock--media_settings_message"></a>
### Nested Schema for `media_settings_message`

Optional:

- `alerting_timeout_sec` (Number) Alerting timeout in seconds. Must be >= 7. Defaults to 30 when the media settings block is specified but this value is omitted. Defaults to `30`.
- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings. Defaults to `false`.
- `enable_inactivity_timeout` (Boolean) Indicates if inactivity timeout is enabled for all subtypes. The API does not enforce this, so its essentially a no-op. You should drive this configuration via the "sub_type_settings" configuration for each media type
- `inactivity_timeout_settings` (Block List, Max: 1) Inactivity timeout settings for messages. (see [below for nested schema](#nestedblock--media_settings_message--inactivity_timeout_settings))
- `service_level_duration_ms` (Number) Service Level target in milliseconds. Must be >= 1000. Defaults to 20000 when the media settings block is specified but this value is omitted. Defaults to `20000`.
- `service_level_percentage` (Number) The desired Service Level. A float value between 0 and 1. Defaults to 0.8 when the media settings block is specified but this value is omitted. Defaults to `0.8`.
- `sub_type_settings` (Block List) Map of media subtype to media subtype specific settings. (see [below for nested schema](#nestedblock--media_settings_message--sub_type_settings))

<a id="nestedblock--media_settings_message--inactivity_timeout_settings"></a>
### Nested Schema for `media_settings_message.inactivity_timeout_settings`

Required:

- `action_type` (String) Action to take when timeout occurs. Valid values: DISCONNECT, SEND_TO_ARCHITECT_FLOW.
- `timeout_seconds` (Number) Timeout in seconds for inactivity on the interaction.

Optional:

- `flow_id` (String) Flow ID for architect flow action.


<a id="nestedblock--media_settings_message--sub_type_settings"></a>
### Nested Schema for `media_settings_message.sub_type_settings`

Required:

- `enable_auto_answer` (Boolean) Indicates if auto-answer is enabled for the given media type or subtype (default is false). Subtype settings take precedence over media type settings.
- `media_type` (String) The media subtype key (e.g. webmessaging, instagram, whatsapp).

Optional:

- `enable_inactivity_timeout` (Boolean) Indicates if inactivity timeout is enabled for the given subtype.



<a id="nestedblock--members"></a>
### Nested Schema for `members`

Required:

- `user_id` (String) User ID

Optional:

- `ring_num` (Number) Ring number between 1 and 6 for this user in the queue. Defaults to `1`.


<a id="nestedblock--outbound_email_address"></a>
### Nested Schema for `outbound_email_address`

Required:

- `domain_id` (String) Unique ID of the email domain. e.g. "test.example.com"
- `route_id` (String) Unique ID of the email route.


<a id="nestedblock--routing_rules"></a>
### Nested Schema for `routing_rules`

Optional:

- `operator` (String) Matching operator (MEETS_THRESHOLD | ANY). MEETS_THRESHOLD matches any agent with a score at or above the rule's threshold. ANY matches all specified agents, regardless of score. Defaults to `MEETS_THRESHOLD`.
- `threshold` (Number) Threshold required for routing attempt (generally an agent score). Ignored for operator ANY.
- `wait_seconds` (Number) Seconds to wait in this rule before moving to the next. Defaults to `5`.

