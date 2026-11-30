package workflow

import (
	"context"
	"io"
	"sync"
)

// StreamEventType constants for workflow streaming.
const (
	StreamEventMessage = "message"
	StreamEventNode    = "node"
	StreamEventError   = "error"
	StreamEventDone    = "done"
)

// StreamEvent represents a stream event from workflow execution.
type StreamEvent struct {
	Type    string
	Content string
	NodeID  string
}

// StreamReader consumes workflow execution stream events.
type StreamReader struct {
	mu          sync.Mutex
	events      []*StreamEvent
	pos         int
	content     string
	finalOutput string
	finalErr    error
	closed      bool
	done        chan struct{}
}

// NewStreamReader creates a stream reader (async mode waits on done).
func NewStreamReader(async bool) *StreamReader {
	r := &StreamReader{}
	if async {
		r.done = make(chan struct{})
	}
	return r
}

// Push appends an event and accumulates message content.
func (r *StreamReader) Push(ev *StreamEvent) {
	if ev == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, ev)
	if ev.Type == StreamEventMessage {
		r.content += ev.Content
	}
}

// Recv receives the next stream event.
func (r *StreamReader) Recv() (*StreamEvent, error) {
	for {
		r.mu.Lock()
		if r.pos < len(r.events) {
			ev := r.events[r.pos]
			r.pos++
			r.mu.Unlock()
			return ev, nil
		}
		closed := r.closed
		finalErr := r.finalErr
		r.mu.Unlock()

		if closed {
			if finalErr != nil && finalErr != io.EOF {
				return nil, finalErr
			}
			return nil, io.EOF
		}

		if r.done == nil {
			return nil, io.EOF
		}

		select {
		case <-r.done:
			continue
		}
	}
}

// Close closes the stream reader.
func (r *StreamReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	return nil
}

// Finalize marks the stream as finalized and returns the execution result.
func (r *StreamReader) Finalize(ctx context.Context, err error) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	if err != nil {
		r.finalErr = err
	}
	out := r.finalOutput
	if out == "" {
		out = r.content
	}
	return out, err
}

// FullContent returns accumulated message content.
func (r *StreamReader) FullContent() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.finalOutput != "" {
		return r.finalOutput
	}
	return r.content
}

// complete is called by the engine when async execution finishes.
func (r *StreamReader) complete(output string, err error) {
	r.mu.Lock()
	r.finalOutput = output
	r.finalErr = err
	if err == nil {
		r.finalErr = io.EOF
	}
	r.closed = true
	r.mu.Unlock()
	if r.done != nil {
		close(r.done)
	}
}
