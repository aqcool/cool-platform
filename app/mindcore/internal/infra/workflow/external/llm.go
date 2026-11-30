package external

import "context"

// ChatRequest is an OpenAI-compatible chat completion request.
type ChatRequest struct {
	Model          string
	SystemPrompt   string
	UserPrompt     string
	Temperature    float64
	MaxTokens      int
	EnableThinking *bool
}

// ChatResponse is the assistant message content.
type ChatResponse struct {
	Content string
}

// LLM provides chat completion for workflow LLM nodes.
type LLM interface {
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)
}

// StreamingLLM optionally supports token-by-token streaming.
type StreamingLLM interface {
	LLM
	ChatStream(ctx context.Context, req *ChatRequest, onToken func(string) error) (*ChatResponse, error)
}
