package adapter

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"github.com/go-kratos/kratos/v2/log"
)

// workflowLLM implements external.LLM using OpenAI-compatible chat completions.
type workflowLLM struct {
	integrationRepo IntegrationLLMSource
	log             *log.Helper
}

func newWorkflowLLM(repo IntegrationLLMSource, logger log.Logger) external.LLM {
	return &workflowLLM{
		integrationRepo: repo,
		log:             log.NewHelper(log.With(logger, "module", "infra/workflow/adapter/llm")),
	}
}

type chatCompletionRequest struct {
	Model       string        `json:"model"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (l *workflowLLM) buildChatRequest(req *external.ChatRequest, stream bool) (*http.Request, string, error) {
	cfg := getLLMConfigFromIntegration(l.integrationRepo, l.log.Logger())
	if cfg.Endpoint == "" {
		return nil, "", fmt.Errorf("LLM endpoint not configured")
	}
	model := req.Model
	if model == "" {
		model = cfg.DefaultModel
	}
	if model == "" {
		return nil, "", fmt.Errorf("LLM model not configured")
	}

	messages := make([]chatMessage, 0, 2)
	if req.SystemPrompt != "" {
		messages = append(messages, chatMessage{Role: "system", Content: req.SystemPrompt})
	}
	messages = append(messages, chatMessage{Role: "user", Content: req.UserPrompt})

	body, err := json.Marshal(chatCompletionRequest{
		Model:       model,
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      stream,
	})
	if err != nil {
		return nil, "", err
	}

	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	url := endpoint + "/chat/completions"

	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	return httpReq, model, nil
}

func (l *workflowLLM) Chat(ctx context.Context, req *external.ChatRequest) (*external.ChatResponse, error) {
	httpReq, _, err := l.buildChatRequest(req, false)
	if err != nil {
		return nil, err
	}
	httpReq = httpReq.WithContext(ctx)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("LLM API error %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, err
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("LLM API: %s", parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return &external.ChatResponse{Content: ""}, nil
	}
	return &external.ChatResponse{Content: parsed.Choices[0].Message.Content}, nil
}

// ChatStream streams tokens from an OpenAI-compatible chat completions API.
func (l *workflowLLM) ChatStream(ctx context.Context, req *external.ChatRequest, onToken func(string) error) (*external.ChatResponse, error) {
	httpReq, _, err := l.buildChatRequest(req, true)
	if err != nil {
		return nil, err
	}
	httpReq = httpReq.WithContext(ctx)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("LLM API error %d: %s", resp.StatusCode, string(respBody))
	}

	var content strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		payload := strings.TrimPrefix(line, "data: ")
		if payload == "[DONE]" {
			break
		}
		var chunk chatCompletionResponse
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if chunk.Error != nil && chunk.Error.Message != "" {
			return nil, fmt.Errorf("LLM API: %s", chunk.Error.Message)
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		token := chunk.Choices[0].Delta.Content
		if token == "" {
			continue
		}
		content.WriteString(token)
		if onToken != nil {
			if err := onToken(token); err != nil {
				return nil, err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return &external.ChatResponse{Content: content.String()}, nil
}
