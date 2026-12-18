package agentic_virtual_agent_version

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/provider"
	resourceExporter "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_exporter"
	registrar "github.com/mypurecloud/terraform-provider-genesyscloud/genesyscloud/resource_register"
)

/*
   resource_genesyscloud_agentic_virtual_agent_version_schema.go holds:

   1. The registration code that registers the Resource for the package.
   2. The resource schema definition for the agentic_virtual_agent_version resource.
*/

const ResourceType = "genesyscloud_agentic_virtual_agent_version"

// ResourceData represents an omitted nested boolean as false. This marker
// records whether each tool includes context_retention_enabled, so changes
// between an omitted value and false still trigger an update.
const contextRetentionPresenceAttribute = "context_retention_enabled_presence"

const builtinInputInstructionTypeComfortStatement = "ComfortStatement"

const builtinInstructionMaxLength = 4000

var agenticVirtualAgentMcpErrorCodes = []string{
	"ToolError",
	"EmptyToolResponse",
	"RemoteMcpError",
	"RemoteAuth",
	"InvalidRequest",
	"RateLimited",
	"InternalError",
	"McpTimeout",
}

var agenticVirtualAgentA2AErrorCodes = []string{
	"AgentAuthRequired",
	"AgentTaskIncomplete",
	"TaskRejected",
	"TaskCanceled",
	"RateLimited",
	"RemoteAgentRateLimited",
	"IntegrationConfigError",
	"InvalidToolInput",
	"InvalidToolOutput",
	"AgentAuthFailed",
	"InternalError",
	"RemoteAgentError",
	"TaskFailed",
	"TaskStateUnknown",
	"EmptyAgentResponse",
	"AgentUnavailable",
	"AgentUnreachable",
	"AgentTimeout",
}

// The API validates error codes against one list covering both A2A and MCP; pairing a
// code with A2AError or McpError is checked by the API when the version is published.
var agenticVirtualAgentErrorCodes = unionErrorCodes(agenticVirtualAgentA2AErrorCodes, agenticVirtualAgentMcpErrorCodes)

func unionErrorCodes(lists ...[]string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, list := range lists {
		for _, code := range list {
			if !seen[code] {
				seen[code] = true
				result = append(result, code)
			}
		}
	}
	return result
}

// SetRegistrar registers the resource.
func SetRegistrar(regInstance registrar.Registrar) {
	regInstance.RegisterResource(ResourceType, ResourceAgenticVirtualAgentVersion())
	regInstance.RegisterExporter(ResourceType, AgenticVirtualAgentVersionExporter())
}

// ResourceAgenticVirtualAgentVersion registers the Terraform resource.
func ResourceAgenticVirtualAgentVersion() *schema.Resource {
	return &schema.Resource{
		Description:   "Genesys Cloud Agentic Virtual Agent Version. Manages a version containing the full agent definition.",
		CreateContext: provider.CreateWithPooledClient(createAgenticVirtualAgentVersion),
		ReadContext:   provider.ReadWithPooledClient(readAgenticVirtualAgentVersion),
		UpdateContext: provider.UpdateWithPooledClient(updateAgenticVirtualAgentVersion),
		DeleteContext: provider.DeleteWithPooledClient(deleteAgenticVirtualAgentVersion),
		CustomizeDiff: customizeAgenticVirtualAgentVersionDiff,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		SchemaVersion: 1,
		Schema: map[string]*schema.Schema{
			"agent_id": {
				Description: "ID of the parent agentic virtual agent.",
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
			},
			"version": {
				Description: "Auto-assigned version number (e.g. '1.0'). Set by the API on creation.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"status": {
				Description: "Current status of the version: Draft, TestReady, or ProductionReady.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			contextRetentionPresenceAttribute: {
				Description: "Internal marker that records whether context_retention_enabled is configured for each tool.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"definition": {
				Description: "The full definition of the virtual agent version.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem:        definitionResource(),
			},
		},
	}
}

func definitionResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"role": {
				Description: "A brief description of the virtual agent's high-level capabilities.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"model": {
				Description:  "The model powering the virtual agent version. Where a new model version is available, Preview can be used to opt in.",
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ValidateFunc: validation.StringInSlice([]string{"Stable", "Preview"}, false),
			},
			"instructions": {
				Description: "List of instructions, rules, or guidelines the virtual agent must always follow.",
				Type:        schema.TypeList,
				Required:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"guardrails": {
				Description: "Custom guardrail rules for the virtual agent.",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem:        guardrailsResource(),
			},
			"tools": {
				Description: "Tools available to the virtual agent.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        toolResource(),
			},
			"types": {
				Description: "Type definitions used by tools for inputs, outputs, and errors.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        typeDefinitionResource(),
			},
			"events": {
				Description: "Event settings for the virtual agent.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        eventSettingsResource(),
			},
			"settings": {
				Description: "Runtime behavior settings for the virtual agent version.",
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Elem:        versionSettingsResource(),
			},
		},
	}
}

func dynamicTurnInstructionsResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"repetition_check": {
				Description: "Checks that add dynamic instructions for the agent when user or agent messages repeat.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        repetitionCheckResource(),
			},
		},
	}
}

func repetitionCheckResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Whether this check looks for repetition in user messages or agent responses.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"User", "Agent"}, false),
			},
			"messages": {
				Description:  "The number of prior messages of the specified type to compare for repetition. Must be at least 1.",
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntAtLeast(1),
			},
			"similarity": {
				Description: "The similarity category compared to the Levenshtein result that triggers this check's instruction. Allowed values: Moderate, VeryStrict.",
				Type:        schema.TypeString,
				Required:    true,
				// NOTE: although the hidden swagger enum lists Loose/Moderate/Strict/VeryStrict, the
				// live API only accepts Moderate and VeryStrict (verified via a 400 validation error:
				// "repetition check similarity must be 'Moderate' or 'VeryStrict'"). Validate against
				// what the API actually accepts so users get a plan-time error instead of a 400.
				ValidateFunc: validation.StringInSlice([]string{"Moderate", "VeryStrict"}, false),
			},
			"instruction": {
				Description: "The instruction added to the virtual agent's turn when message similarity matches the configured category.",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}

func guardrailsResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"custom": {
				Description: "Custom guardrail rules.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"instruction": {
							Description: "Natural language rule describing user behavior to detect and block.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"enabled": {
							Description: "Whether this custom guardrail rule is active.",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     true,
						},
					},
				},
			},
		},
	}
}

func toolResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Tool type discriminator.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"KnowledgeSetting", "KnowledgeBase", "DataAction", "ExternalA2AServer", "MCP"}, false),
			},
			"name": {
				Description: "Name of the tool.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"description": {
				Description: "Description of how this tool works.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"target": {
				Description: "Resource selected for this tool. For MCP tools, id is the MCP integration ID and name is the remote MCP tool name.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Description: "ID of the target resource.",
							Type:        schema.TypeString,
							Required:    true,
						},
						"name": {
							Description: "Name of the target resource. For MCP tools, this is the remote MCP tool name.",
							Type:        schema.TypeString,
							Optional:    true,
							Computed:    true,
						},
						"self_uri": {
							Description: "Self URI of the target resource.",
							Type:        schema.TypeString,
							Computed:    true,
						},
					},
				},
			},
			"input_instructions": {
				Description: "Additional instructions specific to using this tool.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"builtin_input_instructions": {
				Description: "Built-in input instructions for this tool. Built-ins are stored separately from `input_instructions` and merged into them at publish time, at the position given by each built-in's `index`. " +
					"`input_instructions` and `builtin_input_instructions` together may contain at most 10 entries per tool. " +
					"Adding a `ComfortStatement` built-in to any tool disables the version-level `settings.comfort_statement` for the whole virtual agent, so `settings.comfort_statement` cannot be configured at the same time.",
				Type:     schema.TypeList,
				Optional: true,
				Elem:     builtinInputInstructionResource(),
			},
			"output_instructions": {
				Description: "Instructions that apply after successful tool execution.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        outputInstructionResource(),
			},
			// Inputs and input_validation apply to DataAction, MCP, ExternalA2AServer, and Knowledge tools.
			// For Knowledge tools, inputs express a dependency/gating relationship only and
			// must be marked dependency_only = true.
			"context_retention_enabled": {
				Description: "Whether this DataAction or MCP tool's call and result are retained in the virtual agent's conversation context when older turns are pruned to fit the model's context window.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"inputs": {
				Description: "Inputs for this tool. Applies to DataAction, MCP, ExternalA2AServer, and Knowledge tools. For ExternalA2AServer tools, input values are sent to the external agent as A2A message metadata, keyed by target_name; do not use these inputs for credentials or tokens. For Knowledge tools, inputs must be sourced from a prior tool output and marked dependency_only = true; they establish a dependency and are not sent to the knowledge service.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        toolInputResource(),
			},
			"output": {
				Description: "Name of the output type this tool returns. Applies to DataAction, MCP, and ExternalA2AServer tools. For an ExternalA2AServer tool, the structured data returned by the external agent is mapped into this type. For an MCP tool with no declared output schema, this must reference a string alias type.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"errors": {
				Description: "Error types this tool can raise. MCP tools reference McpError types, ExternalA2AServer tools reference A2AError types, and DataAction tools reference DataActionHttpError types.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        toolErrorResource(),
			},
			"input_validation": {
				Description: "Conditions that must be checked before invoking this tool. Applies to DataAction, MCP, ExternalA2AServer, and Knowledge tools.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        inputValidationResource(),
			},
		},
	}
}

func builtinInputInstructionResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Built-in instruction type. `ComfortStatement` makes the virtual agent say a short line describing the action before it calls the tool. Each type may appear at most once per tool.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{builtinInputInstructionTypeComfortStatement}, false),
			},
			"index": {
				Description: "Zero-based position of this built-in in the tool's merged input instruction list (`input_instructions` + `builtin_input_instructions`). " +
					"Must be unique across the tool's built-ins and satisfy `0 <= index < length(input_instructions) + length(builtin_input_instructions)`. " +
					"The provider does not adjust `index` for you: if you remove entries from `input_instructions` without updating `index`, the API rejects the update with a 400 Bad Request.",
				Type:         schema.TypeInt,
				Required:     true,
				ValidateFunc: validation.IntAtLeast(0),
			},
			"default": {
				Description:  "Default instruction text, used when `override` is not set. Maximum 4000 characters.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringLenBetween(1, builtinInstructionMaxLength),
			},
			"override": {
				Description:  "Author-written instruction text that replaces `default` when set. Maximum 4000 characters.",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringLenBetween(1, builtinInstructionMaxLength),
			},
		},
	}
}

func outputInstructionResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Output instruction type discriminator.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"Python", "Structured"}, false),
			},
			"then": {
				Description: "Instruction to follow when the condition is met.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"when": {
				Description: "Condition for when this instruction applies. For Python type: a Python expression string. For Structured type: a JSON-encoded structured condition group.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}
}

func toolInputResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"target_name": {
				Description: "Name of the input field in the tool's input schema.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"type": {
				Description: "Input type name.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"source": {
				Description:  "Source of the input value.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"User", "ToolInput", "ToolOutput", "External"}, false),
			},
			"required": {
				Description: "Whether this input must be supplied.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"fallback_to_user": {
				Description: "Whether the virtual agent should ask the user for this input when not available from the configured source.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"fallback_to_failure": {
				Description: "Whether an unavailable required External input should terminate the session with a 422 error instead of asking the user. Only valid for required External inputs that reference an undisclosed type, and mutually exclusive with fallback_to_user.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"mapping": {
				Description: "Path used to extract this input from a previous tool output. JSON-encoded array. Only valid when source is ToolOutput.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"dependency_only": {
				Description: "Whether this input is used only to establish a dependency/precondition and is not sent to the underlying tool at runtime. Must be true for inputs on Knowledge tools (KnowledgeSetting / KnowledgeBase).",
				Type:        schema.TypeBool,
				Optional:    true,
			},
		},
	}
}

func toolErrorResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description: "Error type name as defined in the types list.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"instruction": {
				Description: "Instruction for how the virtual agent should handle this error.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}
}

func inputValidationResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Validation type discriminator.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"Python", "Structured"}, false),
			},
			"if_condition": {
				Description: "Condition that must evaluate to true before invoking the tool. For Python type: a Python expression. For Structured type: a JSON-encoded structured condition group.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"else_instruction": {
				Description: "Instruction when the validation condition is not met.",
				Type:        schema.TypeString,
				Required:    true,
			},
		},
	}
}

func typeDefinitionResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Type name.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"description": {
				Description: "Additional context about what this type is used for.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"direction": {
				Description:  "Intended direction of use for this type.",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"Input", "Output", "AgentInput", "AgentOutput"}, false),
			},
			"type": {
				Description:  "Type value. Error types are DataActionHttpError for DataAction tools, A2AError for ExternalA2AServer tools, and McpError for MCP tools.",
				Type:         schema.TypeString,
				Optional:     true,
				ValidateFunc: validation.StringInSlice([]string{"string", "integer", "number", "boolean", "null", "object", "array", "DataActionHttpError", "A2AError", "McpError"}, false),
			},
			"user_utterance_substring": {
				Description: "Whether values of this string type must be copied as a contiguous substring from recent user messages.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"undisclosed": {
				Description: "Whether values of this string type are hidden from the virtual agent.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"properties": {
				Description: "Properties of this object type. Applies when type is object.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        propertyDefinitionResource(),
			},
			"items": {
				Description: "Type of items in this array type. Applies when type is array.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"status_codes": {
				Description: "HTTP status codes this error type can handle. Applies when type is DataActionHttpError.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeInt},
			},
			"error_codes": {
				Description: "Error codes this error type can handle, covering both A2A and MCP errors. Applies when type is A2AError or McpError.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem: &schema.Schema{
					Type:         schema.TypeString,
					ValidateFunc: validation.StringInSlice(agenticVirtualAgentErrorCodes, false),
				},
			},
			"default_instruction": {
				Description: "Default instruction for handling this error type. Applies when type is DataActionHttpError, A2AError or McpError.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"enum_values": {
				Description: "Allowed enum values.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func propertyDefinitionResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"name": {
				Description: "Property name.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"type": {
				Description: "Property type name.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"required": {
				Description: "Whether this property must be supplied.",
				Type:        schema.TypeBool,
				Optional:    true,
			},
			"description": {
				Description: "Additional context about what this property means.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"items": {
				Description: "Type of items in this array property. Applies when type is array.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"mapping": {
				Description: "Path used to extract this output property from a tool output. JSON-encoded array.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}
}

func eventSettingsResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"type": {
				Description:  "Event type discriminator.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"Guardrails", "UserExit", "Escalation"}, false),
			},
			"message": {
				Description: "Message the virtual agent should return when this event is handled.",
				Type:        schema.TypeString,
				Optional:    true,
			},
			"violation_threshold": {
				Description: "Number of guardrail violations allowed before the threshold is crossed. Required when type is Guardrails.",
				Type:        schema.TypeInt,
				Optional:    true,
			},
			"violation_threshold_crossed_message": {
				Description: "Message when the guardrail violation threshold is crossed. Required when type is Guardrails.",
				Type:        schema.TypeString,
				Optional:    true,
			},
		},
	}
}

func versionSettingsResource() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"comfort_statement": {
				Description: "Comfort statement settings for tool calls. Cannot be set when any tool has a `ComfortStatement` entry in `builtin_input_instructions`, because a per-tool comfort statement replaces this setting for the whole virtual agent.",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"enabled": {
							Description: "Whether comfort statements are enabled during eligible tool calls.",
							Type:        schema.TypeBool,
							Optional:    true,
						},
					},
				},
			},
			"dynamic_turn_instructions": {
				Description: "Instructions dynamically added to the virtual agent based on conversation state (e.g. repetition checks).",
				Type:        schema.TypeList,
				Optional:    true,
				MaxItems:    1,
				Elem:        dynamicTurnInstructionsResource(),
			},
		},
	}
}

// AgenticVirtualAgentVersionExporter returns the exporter configuration for versions.
func AgenticVirtualAgentVersionExporter() *resourceExporter.ResourceExporter {
	exportCache := newAgenticVirtualAgentVersionExportCache()
	return &resourceExporter.ResourceExporter{
		GetResourcesFunc: provider.GetAllWithPooledClient(getAllAgenticVirtualAgentVersionsWithCache(exportCache)),
		RefAttrs: map[string]*resourceExporter.RefAttrSettings{
			"agent_id": {RefType: "genesyscloud_agentic_virtual_agent"},
		},
		AllowZeroValues: []string{"definition.tools.builtin_input_instructions.index"},
		CustomAttributeResolver: map[string]*resourceExporter.RefAttrCustomResolver{
			"agent_id": {
				ResolverWithClientConfigFunc: resolveAgenticVirtualAgentVersionContextRetentionResolver(exportCache),
			},
			"definition.tools.target.id": {
				ResolveRefTypeFunc: resolveToolTargetRefType,
			},
			"definition.tools": {
				ResolverFunc: resolveAgenticToolTargets,
			},
		},
	}
}
