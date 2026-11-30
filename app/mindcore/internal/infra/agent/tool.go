package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"trpc.group/trpc-go/trpc-agent-go/tool"
)

// ToolSpec describes a plugin tool to expose to the agent loop. It is the
// agent-facing projection of an AgentToolBinding resolved against the Tool
// entity (name/description/parameters).
type ToolSpec struct {
	Name        string         // raw tool name (may contain non-ASCII)
	Description string         // tool description for the model
	Parameters  map[string]any // request_params schema projection (OpenAPI-ish)
	PluginID    int64
	ToolID      int64
}

// WorkflowToolSpec describes a Workflow exposed as an Agent-callable tool.
type WorkflowToolSpec struct {
	WorkflowID  int64
	Name        string
	Description string
	Parameters  map[string]any
}

type workflowTool struct {
	workflowID int64
	call       func(context.Context, int64, string) (string, error)
	decl       *tool.Declaration
}

// NewWorkflowTool wraps a tenant-authorized Workflow as a callable Agent tool.
// The invoker is supplied by the Workflow runtime to keep agent graph-free.
func NewWorkflowTool(spec WorkflowToolSpec, invoke func(context.Context, int64, string) (string, error)) (tool.CallableTool, error) {
	if spec.WorkflowID <= 0 {
		return nil, fmt.Errorf("agent: workflow tool requires workflow_id")
	}
	if invoke == nil {
		return nil, fmt.Errorf("agent: workflow tool invoker is nil")
	}
	inputSchema, _ := schemaFromParameters(spec.Parameters)
	return &workflowTool{
		workflowID: spec.WorkflowID,
		call:       invoke,
		decl: &tool.Declaration{
			Name:        normalizeToolName(spec.Name, spec.WorkflowID),
			Description: spec.Description,
			InputSchema: inputSchema,
		},
	}, nil
}

var _ tool.CallableTool = (*workflowTool)(nil)

func (t *workflowTool) Declaration() *tool.Declaration { return t.decl }

func (t *workflowTool) Call(ctx context.Context, jsonArgs []byte) (any, error) {
	input := "{}"
	if len(jsonArgs) > 0 && strings.TrimSpace(string(jsonArgs)) != "" {
		var value map[string]any
		if err := json.Unmarshal(jsonArgs, &value); err != nil {
			return nil, fmt.Errorf("agent: decode workflow tool args: %w", err)
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("agent: encode workflow tool args: %w", err)
		}
		input = string(encoded)
	}
	output, err := t.call(ctx, t.workflowID, input)
	if err != nil {
		return nil, err
	}
	var decoded any
	if json.Unmarshal([]byte(output), &decoded) == nil {
		return map[string]any{"output": decoded}, nil
	}
	return map[string]any{"output": output}, nil
}

// pluginTool adapts an external.Plugin callable into trpc-agent-go's
// tool.CallableTool. It builds a JSON Schema InputSchema from the plugin's
// request_params and normalizes the name to the charset providers require.
type pluginTool struct {
	spec       ToolSpec
	plugin     external.Plugin
	decl       *tool.Declaration
	paramNames []string // canonical parameter names in declared order
}

// Compile-time check: pluginTool is a CallableTool.
var _ tool.CallableTool = (*pluginTool)(nil)

// toolNamePattern is the charset most providers enforce for function names.
var toolNamePattern = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

// normalizeToolName converts an arbitrary tool name into the
// `^[a-zA-Z0-9_-]+$` charset providers require. Non-conforming characters are
// replaced with underscores and the numeric tool id is appended to guarantee
// uniqueness (avoids collisions when two raw names normalize to the same value).
func normalizeToolName(raw string, toolID int64) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = "tool"
	}
	s = toolNamePattern.ReplaceAllString(s, "_")
	// Trim leading non-alphanumeric (a name must start with [a-zA-Z0-9]).
	s = strings.TrimLeft(s, "_-")
	if s == "" {
		s = "tool"
	}
	return fmt.Sprintf("%s_%d", s, toolID)
}

// schemaFromParameters projects the plugin's request_params (a list of
// parameter descriptors) into a JSON Schema object accepted by trpc-agent-go.
// request_params entries commonly look like:
//
//	[{"name":"city","type":"string","required":true,"description":"..."}, ...]
func schemaFromParameters(params map[string]any) (*tool.Schema, []string) {
	schema := &tool.Schema{
		Type:       "object",
		Properties: map[string]*tool.Schema{},
	}
	var names []string
	arr, _ := params["parameters"].([]any)
	if arr == nil {
		// Some configs put the list directly or use a different key; fall back to
		// treating the whole map as a free-form object.
		return schema, nil
	}
	for _, raw := range arr {
		m, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		if name == "" {
			continue
		}
		prop := &tool.Schema{
			Type:        jsonSchemaType(m["type"]),
			Description: stringField(m, "description"),
		}
		schema.Properties[name] = prop
		if req, _ := m["required"].(bool); req {
			schema.Required = append(schema.Required, name)
		}
		names = append(names, name)
	}
	return schema, names
}

func jsonSchemaType(t any) string {
	s, _ := t.(string)
	switch strings.ToLower(s) {
	case "integer", "int":
		return "integer"
	case "number", "float":
		return "number"
	case "boolean", "bool":
		return "boolean"
	case "array":
		return "array"
	case "object":
		return "object"
	default:
		return "string"
	}
}

func stringField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// NewPluginTool wraps a plugin callable as a trpc-agent-go CallableTool.
// The returned tool delegates Call() to external.Plugin.Invoke, forwarding the
// model-produced arguments as the params map.
func NewPluginTool(spec ToolSpec, plugin external.Plugin) (tool.CallableTool, error) {
	if plugin == nil {
		return nil, fmt.Errorf("agent: plugin provider is nil for tool %s", spec.Name)
	}
	inputSchema, paramNames := schemaFromParameters(spec.Parameters)
	return &pluginTool{
		spec:       spec,
		plugin:     plugin,
		paramNames: paramNames,
		decl: &tool.Declaration{
			Name:        normalizeToolName(spec.Name, spec.ToolID),
			Description: spec.Description,
			InputSchema: inputSchema,
		},
	}, nil
}

// Declaration satisfies tool.Tool.
func (t *pluginTool) Declaration() *tool.Declaration { return t.decl }

// Call satisfies tool.CallableTool. It decodes the model's JSON arguments,
// maps them onto the plugin's parameter names, and invokes the plugin.
func (t *pluginTool) Call(ctx context.Context, jsonArgs []byte) (any, error) {
	params := map[string]string{}
	if len(jsonArgs) > 0 {
		var raw map[string]any
		if err := json.Unmarshal(jsonArgs, &raw); err != nil {
			return nil, fmt.Errorf("agent: decode tool args: %w", err)
		}
		for k, v := range raw {
			params[k] = fmt.Sprint(v)
		}
	}
	result, err := t.plugin.Invoke(ctx, t.spec.PluginID, t.spec.ToolID, params)
	if err != nil {
		return nil, err
	}
	// Return a structured object so the model receives a stable shape.
	return map[string]any{"result": result}, nil
}
