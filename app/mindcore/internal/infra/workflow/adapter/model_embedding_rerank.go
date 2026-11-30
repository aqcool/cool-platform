package adapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/pkg/security"
)

type modelHTTPConfig struct {
	Endpoint string
	APIKey   string
	Model    string
}

type embeddingRequest struct {
	Model          string `json:"model"`
	Input          any    `json:"input"`
	EncodingFormat string `json:"encoding_format,omitempty"`
}

type embeddingResponse struct {
	Data []struct {
		Embedding []float64 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

type rerankRequest struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
}

type RerankResult struct {
	Index          int     `json:"index"`
	RelevanceScore float64 `json:"relevance_score"`
	Text           string  `json:"text,omitempty"`
}

type rerankResponse struct {
	Results []struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
		Document       any     `json:"document"`
	} `json:"results"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func createEmbedding(ctx context.Context, cfg modelHTTPConfig, input any) ([]float64, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, fmt.Errorf("embedding endpoint not configured")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return nil, fmt.Errorf("embedding model not configured")
	}
	body, err := json.Marshal(embeddingRequest{Model: cfg.Model, Input: input, EncodingFormat: "float"})
	if err != nil {
		return nil, err
	}
	respBody, err := postModelJSON(ctx, cfg, "/embeddings", body)
	if err != nil {
		return nil, err
	}
	var parsed embeddingResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, err
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("embedding API: %s", parsed.Error.Message)
	}
	if len(parsed.Data) == 0 {
		return nil, fmt.Errorf("embedding API returned no data")
	}
	return parsed.Data[0].Embedding, nil
}

func createRerank(ctx context.Context, cfg modelHTTPConfig, query string, documents []string) ([]RerankResult, error) {
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, fmt.Errorf("rerank endpoint not configured")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return nil, fmt.Errorf("rerank model not configured")
	}
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("rerank query is empty")
	}
	if len(documents) == 0 {
		return nil, fmt.Errorf("rerank documents are empty")
	}
	body, err := json.Marshal(rerankRequest{Model: cfg.Model, Query: query, Documents: documents})
	if err != nil {
		return nil, err
	}
	respBody, err := postModelJSON(ctx, cfg, "/rerank", body)
	if err != nil {
		return nil, err
	}
	var parsed rerankResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return nil, err
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return nil, fmt.Errorf("rerank API: %s", parsed.Error.Message)
	}
	out := make([]RerankResult, 0, len(parsed.Results))
	for _, item := range parsed.Results {
		out = append(out, RerankResult{
			Index:          item.Index,
			RelevanceScore: item.RelevanceScore,
			Text:           rerankDocumentText(item.Document),
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("rerank API returned no results")
	}
	return out, nil
}

func postModelJSON(ctx context.Context, cfg modelHTTPConfig, path string, body []byte) ([]byte, error) {
	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	targetURL := endpoint + path
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(ctx, targetURL, allowPrivate); err != nil {
		return nil, fmt.Errorf("model API URL rejected: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      120 * time.Second,
	})
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("model API error %d: %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}

func rerankDocumentText(v any) string {
	switch doc := v.(type) {
	case string:
		return doc
	case map[string]any:
		if text, ok := doc["text"].(string); ok {
			return text
		}
	}
	return ""
}
