package workflow

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

func TestStreamReaderRealTimePushBeforeComplete(t *testing.T) {
	reader := NewStreamReader(true)

	type recvResult struct {
		ev  *StreamEvent
		err error
	}
	gotCh := make(chan recvResult, 4)

	go func() {
		for {
			ev, err := reader.Recv()
			gotCh <- recvResult{ev: ev, err: err}
			if err != nil {
				return
			}
		}
	}()

	reader.Push(&StreamEvent{Type: StreamEventMessage, Content: "hello "})
	select {
	case res := <-gotCh:
		if res.err != nil {
			t.Fatalf("unexpected error on first event: %v", res.err)
		}
		if res.ev == nil || res.ev.Content != "hello " {
			t.Fatalf("unexpected first event: %+v", res.ev)
		}
	case <-time.After(time.Second):
		t.Fatal("Recv blocked until complete() instead of returning pushed event in real time")
	}

	reader.Push(&StreamEvent{Type: StreamEventMessage, Content: "world"})
	select {
	case res := <-gotCh:
		if res.err != nil {
			t.Fatalf("unexpected error on second event: %v", res.err)
		}
		if res.ev == nil || res.ev.Content != "world" {
			t.Fatalf("unexpected second event: %+v", res.ev)
		}
	case <-time.After(time.Second):
		t.Fatal("Recv did not wake for second pushed event before complete()")
	}

	reader.complete("", nil)
	select {
	case res := <-gotCh:
		if !errors.Is(res.err, io.EOF) {
			t.Fatalf("expected io.EOF after complete, got %v", res.err)
		}
	case <-time.After(time.Second):
		t.Fatal("Recv did not return io.EOF after complete()")
	}

	if got := reader.FullContent(); got != "hello world" {
		t.Fatalf("FullContent() = %q, want %q", got, "hello world")
	}
}

func TestStreamReaderRespectsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := NewStreamReaderWithContext(ctx, true)

	errCh := make(chan error, 1)
	go func() {
		_, err := reader.Recv()
		errCh <- err
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Recv did not exit promptly after context cancellation")
	}
}

type testRecorder struct {
	mu               sync.Mutex
	events           []RunEventRecord
	completed        bool
	completeCtxErr   error
	completeHasDeadl bool
	completeCtxVal   any
	completeStatus   int32
}

type testCtxKey struct{}

func (r *testRecorder) BeginExecution(context.Context, int64, int32, string, int64) (int64, error) {
	return 1001, nil
}

func (r *testRecorder) RecordNode(context.Context, int64, NodeRecord) error {
	return nil
}

func (r *testRecorder) RecordEvent(_ context.Context, _ int64, rec RunEventRecord) error {
	r.mu.Lock()
	r.events = append(r.events, rec)
	r.mu.Unlock()
	return nil
}

func (r *testRecorder) CompleteExecution(ctx context.Context, _ int64, status int32, _ string, _ int64, _ string) error {
	r.mu.Lock()
	r.completed = true
	r.completeCtxErr = ctx.Err()
	_, r.completeHasDeadl = ctx.Deadline()
	r.completeCtxVal = ctx.Value(testCtxKey{})
	r.completeStatus = status
	r.mu.Unlock()
	return nil
}

func TestEngineCompleteExecutionWithoutCancel(t *testing.T) {
	rec := &testRecorder{}
	eng := NewEngine(&external.Providers{}, rec, nil)

	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), testCtxKey{}, "tenant-42"))
	cancel()

	eng.completeExecution(ctx, 1001, 4, "", 12, context.Canceled.Error())

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if !rec.completed {
		t.Fatal("expected CompleteExecution to be called")
	}
	if rec.completeCtxErr != nil {
		t.Fatalf("expected non-canceled context in CompleteExecution, got %v", rec.completeCtxErr)
	}
	if !rec.completeHasDeadl {
		t.Fatal("expected timeout deadline on CompleteExecution context")
	}
	if rec.completeCtxVal != "tenant-42" {
		t.Fatalf("expected context value to be preserved, got %v", rec.completeCtxVal)
	}
	if rec.completeStatus != 4 {
		t.Fatalf("expected status 4, got %d", rec.completeStatus)
	}
}

