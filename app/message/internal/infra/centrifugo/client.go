package centrifugo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config is the Centrifugo configuration.
type Config struct {
	APIURL         string
	APIKey         string
	TokenSecret    string
	TokenExpire    time.Duration
	EnablePresence bool
	EnableHistory  bool
	HistorySize    int
	HistoryTTL     time.Duration
}

// Client is the Centrifugo client.
type Client struct {
	config Config
	client *http.Client
}

// NewClient creates a new Centrifugo client.
func NewClient(config Config) *Client {
	if config.TokenExpire == 0 {
		config.TokenExpire = 24 * time.Hour
	}
	if config.HistorySize == 0 {
		config.HistorySize = 100
	}
	if config.HistoryTTL == 0 {
		config.HistoryTTL = 24 * time.Hour
	}

	return &Client{
		config: config,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Publish publishes data to a channel.
func (c *Client) Publish(ctx context.Context, channel string, data interface{}) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	return c.publishRaw(ctx, channel, jsonData)
}

// PublishBatch publishes data to multiple channels.
func (c *Client) PublishBatch(ctx context.Context, channels []string, data interface{}) error {
	for _, channel := range channels {
		if err := c.Publish(ctx, channel, data); err != nil {
			return err
		}
	}
	return nil
}

// publishRaw publishes raw JSON data to a channel.
func (c *Client) publishRaw(ctx context.Context, channel string, data []byte) error {
	reqBody := map[string]interface{}{
		"method": "publish",
		"params": map[string]interface{}{
			"channel": channel,
			"data":    json.RawMessage(data),
		},
	}

	return c.doRequest(ctx, reqBody, nil)
}

// Presence gets presence information for a channel.
func (c *Client) Presence(ctx context.Context, channel string) (map[string]ClientInfo, error) {
	reqBody := map[string]interface{}{
		"method": "presence",
		"params": map[string]interface{}{
			"channel": channel,
		},
	}

	var result presenceResult
	if err := c.doRequest(ctx, reqBody, &result); err != nil {
		return nil, err
	}

	return result.Result.Presence, nil
}

// PresenceStats gets presence statistics for a channel.
func (c *Client) PresenceStats(ctx context.Context, channel string) (*PresenceStats, error) {
	reqBody := map[string]interface{}{
		"method": "presence_stats",
		"params": map[string]interface{}{
			"channel": channel,
		},
	}

	var result presenceStatsResult
	if err := c.doRequest(ctx, reqBody, &result); err != nil {
		return nil, err
	}

	return &result.Result, nil
}

// History gets message history for a channel.
func (c *Client) History(ctx context.Context, channel string, limit int) ([]Message, error) {
	if limit <= 0 {
		limit = 100
	}

	reqBody := map[string]interface{}{
		"method": "history",
		"params": map[string]interface{}{
			"channel": channel,
			"limit":   limit,
		},
	}

	var result historyResult
	if err := c.doRequest(ctx, reqBody, &result); err != nil {
		return nil, err
	}

	return result.Result.Publications, nil
}

// Subscribe subscribes a user to a channel.
func (c *Client) Subscribe(ctx context.Context, channel, user string) error {
	reqBody := map[string]interface{}{
		"method": "subscribe",
		"params": map[string]interface{}{
			"channel": channel,
			"user":    user,
		},
	}

	return c.doRequest(ctx, reqBody, nil)
}

// Unsubscribe unsubscribes a user from a channel.
func (c *Client) Unsubscribe(ctx context.Context, channel, user string) error {
	reqBody := map[string]interface{}{
		"method": "unsubscribe",
		"params": map[string]interface{}{
			"channel": channel,
			"user":    user,
		},
	}

	return c.doRequest(ctx, reqBody, nil)
}

// Disconnect disconnects a user from Centrifugo.
func (c *Client) Disconnect(ctx context.Context, user string) error {
	reqBody := map[string]interface{}{
		"method": "disconnect",
		"params": map[string]interface{}{
			"user": user,
		},
	}

	return c.doRequest(ctx, reqBody, nil)
}

// doRequest sends a request to Centrifugo API.
func (c *Client) doRequest(ctx context.Context, reqBody interface{}, result interface{}) error {
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.config.APIURL, bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "apikey "+c.config.APIKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("centrifugo API error: %s", string(body))
	}

	// Check for error in response
	var errResp errorResponse
	if err := json.Unmarshal(body, &errResp); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if errResp.Error != nil {
		return fmt.Errorf("centrifugo error: %v", errResp.Error)
	}

	if result != nil {
		if err := json.Unmarshal(body, result); err != nil {
			return fmt.Errorf("failed to parse result: %w", err)
		}
	}

	return nil
}

// ClientInfo represents client information.
type ClientInfo struct {
	User     string                 `json:"user"`
	Client   string                 `json:"client"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Message represents a message.
type Message struct {
	Offset   int64       `json:"offset"`
	Epoch    string      `json:"epoch"`
	Data     interface{} `json:"data"`
	Metadata interface{} `json:"metadata,omitempty"`
}

// PresenceStats represents presence statistics.
type PresenceStats struct {
	NumClients int `json:"num_clients"`
	NumUsers   int `json:"num_users"`
}

// presenceResult is the result of presence API call.
type presenceResult struct {
	Result struct {
		Presence map[string]ClientInfo `json:"presence"`
	} `json:"result"`
}

// presenceStatsResult is the result of presence_stats API call.
type presenceStatsResult struct {
	Result PresenceStats `json:"result"`
}

// historyResult is the result of history API call.
type historyResult struct {
	Result struct {
		Publications []Message `json:"publications"`
	} `json:"result"`
}

// errorResponse represents an error response.
type errorResponse struct {
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}
