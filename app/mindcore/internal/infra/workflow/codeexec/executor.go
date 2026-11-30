package codeexec

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"trpc.group/trpc-go/trpc-agent-go/artifact"
	"trpc.group/trpc-go/trpc-agent-go/codeexecutor"
)

const (
	inputsPath      = "work/inputs.json"
	resultPath      = "out/result.json"
	artifactPattern = "out/artifacts/**"

	maxResultBytes   = int64(1 << 20)
	maxInputBytes    = int64(1 << 20)
	maxCodeBytes     = int64(1 << 20)
	maxArtifactFiles = 20
	maxArtifactBytes = int64(10 << 20)
	maxArtifactsSize = int64(50 << 20)
	maxLogBytes      = 64 << 10
	maxOutputBufSize = 256 << 10
)

// Executor adapts the trpc-agent-go workspace runtime to the Workflow Code
// node's structured input/output contract.
type Executor interface {
	Execute(context.Context, Request) (*Result, error)
}

type Request struct {
	ExecutionID string
	NodeID      string
	Language    string
	Code        string
	Inputs      map[string]any
	OutputNames []string
	Timeout     time.Duration
	Session     artifact.SessionInfo
}

type Result struct {
	Outputs   map[string]any
	Artifacts []codeexecutor.FileRef
	Stdout    string
	Stderr    string
	ExitCode  int
	Duration  time.Duration
	TimedOut  bool
}

type executor struct {
	code     codeexecutor.CodeExecutor
	artifact artifact.Service
}

func New(code codeexecutor.CodeExecutor, artifactService artifact.Service) Executor {
	return &executor{code: code, artifact: artifactService}
}

func (e *executor) Execute(ctx context.Context, req Request) (*Result, error) {
	if e == nil || e.code == nil {
		return nil, fmt.Errorf("workflow CodeExecutor is disabled")
	}
	provider, ok := e.code.(codeexecutor.EngineProvider)
	if !ok {
		return nil, fmt.Errorf("workflow CodeExecutor does not expose a workspace engine")
	}
	engine := provider.Engine()
	if engine == nil || engine.Manager() == nil || engine.FS() == nil || engine.Runner() == nil {
		return nil, fmt.Errorf("workflow CodeExecutor workspace engine is incomplete")
	}
	if strings.TrimSpace(req.ExecutionID) == "" {
		return nil, fmt.Errorf("workflow code execution_id is required")
	}
	if int64(len(req.Code)) > maxCodeBytes {
		return nil, fmt.Errorf("workflow code exceeds %d bytes", maxCodeBytes)
	}
	if req.Timeout <= 0 {
		req.Timeout = 30 * time.Second
	}

	ws, err := engine.Manager().CreateWorkspace(ctx, safeComponent(req.ExecutionID), codeexecutor.WorkspacePolicy{
		Isolated:     true,
		MaxDiskBytes: maxArtifactsSize + maxResultBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("create workflow code workspace: %w", err)
	}
	defer func() {
		_ = engine.Manager().Cleanup(context.WithoutCancel(ctx), ws)
	}()

	inputJSON, err := json.Marshal(req.Inputs)
	if err != nil {
		return nil, fmt.Errorf("encode workflow code inputs: %w", err)
	}
	if int64(len(inputJSON)) > maxInputBytes {
		return nil, fmt.Errorf("workflow code inputs exceed %d bytes", maxInputBytes)
	}
	sourceFile, sourceMode, command, args, err := codeexecutor.BuildBlockSpec(0, codeexecutor.CodeBlock{
		Code:     req.Code,
		Language: req.Language,
	})
	if err != nil {
		return nil, err
	}
	sourcePath := path.Join(codeexecutor.InlineSourceDir, sourceFile)
	args = append(args, sourcePath)
	if err := engine.FS().PutFiles(ctx, ws, []codeexecutor.PutFile{
		{Path: inputsPath, Content: inputJSON, Mode: 0o600},
		{Path: sourcePath, Content: []byte(req.Code), Mode: sourceMode},
	}); err != nil {
		return nil, fmt.Errorf("stage workflow code files: %w", err)
	}

	run, err := engine.Runner().RunProgram(ctx, ws, codeexecutor.RunProgramSpec{
		Cmd:      command,
		Args:     args,
		CleanEnv: true,
		Timeout:  req.Timeout,
		Limits: codeexecutor.ResourceLimits{
			CPUPercent: 100,
			MemoryMB:   256,
			MaxPIDs:    32,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("run workflow code: %w", err)
	}
	stdoutBuf := newLimitedBuffer(maxOutputBufSize)
	stderrBuf := newLimitedBuffer(maxOutputBufSize)
	_, _ = io.WriteString(stdoutBuf, run.Stdout)
	_, _ = io.WriteString(stderrBuf, run.Stderr)
	result := &Result{
		Stdout:   truncateLog(stdoutBuf.String()),
		Stderr:   truncateLog(stderrBuf.String()),
		ExitCode: run.ExitCode,
		Duration: run.Duration,
		TimedOut: run.TimedOut,
	}
	if run.TimedOut {
		return result, fmt.Errorf("workflow code timed out after %s", req.Timeout)
	}
	if run.ExitCode != 0 {
		return result, fmt.Errorf("workflow code exited with status %d", run.ExitCode)
	}

	resultManifest, err := engine.FS().CollectOutputs(ctx, ws, codeexecutor.OutputSpec{
		Globs:         []string{resultPath},
		MaxFiles:      1,
		MaxFileBytes:  maxResultBytes,
		MaxTotalBytes: maxResultBytes,
		Inline:        true,
	})
	if err != nil {
		return result, fmt.Errorf("collect workflow code result: %w", err)
	}
	if len(resultManifest.Files) != 1 {
		return result, fmt.Errorf("workflow code must create %s", resultPath)
	}
	resultFile := resultManifest.Files[0]
	if resultFile.Truncated || resultManifest.LimitsHit {
		return result, fmt.Errorf("workflow code result exceeds %d bytes", maxResultBytes)
	}
	outputs, err := decodeOutputs(resultFile.Content)
	if err != nil {
		return result, fmt.Errorf("decode workflow code result: %w", err)
	}
	if err := validateOutputNames(outputs, req.OutputNames); err != nil {
		return result, err
	}
	result.Outputs = outputs

	artifactCtx := ctx
	saveArtifacts := e.artifact != nil
	if saveArtifacts {
		artifactCtx = codeexecutor.WithArtifactService(artifactCtx, e.artifact)
		artifactCtx = codeexecutor.WithArtifactSession(artifactCtx, req.Session)
	}
	artifactManifest, err := engine.FS().CollectOutputs(artifactCtx, ws, codeexecutor.OutputSpec{
		Globs:         []string{artifactPattern},
		MaxFiles:      maxArtifactFiles,
		MaxFileBytes:  maxArtifactBytes,
		MaxTotalBytes: maxArtifactsSize,
		Save:          saveArtifacts,
		NameTemplate:  artifactNamePrefix(req),
	})
	if err != nil && !errors.Is(err, codeexecutor.ErrPartialOutputCommit) {
		return result, fmt.Errorf("collect workflow code artifacts: %w", err)
	}
	if artifactManifest.LimitsHit {
		return result, fmt.Errorf("workflow code artifacts exceed configured limits")
	}
	result.Artifacts = artifactManifest.Files
	return result, nil
}

type resultEnvelope struct {
	Outputs map[string]any `json:"outputs"`
}

func decodeOutputs(content string) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(content))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	var envelope resultEnvelope
	if err := decoder.Decode(&envelope); err != nil {
		return nil, err
	}
	if err := ensureJSONEOF(decoder); err != nil {
		return nil, err
	}
	if envelope.Outputs == nil {
		return nil, fmt.Errorf("result envelope requires an outputs object")
	}
	return envelope.Outputs, nil
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var trailing any
	err := decoder.Decode(&trailing)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return fmt.Errorf("result contains multiple JSON values")
	}
	return err
}

