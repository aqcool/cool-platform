package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/codeexec"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/aqcool/cool-platform/pkg/authn"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
)

// CodeExecutor delegates Workflow code execution to trpc-agent-go.
type CodeExecutor struct{}

func (CodeExecutor) ExecuteTyped(ctx context.Context, node *graph.Node, invocation TypedInvocation, deps *Deps) (*TypedExecutionResult, error) {
	inputs, err := workflowCodeTypedInputs(node, invocation)
	if err != nil {
		return nil, err
	}
	runID := strconv.FormatInt(invocation.Runtime.ExecutionID, 10)
	if invocation.Runtime.ExecutionID == 0 {
		runID = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	response, err := runWorkflowCode(ctx, node, inputs, runID, invocation.Runtime.SessionID, deps)
	if err != nil {
		return nil, err
	}
	outputNames := workflowCodeOutputNames(node)
	if len(outputNames) != len(invocation.OutputPorts) {
		return nil, fmt.Errorf("code node %s declares %d output names but %d output ports", node.ID, len(outputNames), len(invocation.OutputPorts))
	}
	portValues := make(map[string]any, len(outputNames))
	for index, name := range outputNames {
		value, exists := response.Outputs[name]
		if !exists {
			return nil, fmt.Errorf("code node %s did not produce declared output %q", node.ID, name)
		}
		portValues[invocation.OutputPorts[index].ID] = value
	}
	return &TypedExecutionResult{Result: &Result{}, PortValues: portValues}, nil
}

func runWorkflowCode(ctx context.Context, node *graph.Node, inputs map[string]any, runID, sessionID string, deps *Deps) (*codeexec.Result, error) {
	language := workflowruntime.DataString(node.Data, "language")
	if language == "" {
		language = "python"
	}
	code := workflowruntime.DataString(node.Data, "code")
	if code == "" {
		return nil, fmt.Errorf("code node %s missing code", node.ID)
	}
	if deps == nil || deps.Providers == nil || deps.Providers.CodeExecutor == nil {
		return nil, fmt.Errorf("code node %s: CodeExecutor provider not configured", node.ID)
	}
	outputNames := workflowCodeOutputNames(node)
	if len(outputNames) == 0 {
		return nil, fmt.Errorf("code node %s: output_variables must declare at least one output", node.ID)
	}
	timeout := 30 * time.Second
	if configured := intFromData(node.Data, "timeout"); configured > 0 {
		timeout = time.Duration(configured) * time.Second
	}
	executionID := "workflow-" + runID + "-" + node.ID
	if metadata, ok := workflowruntime.CallMetadataFromContext(ctx); ok && metadata.IdempotencyKey != "" {
		// The logical graph task identity is stable across framework retries and
		// distinct across Loop supersteps. Reusing it prevents retry workspaces
		// and artifact paths from being mistaken for a new execution.
		executionID = "workflow-" + metadata.IdempotencyKey
	}
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.TenantID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	if sessionID == "" {
		sessionID = "workflow-" + runID
	}
	response, err := deps.Providers.CodeExecutor.Execute(ctx, codeexec.Request{
		ExecutionID: executionID,
		NodeID:      node.ID,
		Language:    language,
		Code:        code,
		Inputs:      inputs,
		OutputNames: outputNames,
		Timeout:     timeout,
		Session: artifact.SessionInfo{
			AppName:   fmt.Sprintf("mindcore:%d", claims.TenantID),
			UserID:    strconv.FormatInt(claims.UserID, 10),
			SessionID: sessionID,
		},
	})
	emitCodeTrace(deps, node.ID, language, response)
	if err == nil && deps.Stream != nil && response != nil {
		for _, file := range response.Artifacts {
			if file.SavedAs == "" {
				continue
			}
			payload, _ := json.Marshal(map[string]any{"name": file.SavedAs, "version": file.Version, "ref": fmt.Sprintf("artifact://%s@%d", file.SavedAs, file.Version), "session_id": sessionID})
			deps.Stream("artifact.created", string(payload), node.ID)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("code node %s: %w", node.ID, err)
	}
	return response, nil
}

func workflowCodeOutputNames(node *graph.Node) []string {
	raw, ok := node.Data["output_variables"].([]any)
	if !ok {
		if names, ok := node.Data["output_variables"].([]string); ok {
			return names
		}
		return nil
	}
	names := make([]string, 0, len(raw))
	for _, item := range raw {
		if name := strings.TrimSpace(fmt.Sprint(item)); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func workflowCodeTypedInputs(node *graph.Node, invocation TypedInvocation) (map[string]any, error) {
	inputs := map[string]any{}
	mapping, ok := node.Data["input_variables"].(map[string]any)
	if !ok {
		if node.Data["input_variables"] == nil {
			return inputs, nil
		}
		return nil, fmt.Errorf("code node %s input_variables must be an object", node.ID)
	}
	for target := range mapping {
		field := "input_variables." + target
		input, err := typedSingleInput(invocation, field)
		if err != nil {
			return nil, fmt.Errorf("code node %s input %s: %w", node.ID, target, err)
		}
		inputs[target] = input.Value
	}
	return inputs, nil
}

func emitCodeTrace(deps *Deps, nodeID, language string, result *codeexec.Result) {
	if deps == nil || deps.Stream == nil || result == nil {
		return
	}
	metadata, _ := json.Marshal(map[string]any{
		"language":      language,
		"exit_code":     result.ExitCode,
		"duration_ms":   result.Duration.Milliseconds(),
		"timed_out":     result.TimedOut,
		"artifact_refs": result.Artifacts,
	})
	deps.Stream("code_execution", string(metadata), nodeID)
	if stdout := strings.TrimSpace(result.Stdout); stdout != "" {
		deps.Stream("code_stdout", stdout, nodeID)
	}
	if stderr := strings.TrimSpace(result.Stderr); stderr != "" {
		deps.Stream("code_stderr", stderr, nodeID)
	}
}