func TestParallelEmitNoDataRace(t *testing.T) {
	rec := &testRecorder{}
	eng := NewEngine(&external.Providers{}, rec, nil)
	stream := NewStreamReader(true)

	// Run a minimal valid workflow with parallel nodes emitting concurrently via StreamReader & Engine recorder.
	const parallelDef = `{
		"nodes": [
			{
				"id": "start",
				"component": "start",
				"template": {"variables": [{"name": "text", "type": "string"}]},
				"bindings": {"inputs": {}, "segments": {}},
				"outputs": [{"id": "output:text", "display_name": "text", "data_type": "string"}]
			},
			{
				"id": "a",
				"component": "text_processor",
				"template": {"operation": "template", "template": "A:{{text}}"},
				"bindings": {
					"inputs": {},
					"segments": {
						"template": [
							{"kind": "text", "text": "A:"},
							{"kind": "reference", "reference": {"source_node_id": "start", "source_port_id": "output:text", "display_name": "text", "data_type": "string"}}
						]
					}
				},
				"outputs": [{"id": "output:result", "display_name": "a_out", "data_type": "string"}]
			},
			{
				"id": "b",
				"component": "text_processor",
				"template": {"operation": "template", "template": "B:{{text}}"},
				"bindings": {
					"inputs": {},
					"segments": {
						"template": [
							{"kind": "text", "text": "B:"},
							{"kind": "reference", "reference": {"source_node_id": "start", "source_port_id": "output:text", "display_name": "text", "data_type": "string"}}
						]
					}
				},
				"outputs": [{"id": "output:result", "display_name": "b_out", "data_type": "string"}]
			},
			{
				"id": "join",
				"component": "text_processor",
				"template": {"operation": "template", "template": "{{a_out}}-{{b_out}}"},
				"bindings": {
					"inputs": {},
					"segments": {
						"template": [
							{"kind": "reference", "reference": {"source_node_id": "a", "source_port_id": "output:result", "display_name": "a_out", "data_type": "string"}},
							{"kind": "text", "text": "-"},
							{"kind": "reference", "reference": {"source_node_id": "b", "source_port_id": "output:result", "display_name": "b_out", "data_type": "string"}}
						]
					}
				},
				"outputs": [{"id": "output:result", "display_name": "joined", "data_type": "string"}]
			},
			{
				"id": "end",
				"component": "end",
				"template": {"output_variable": "result"},
				"bindings": {
					"inputs": {
						"output_variable": [
							{"source_node_id": "join", "source_port_id": "output:result", "display_name": "joined", "data_type": "string"}
						]
					},
					"segments": {}
				},
				"outputs": [{"id": "output:result", "display_name": "result", "data_type": "string"}]
			}
		],
		"edges": [
			{"source": "start", "target": "a", "kind": "control"},
			{"source": "start", "target": "b", "kind": "control"},
			{"source": "a", "target": "join", "kind": "control"},
			{"source": "b", "target": "join", "kind": "control"},
			{"source": "join", "target": "end", "kind": "control"}
		]
	}`

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			_, err := stream.Recv()
			if err != nil {
				return
			}
		}
	}()

	_, output, err := eng.run(context.Background(), RunParams{
		WorkflowID: 1,
		Definition: parallelDef,
		InputJSON:  `{"text":"hi"}`,
		Mode:       1,
	}, 1001, stream)
	stream.complete(output, err)
	wg.Wait()

	if err != nil {
		t.Fatalf("parallel workflow run failed: %v", err)
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	seen := make(map[int64]bool, len(rec.events))
	for _, ev := range rec.events {
		if seen[ev.SequenceNum] {
			t.Fatalf("duplicate event sequence number detected: %d", ev.SequenceNum)
		}
		seen[ev.SequenceNum] = true
	}
}

type mutableSubWorkflowResolver struct {
	mu   sync.RWMutex
	defs map[int64]string
}

func (m *mutableSubWorkflowResolver) RunSubWorkflow(context.Context, int64, string) (string, error) {
	return "{}", nil
}

func (m *mutableSubWorkflowResolver) ResolveSubWorkflowDefinition(_ context.Context, workflowID int64) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	def, ok := m.defs[workflowID]
	if !ok {
		return "", errors.New("not found")
	}
	return def, nil
}

