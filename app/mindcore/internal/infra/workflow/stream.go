package workflow

import (
	"context"
	"io"
	"strings"
	"sync"
)

// StreamEventType constants for workflow streaming.
const (
	StreamEventMessage     = "message"
	StreamEventNode        = "node"
	StreamEventError       = "error"
	StreamEventDone        = "done"
	StreamEventInterrupted = "interrupted"
)

// StreamEvent represents a stream event from workflow execution.
type StreamEvent struct {
	Type    string
	Content string
	NodeID  string
	Data    map[string]any
}

// StreamReader consumes workflow execution stream events.
type StreamReader struct {
	mu          sync.Mutex
	events      []*StreamEvent
	pos         int
	content     strings.Builder
	finalOutput string
	finalErr    error
	closed      bool
	ctx         context.Context
	notify      chan struct{}
	done        chan struct{}
	doneOnce    sync.Once
}

// NewStreamReader creates a stream reader (async mode wakes Recv on Push/complete).
func NewStreamReader(async bool) *StreamReader {
	return NewStreamReaderWithContext(context.Background(), async)
}

// NewStreamReaderWithContext creates a stream reader bound to ctx so Recv exits
// immediately when the caller/client disconnects.
func NewStreamReaderWithContext(ctx context.Context, async bool) *StreamReader {
	if ctx == nil {
		ctx = context.Background()
	}
	r := &StreamReader{ctx: ctx}
	if async {
		r.notify = make(chan struct{}, 1)
		r.done = make(chan struct{})
	}
	return r
}

func (r *StreamReader) signal() {
	if r.notify == nil {
		return
	}
	select {
	case r.notify <- struct{}{}:
	default:
	}
}

// Push appends an event, accumulates message content, and wakes any waiting Recv.
func (r *StreamReader) Push(ev *StreamEvent) {
	if ev == nil {
		return
	}
	r.mu.Lock()
	r.events = append(r.events, ev)
	if ev.Type == StreamEventMessage {
		r.content.WriteString(ev.Content)
	}
	r.mu.Unlock()
	r.signal()
}

// Recv receives the next stream event using the reader's bound context.
func (r *StreamReader) Recv() (*StreamEvent, error) {
	return r.RecvContext(r.ctx)
}

// RecvContext receives the next stream event in real time and unblocks
// immediately when ctx is canceled.
func (r *StreamReader) RecvContext(ctx context.Context) (*StreamEvent, error) {
	if ctx == nil {
		ctx = r.ctx
	}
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

		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			select {
			case <-r.notify:
				continue
			case <-r.done:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		select {
		case <-r.notify:
			continue
		case <-r.done:
			continue
		}
	}
}

// Close closes the stream reader.
func (r *StreamReader) Close() error {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.signal()
	return nil
}

// Finalize marks the stream as finalized and returns the execution result.
func (r *StreamReader) Finalize(ctx context.Context, err error) (string, error) {
	r.mu.Lock()
	r.closed = true
	if err != nil {
		r.finalErr = err
	}
	out := r.finalOutput
	if out == "" {
		out = r.content.String()
	}
	r.mu.Unlock()
	r.signal()
	return out, err
}

// FullContent returns accumulated message content.
func (r *StreamReader) FullContent() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.finalOutput != "" {
		return r.finalOutput
	}
	return r.content.String()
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
	r.signal()
	if r.done != nil {
		r.doneOnce.Do(func() {
			close(r.done)
		})
	}
}
