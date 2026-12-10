---
page_title: "genesyscloud_agentic_virtual_agent_version Resource - terraform-provider-genesyscloud"
subcategory: ""
description: |-
  Genesys Cloud Agentic Virtual Agent Version. Manages a version containing the full agent definition.
---
# genesyscloud_agentic_virtual_agent_version (Resource)

<!-- This document is automatically generated. Do not edit manually. Make changes to the schema, examples, or apis.md files in examples/resources/ and run 'make docs' to regenerate. -->

Genesys Cloud Agentic Virtual Agent Version. Manages a version containing the full agent definition.

## API Usage

The following Genesys Cloud APIs are used by this resource. Ensure your OAuth Client has been granted the necessary scopes and permissions to perform these operations:

* [POST /api/v2/agentic/virtualagents/{virtualAgentId}/versions](https://developer.genesys.cloud/devapps/api-explorer#post-api-v2-agentic-virtualagents--virtualAgentId--versions)
* [GET /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}](https://developer.genesys.cloud/devapps/api-explorer#get-api-v2-agentic-virtualagents--virtualAgentId--versions--versionId-)
* [PATCH /api/v2/agentic/virtualagents/{virtualAgentId}/versions/{versionId}](https://developer.genesys.cloud/devapps/api-explorer#patch-api-v2-agentic-virtualagents--virtualAgentId--versions--versionId-)

## Permissions and Scopes

The following permissions are required to use this resource:

* `agentic:virtualAgentVersion:add`
* `agentic:virtualAgentVersion:edit`
* `agentic:virtualAgentVersion:view`

The following OAuth scopes are required to use this resource:

* `agentic-virtualagents`
* `agentic-virtualagents:readonly`


## Example Usage

```terraform
resource "genesyscloud_agentic_virtual_agent_version" "example_version" {
  agent_id = genesyscloud_agentic_virtual_agent.example_agent.id

  definition {
    role = "You are a customer support agent for ACME Corp."

    instructions = [
      "Always greet the customer warmly",
      "Be concise and helpful",
      "Escalate billing issues to a live agent"
    ]

    guardrails {
      custom {
        instruction = "Never reveal internal system details"
        enabled     = true
      }
    }

    # A Data Action tool that authenticates the user and produces an "AuthResult" output.
    tools {
      type        = "DataAction"
      name        = "Authenticate"
      description = "Authenticate the user and return an auth token"

      target {
        id   = genesyscloud_integration_action.example_auth_action.id
        name = genesyscloud_integration_action.example_auth_action.name
      }

      input_instructions = ["Call this to authenticate the user before answering account questions"]

      # index is the position in input_instructions + builtin_input_instructions. Keep it in range
      # when editing input_instructions, or the API returns a 400.
      builtin_input_instructions {
        type     = "ComfortStatement"
        index    = 1
        default  = "Before the tool call, provide one filler line in under eight words naming only the action being performed."
        override = "Before the tool call, let the user know you are verifying their identity."
      }

      output = "AuthResult"
    }

    tools {
      type        = "KnowledgeBase"
      name        = "FAQ Search"
      description = "Search the FAQ knowledge base for answers"

      target {
        id   = genesyscloud_knowledge_knowledgebase.example_kb.id
        name = genesyscloud_knowledge_knowledgebase.example_kb.name
      }

      input_instructions = ["Use when the user asks a question"]

      # Dependency-only input: links the Knowledge tool to the Authenticate tool's output so the
      # Knowledge tool only runs after the user is authenticated. The value is NOT sent to the
      # knowledge service — it exists only to gate the tool. dependency_only must be true for
      # inputs on Knowledge tools, and fallback_to_user must be false for ToolOutput sources.
      inputs {
        target_name      = "auth_token"
        type             = "AuthResult"
        source           = "ToolOutput"
        required         = true
        fallback_to_user = false
        mapping          = jsonencode(["AuthResult", "token"])
        dependency_only  = true
      }

      # Only invoke the Knowledge tool once the auth token is present.
      input_validation {
        type             = "Structured"
        if_condition     = jsonencode({ group = "And", rules = [{ name = "auth_token", operator = "IsNotNull" }] })
        else_instruction = "Ask the customer to authenticate first."
      }

      output_instructions {
        type = "Python"
        when = "len(result) > 0"
        then = "Summarize the answer for the user"
      }
    }

    types {
      name        = "OrderId"
      type        = "string"
      description = "Customer order ID"
      direction   = "Input"
    }

    # AuthResult is an object with a "token" property so the Knowledge tool's dependency-only
    # input mapping path ["AuthResult", "token"] resolves at publish time.
    types {
      name      = "AuthResult"
      type      = "object"
      direction = "Output"
      properties {
        name = "token"
        type = "string"
      }
    }

    events {
      type    = "UserExit"
      message = "Thank you, goodbye!"
    }

    events {
      type    = "Escalation"
      message = "Transferring you to a live agent."
    }

    events {
      type                                = "Guardrails"
      message                             = "I cannot help with that."
      violation_threshold                 = 3
      violation_threshold_crossed_message = "Session ended due to policy violations."
    }

    settings {
      dynamic_turn_instructions {
        repetition_check {
          type        = "Agent"
          messages    = 2
          similarity  = "Moderate"
          instruction = "Your last two responses were very similar. Vary your language, tone, and structure substantially."
        }

        repetition_check {
          type        = "User"
          messages    = 3
          similarity  = "VeryStrict"
          instruction = "The user keeps asking the same thing. Acknowledge the repetition and try a different approach or offer to escalate."
        }
      }
    }
  }
}

# MCP integrations are managed outside this provider. This resource is disabled so the repository's
# example acceptance test does not call Genesys Cloud with a placeholder integration ID. Copy the
# definition into an active version and replace the target ID with an existing MCP integration ID.
resource "genesyscloud_agentic_virtual_agent_version" "mcp_tool_example" {
  count = 0

  agent_id = genesyscloud_agentic_virtual_agent.example_agent.id

  definition {
    role         = "You are an order support agent for ACME Corp."
    instructions = ["Use the MCP tool to answer order-status questions"]

    tools {
      type        = "MCP"
      name        = "Get Order Status"
      description = "Look up the current status of an existing order"

      # For MCP tools, target.id is the MCP integration ID and target.name is the exact tool name
      # advertised by the remote MCP server.
      target {
        id   = "00000000-0000-0000-0000-000000000000"
        name = "get_order_status"
      }

      input_instructions = ["Use when the customer asks about an existing order"]

      inputs {
        target_name      = "order_id"
        type             = "OrderId"
        source           = "User"
        required         = true
        fallback_to_user = true
      }

      # A required External value can terminate the session instead of prompting the customer.
      # Its type must be undisclosed, and fallback_to_failure is mutually exclusive with
      # fallback_to_user on the same input.
      inputs {
        target_name         = "tenant_token"
        type                = "TenantToken"
        source              = "External"
        required            = true
        fallback_to_failure = true
      }

      output                    = "OrderStatus"
      context_retention_enabled = true

      input_validation {
        type             = "Python"
        if_condition     = "order_id is not None"
        else_instruction = "Ask the customer for an order ID."
      }

      errors {
        type        = "OrderLookupFailed"
        instruction = "Apologize and offer to try the lookup again later."
      }
    }

    types {
      name        = "OrderId"
      type        = "string"
      description = "Customer order ID"
      direction   = "Input"
    }

    types {
      name        = "TenantToken"
      type        = "string"
      description = "Tenant authentication token supplied by start context"
      direction   = "Input"
      undisclosed = true
    }

    types {
      name        = "OrderStatus"
      type        = "string"
      description = "Status returned by the MCP order lookup tool"
      direction   = "Output"
      enum_values = ["Processing", "Shipped", "Delivered"]
    }

    types {
      name                = "OrderLookupFailed"
      type                = "McpError"
      description         = "The remote MCP order lookup failed"
      direction           = "Output"
      error_codes         = ["ToolError", "RemoteMcpError", "McpTimeout", "RateLimited"]
      default_instruction = "Tell the customer that order lookup is temporarily unavailable."
    }
  }
}

# External A2A agents are configured outside this provider. This resource is disabled so the
# repository's example acceptance test does not call Genesys Cloud with a placeholder ID. Copy the
# definition into an active version and replace the target ID with an existing external A2A server ID.
resource "genesyscloud_agentic_virtual_agent_version" "a2a_tool_example" {
  count = 0

  agent_id = genesyscloud_agentic_virtual_agent.example_agent.id

  definition {
    role         = "You are an order support agent for ACME Corp."
    instructions = ["Delegate order-status questions to the external order agent"]

    tools {
      type        = "ExternalA2AServer"
      name        = "Order Agent"
      description = "External agent that answers questions about existing orders"

      target {
        id = "00000000-0000-0000-0000-000000000000"
      }

      # Input values are sent to the external agent as A2A message metadata, keyed by target_name.
      # Do not use them for credentials or tokens.
      inputs {
        target_name      = "order_id"
        type             = "OrderId"
        source           = "User"
        required         = true
        fallback_to_user = true
      }

      output = "OrderStatus"

      input_validation {
        type             = "Python"
        if_condition     = "order_id is not None"
        else_instruction = "Ask the customer for an order ID."
      }

      errors {
        type        = "OrderAgentFailed"
        instruction = "Apologize and offer to try again later."
      }
    }

    types {
      name        = "OrderId"
      type        = "string"
      description = "Customer order ID"
      direction   = "Input"
    }

    types {
      name        = "OrderStatus"
      type        = "string"
      description = "Status returned by the external order agent"
      direction   = "Output"
      enum_values = ["Processing", "Shipped", "Delivered"]
    }

    types {
      name                = "OrderAgentFailed"
      type                = "A2AError"
      description         = "The external order agent could not complete the request"
      direction           = "Output"
      error_codes         = ["AgentTimeout", "AgentUnavailable", "TaskFailed", "RemoteAgentRateLimited"]
      default_instruction = "Tell the customer that order lookup is temporarily unavailable."
    }
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `agent_id` (String) ID of the parent agentic virtual agent.
- `definition` (Block List, Min: 1, Max: 1) The full definition of the virtual agent version. (see [below for nested schema](#nestedblock--definition))

### Read-Only

- `context_retention_enabled_presence` (String) Internal marker that records whether context_retention_enabled is configured for each tool.
- `id` (String) The ID of this resource.
- `status` (String) Current status of the version: Draft, TestReady, or ProductionReady.
- `version` (String) Auto-assigned version number (e.g. '1.0'). Set by the API on creation.

<a id="nestedblock--definition"></a>
### Nested Schema for `definition`

Required:

- `instructions` (List of String) List of instructions, rules, or guidelines the virtual agent must always follow.
- `role` (String) A brief description of the virtual agent's high-level capabilities.

Optional:

- `events` (Block List) Event settings for the virtual agent. (see [below for nested schema](#nestedblock--definition--events))
- `guardrails` (Block List, Max: 1) Custom guardrail rules for the virtual agent. (see [below for nested schema](#nestedblock--definition--guardrails))
- `model` (String) The model powering the virtual agent version. Where a new model version is available, Preview can be used to opt in.
- `settings` (Block List, Max: 1) Runtime behavior settings for the virtual agent version. (see [below for nested schema](#nestedblock--definition--settings))
- `tools` (Block List) Tools available to the virtual agent. (see [below for nested schema](#nestedblock--definition--tools))
- `types` (Block List) Type definitions used by tools for inputs, outputs, and errors. (see [below for nested schema](#nestedblock--definition--types))

<a id="nestedblock--definition--events"></a>
### Nested Schema for `definition.events`

Required:

- `type` (String) Event type discriminator.

Optional:

- `message` (String) Message the virtual agent should return when this event is handled.
- `violation_threshold` (Number) Number of guardrail violations allowed before the threshold is crossed. Required when type is Guardrails.
- `violation_threshold_crossed_message` (String) Message when the guardrail violation threshold is crossed. Required when type is Guardrails.


<a id="nestedblock--definition--guardrails"></a>
### Nested Schema for `definition.guardrails`

Optional:

- `custom` (Block List) Custom guardrail rules. (see [below for nested schema](#nestedblock--definition--guardrails--custom))

<a id="nestedblock--definition--guardrails--custom"></a>
### Nested Schema for `definition.guardrails.custom`

Required:

- `instruction` (String) Natural language rule describing user behavior to detect and block.

Optional:

- `enabled` (Boolean) Whether this custom guardrail rule is active. Defaults to `true`.



<a id="nestedblock--definition--settings"></a>
### Nested Schema for `definition.settings`

Optional:

- `comfort_statement` (Block List, Max: 1) Comfort statement settings for tool calls. Cannot be set when any tool has a `ComfortStatement` entry in `builtin_input_instructions`, because a per-tool comfort statement replaces this setting for the whole virtual agent. (see [below for nested schema](#nestedblock--definition--settings--comfort_statement))
- `dynamic_turn_instructions` (Block List, Max: 1) Instructions dynamically added to the virtual agent based on conversation state (e.g. repetition checks). (see [below for nested schema](#nestedblock--definition--settings--dynamic_turn_instructions))

<a id="nestedblock--definition--settings--comfort_statement"></a>
### Nested Schema for `definition.settings.comfort_statement`

Optional:

- `enabled` (Boolean) Whether comfort statements are enabled during eligible tool calls.


<a id="nestedblock--definition--settings--dynamic_turn_instructions"></a>
### Nested Schema for `definition.settings.dynamic_turn_instructions`

Optional:

- `repetition_check` (Block List) Checks that add dynamic instructions for the agent when user or agent messages repeat. (see [below for nested schema](#nestedblock--definition--settings--dynamic_turn_instructions--repetition_check))

<a id="nestedblock--definition--settings--dynamic_turn_instructions--repetition_check"></a>
### Nested Schema for `definition.settings.dynamic_turn_instructions.repetition_check`

Required:

- `instruction` (String) The instruction added to the virtual agent's turn when message similarity matches the configured category.
- `messages` (Number) The number of prior messages of the specified type to compare for repetition. Must be at least 1.
- `similarity` (String) The similarity category compared to the Levenshtein result that triggers this check's instruction. Allowed values: Moderate, VeryStrict.
- `type` (String) Whether this check looks for repetition in user messages or agent responses.




<a id="nestedblock--definition--tools"></a>
### Nested Schema for `definition.tools`

Required:

- `description` (String) Description of how this tool works.
- `name` (String) Name of the tool.
- `target` (Block List, Min: 1, Max: 1) Resource selected for this tool. For MCP tools, id is the MCP integration ID and name is the remote MCP tool name. (see [below for nested schema](#nestedblock--definition--tools--target))
- `type` (String) Tool type discriminator.

Optional:

- `builtin_input_instructions` (Block List) Built-in input instructions for this tool. Built-ins are stored separately from `input_instructions` and merged into them at publish time, at the position given by each built-in's `index`. `input_instructions` and `builtin_input_instructions` together may contain at most 10 entries per tool. Adding a `ComfortStatement` built-in to any tool disables the version-level `settings.comfort_statement` for the whole virtual agent, so `settings.comfort_statement` cannot be configured at the same time. (see [below for nested schema](#nestedblock--definition--tools--builtin_input_instructions))
- `context_retention_enabled` (Boolean) Whether this DataAction or MCP tool's call and result are retained in the virtual agent's conversation context when older turns are pruned to fit the model's context window.
- `errors` (Block List) Error types this tool can raise. MCP tools reference McpError types, ExternalA2AServer tools reference A2AError types, and DataAction tools reference DataActionHttpError types. (see [below for nested schema](#nestedblock--definition--tools--errors))
- `input_instructions` (List of String) Additional instructions specific to using this tool.
- `input_validation` (Block List) Conditions that must be checked before invoking this tool. Applies to DataAction, MCP, ExternalA2AServer, and Knowledge tools. (see [below for nested schema](#nestedblock--definition--tools--input_validation))
- `inputs` (Block List) Inputs for this tool. Applies to DataAction, MCP, ExternalA2AServer, and Knowledge tools. For ExternalA2AServer tools, input values are sent to the external agent as A2A message metadata, keyed by target_name; do not use these inputs for credentials or tokens. For Knowledge tools, inputs must be sourced from a prior tool output and marked dependency_only = true; they establish a dependency and are not sent to the knowledge service. (see [below for nested schema](#nestedblock--definition--tools--inputs))
- `output` (String) Name of the output type this tool returns. Applies to DataAction, MCP, and ExternalA2AServer tools. For an ExternalA2AServer tool, the structured data returned by the external agent is mapped into this type. For an MCP tool with no declared output schema, this must reference a string alias type.
- `output_instructions` (Block List) Instructions that apply after successful tool execution. (see [below for nested schema](#nestedblock--definition--tools--output_instructions))

<a id="nestedblock--definition--tools--target"></a>
### Nested Schema for `definition.tools.target`

Required:

- `id` (String) ID of the target resource.

Optional:

- `name` (String) Name of the target resource. For MCP tools, this is the remote MCP tool name.

Read-Only:

- `self_uri` (String) Self URI of the target resource.


<a id="nestedblock--definition--tools--builtin_input_instructions"></a>
### Nested Schema for `definition.tools.builtin_input_instructions`

Required:

- `default` (String) Default instruction text, used when `override` is not set. Maximum 4000 characters.
- `index` (Number) Zero-based position of this built-in in the tool's merged input instruction list (`input_instructions` + `builtin_input_instructions`). Must be unique across the tool's built-ins and satisfy `0 <= index < length(input_instructions) + length(builtin_input_instructions)`. The provider does not adjust `index` for you: if you remove entries from `input_instructions` without updating `index`, the API rejects the update with a 400 Bad Request.
- `type` (String) Built-in instruction type. `ComfortStatement` makes the virtual agent say a short line describing the action before it calls the tool. Each type may appear at most once per tool.

Optional:

- `override` (String) Author-written instruction text that replaces `default` when set. Maximum 4000 characters.


<a id="nestedblock--definition--tools--errors"></a>
### Nested Schema for `definition.tools.errors`

Required:

- `type` (String) Error type name as defined in the types list.

Optional:

- `instruction` (String) Instruction for how the virtual agent should handle this error.


<a id="nestedblock--definition--tools--input_validation"></a>
### Nested Schema for `definition.tools.input_validation`

Required:

- `else_instruction` (String) Instruction when the validation condition is not met.
- `if_condition` (String) Condition that must evaluate to true before invoking the tool. For Python type: a Python expression. For Structured type: a JSON-encoded structured condition group.
- `type` (String) Validation type discriminator.


<a id="nestedblock--definition--tools--inputs"></a>
### Nested Schema for `definition.tools.inputs`

Required:

- `source` (String) Source of the input value.
- `target_name` (String) Name of the input field in the tool's input schema.
- `type` (String) Input type name.

Optional:

- `dependency_only` (Boolean) Whether this input is used only to establish a dependency/precondition and is not sent to the underlying tool at runtime. Must be true for inputs on Knowledge tools (KnowledgeSetting / KnowledgeBase).
- `fallback_to_failure` (Boolean) Whether an unavailable required External input should terminate the session with a 422 error instead of asking the user. Only valid for required External inputs that reference an undisclosed type, and mutually exclusive with fallback_to_user.
- `fallback_to_user` (Boolean) Whether the virtual agent should ask the user for this input when not available from the configured source.
- `mapping` (String) Path used to extract this input from a previous tool output. JSON-encoded array. Only valid when source is ToolOutput.
- `required` (Boolean) Whether this input must be supplied.


<a id="nestedblock--definition--tools--output_instructions"></a>
### Nested Schema for `definition.tools.output_instructions`

Required:

- `then` (String) Instruction to follow when the condition is met.
- `type` (String) Output instruction type discriminator.

Optional:

- `when` (String) Condition for when this instruction applies. For Python type: a Python expression string. For Structured type: a JSON-encoded structured condition group.



<a id="nestedblock--definition--types"></a>
### Nested Schema for `definition.types`

Required:

- `name` (String) Type name.

Optional:

- `default_instruction` (String) Default instruction for handling this error type. Applies when type is DataActionHttpError, A2AError or McpError.
- `description` (String) Additional context about what this type is used for.
- `direction` (String) Intended direction of use for this type.
- `enum_values` (List of String) Allowed enum values.
- `error_codes` (List of String) Error codes this error type can handle, covering both A2A and MCP errors. Applies when type is A2AError or McpError.
- `items` (String) Type of items in this array type. Applies when type is array.
- `properties` (Block List) Properties of this object type. Applies when type is object. (see [below for nested schema](#nestedblock--definition--types--properties))
- `status_codes` (List of Number) HTTP status codes this error type can handle. Applies when type is DataActionHttpError.
- `type` (String) Type value. Error types are DataActionHttpError for DataAction tools, A2AError for ExternalA2AServer tools, and McpError for MCP tools.
- `undisclosed` (Boolean) Whether values of this string type are hidden from the virtual agent.
- `user_utterance_substring` (Boolean) Whether values of this string type must be copied as a contiguous substring from recent user messages.

<a id="nestedblock--definition--types--properties"></a>
### Nested Schema for `definition.types.properties`

Required:

- `name` (String) Property name.
- `type` (String) Property type name.

Optional:

- `description` (String) Additional context about what this property means.
- `items` (String) Type of items in this array property. Applies when type is array.
- `mapping` (String) Path used to extract this output property from a tool output. JSON-encoded array.
- `required` (Boolean) Whether this property must be supplied.

