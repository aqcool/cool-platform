package observability

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// LokiClient Loki 日志客户端
type LokiClient struct {
	baseURL  string
	tenantID string
	token    string
}

// NewLokiClient 创建 Loki 客户端
func NewLokiClient(baseURL, tenantID, token string) *LokiClient {
	return &LokiClient{
		baseURL:  strings.TrimRight(baseURL, "/"),
		tenantID: tenantID,
		token:    token,
	}
}

// QueryOptions 查询选项
type QueryOptions struct {
	Query     string
	Limit     int
	Direction string
	StartTime time.Time
	EndTime   time.Time
	Filters   url.Values
}

// LogEntry 日志条目
type LogEntry struct {
	Timestamp int64             `json:"timestamp"`
	Line      string            `json:"line"`
	Labels    map[string]string `json:"labels"`
}

type lokiQueryResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []struct {
			Stream map[string]string `json:"stream"`
			Values [][]string        `json:"values"`
		} `json:"result"`
	} `json:"data"`
}

// QueryRange 查询日志范围
func (c *LokiClient) QueryRange(ctx context.Context, opts QueryOptions) ([]LogEntry, error) {
	query := opts.Query
	if query == "" {
		query = `{job="core"}`
	}

	// 添加过滤条件
	if opts.Filters != nil {
		query = appendLokiFilters(query, opts.Filters)
	}

	values := url.Values{}
	values.Set("query", query)
	values.Set("limit", strconv.Itoa(opts.Limit))
	values.Set("direction", opts.Direction)
	if opts.Direction == "" {
		values.Set("direction", "backward")
	}
	values.Set("start", opts.StartTime.Format(time.RFC3339Nano))
	values.Set("end", opts.EndTime.Format(time.RFC3339Nano))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/loki/api/v1/query_range?"+values.Encode(), nil)
	if err != nil {
		return nil, err
	}
	if c.tenantID != "" {
		req.Header.Set("X-Scope-OrgID", c.tenantID)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("Loki 查询失败: status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload lokiQueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	entries := make([]LogEntry, 0)
	for _, result := range payload.Data.Result {
		for _, value := range result.Values {
			if len(value) < 2 {
				continue
			}
			ts, _ := strconv.ParseInt(value[0], 10, 64)
			entries = append(entries, LogEntry{
				Timestamp: ts,
				Line:      value[1],
				Labels:    result.Stream,
			})
		}
	}
	return entries, nil
}

func appendLokiFilters(query string, params url.Values) string {
	for _, key := range []string{"keyword", "content", "traceId", "trace_id", "url", "ip", "username"} {
		value := strings.TrimSpace(params.Get(key))
		if value != "" {
			query += fmt.Sprintf(" |= %q", value)
		}
	}
	return query
}