func TestCompileCacheInvalidatesWhenSubWorkflowChanges(t *testing.T) {
	const rootDef = `{
		"nodes": [
			{
				"id": "start",
				"component": "start",
				"template": {"variables": [{"name": "x", "type": "string"}]},
				"bindings": {"inputs": {}, "segments": {}},
				"outputs": [{"id": "output:x", "display_name": "x", "data_type": "string"}]
			},
			{
				"id": "sub",
				"component": "sub_workflow",
				"template": {"workflow_id": 200, "input_variables": {"in": "x"}},
				"bindings": {
					"inputs": {
						"input_variables.in": [
							{"source_node_id": "start", "source_port_id": "output:x", "display_name": "x", "data_type": "string"}
						]
					},
					"segments": {}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			},
			{
				"id": "end",
				"component": "end",
				"template": {"output_variable": "res"},
				"bindings": {
					"inputs": {
						"output_variable": [
							{"source_node_id": "sub", "source_port_id": "output:res", "display_name": "res", "data_type": "string"}
						]
					},
					"segments": {}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			}
		],
		"edges": [
			{"source": "start", "target": "sub", "kind": "control"},
			{"source": "sub", "target": "end", "kind": "control"}
		]
	}`
	const childV1 = `{
		"nodes": [
			{
				"id": "start",
				"component": "start",
				"template": {"variables": [{"name": "in", "type": "string"}]},
				"bindings": {"inputs": {}, "segments": {}},
				"outputs": [{"id": "output:in", "display_name": "in", "data_type": "string"}]
			},
			{
				"id": "tpl",
				"component": "text_processor",
				"template": {"operation": "template", "template": "v1:{{in}}"},
				"bindings": {
					"inputs": {},
					"segments": {
						"template": [
							{"kind": "text", "text": "v1:"},
							{"kind": "reference", "reference": {"source_node_id": "start", "source_port_id": "output:in", "display_name": "in", "data_type": "string"}}
						]
					}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			},
			{
				"id": "end",
				"component": "end",
				"template": {"output_variable": "res"},
				"bindings": {
					"inputs": {
						"output_variable": [
							{"source_node_id": "tpl", "source_port_id": "output:res", "display_name": "res", "data_type": "string"}
						]
					},
					"segments": {}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			}
		],
		"edges": [
			{"source": "start", "target": "tpl", "kind": "control"},
			{"source": "tpl", "target": "end", "kind": "control"}
		]
	}`
	const childV2 = `{
		"nodes": [
			{
				"id": "start",
				"component": "start",
				"template": {"variables": [{"name": "in", "type": "string"}]},
				"bindings": {"inputs": {}, "segments": {}},
				"outputs": [{"id": "output:in", "display_name": "in", "data_type": "string"}]
			},
			{
				"id": "tpl",
				"component": "text_processor",
				"template": {"operation": "template", "template": "v2:{{in}}"},
				"bindings": {
					"inputs": {},
					"segments": {
						"template": [
							{"kind": "text", "text": "v2:"},
							{"kind": "reference", "reference": {"source_node_id": "start", "source_port_id": "output:in", "display_name": "in", "data_type": "string"}}
						]
					}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			},
			{
				"id": "end",
				"component": "end",
				"template": {"output_variable": "res"},
				"bindings": {
					"inputs": {
						"output_variable": [
							{"source_node_id": "tpl", "source_port_id": "output:res", "display_name": "res", "data_type": "string"}
						]
					},
					"segments": {}
				},
				"outputs": [{"id": "output:res", "display_name": "res", "data_type": "string"}]
			}
		],
		"edges": [
			{"source": "start", "target": "tpl", "kind": "control"},
			{"source": "tpl", "target": "end", "kind": "control"}
		]
	}`

	resolver := &mutableSubWorkflowResolver{defs: map[int64]string{200: childV1}}
	eng := NewEngine(&external.Providers{SubWorkflow: resolver}, nil, nil)

	rt1, err := eng.CompileGraphAgentForWorkflow(context.Background(), 100, rootDef)
	if err != nil {
		t.Fatalf("first compile failed: %v", err)
	}
	rt1Cached, err := eng.CompileGraphAgentForWorkflow(context.Background(), 100, rootDef)
	if err != nil {
		t.Fatalf("second compile failed: %v", err)
	}
	if rt1 != rt1Cached {
		t.Fatal("expected identical compiled runtime from cache when sub-workflow is unchanged")
	}

	// Modify child workflow definition without touching rootDef.
	resolver.mu.Lock()
	resolver.defs[200] = childV2
	resolver.mu.Unlock()

	rt2, err := eng.CompileGraphAgentForWorkflow(context.Background(), 100, rootDef)
	if err != nil {
		t.Fatalf("compile after child update failed: %v", err)
	}
	if rt2 == rt1 {
		t.Fatal("expected cache miss and recompile after referenced sub-workflow changed")
	}
	if rt2.definitionHash == rt1.definitionHash {
		t.Fatalf("expected definitionHash to change after sub-workflow update, both were %s", rt1.definitionHash)
	}
}