func validateOutputNames(outputs map[string]any, expected []string) error {
	if len(expected) == 0 {
		return nil
	}
	allowed := make(map[string]struct{}, len(expected))
	for _, name := range expected {
		name = strings.TrimSpace(name)
		if name != "" {
			if _, exists := allowed[name]; exists {
				return fmt.Errorf("workflow code output %q is declared more than once", name)
			}
			allowed[name] = struct{}{}
		}
	}
	for name := range allowed {
		if _, ok := outputs[name]; !ok {
			return fmt.Errorf("workflow code result missing declared output %q", name)
		}
	}
	for name := range outputs {
		if _, ok := allowed[name]; !ok {
			return fmt.Errorf("workflow code result contains undeclared output %q", name)
		}
	}
	return nil
}

func artifactNamePrefix(req Request) string {
	return path.Join(
		"workflow",
		safeComponent(req.ExecutionID),
		safeComponent(req.NodeID),
	) + "/"
}

func safeComponent(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '-',
			r == '_',
			r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	safe := strings.Trim(b.String(), ".")
	if safe == "" {
		return "unknown"
	}
	return safe
}

// limitedBuffer 带大小上限的流式内存缓冲，防止恶意脚本无限打印撑爆内存。
type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated int64
}

func newLimitedBuffer(limit int) *limitedBuffer {
	if limit <= 0 {
		limit = maxOutputBufSize
	}
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	remaining := b.limit - b.buf.Len()
	if remaining > 0 {
		if len(p) <= remaining {
			_, _ = b.buf.Write(p)
			return len(p), nil
		}
		_, _ = b.buf.Write(p[:remaining])
		b.truncated += int64(len(p) - remaining)
		return len(p), nil
	}
	b.truncated += int64(len(p))
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	if b.truncated <= 0 {
		return b.buf.String()
	}
	return b.buf.String() + "\n...[truncated " + strconv.FormatInt(b.truncated, 10) + " bytes]"
}

func truncateLog(log string) string {
	if len(log) <= maxLogBytes {
		return log
	}
	return log[:maxLogBytes] + "\n...[truncated " + strconv.Itoa(len(log)-maxLogBytes) + " bytes]"
}
