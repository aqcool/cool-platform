package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
)

// LokiClient Loki HTTP API 客户端
// 用于审计日志查询（query_range）和删除（Delete API）
// 实现 biz.LokiClient 接口
type LokiClient struct {
	endpoint   string
	httpClient *http.Client
}

// NewLokiClient 创建 Loki 客户端
func NewLokiClient(endpoint string, queryTimeoutSec int) *LokiClient {
	timeout := time.Duration(queryTimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &LokiClient{
		endpoint:   endpoint,
		httpClient: &http.Client{Timeout: timeout},
	}
}

// 确保 LokiClient 实现 biz.LokiClient 接口
var _ biz.LokiClient = (*LokiClient)(nil)

// QueryRange 查询 Loki 日志
//
// 参数:
//   - query: LogQL 查询表达式，例如 `{service="core", log_type="access_log"}`
//   - start: 查询起始时间（Unix 纳秒）
//   - end: 查询结束时间（Unix 纳秒）
//   - limit: 最大返回条数
//
// 返回所有匹配的日志流及其行
func (c *LokiClient) QueryRange(ctx context.Context, query string, start, end int64, limit int) (*biz.LokiQueryResponse, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", strconv.FormatInt(start, 10))
	params.Set("end", strconv.FormatInt(end, 10))
	params.Set("limit", strconv.Itoa(limit))
	params.Set("direction", "backward") // 最新的在前

	reqURL := fmt.Sprintf("%s/loki/api/v1/query_range?%s", c.endpoint, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query loki: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("loki query failed: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var result biz.LokiQueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode loki response: %w", err)
	}

	return &result, nil
}

// LokiDeleteRequest Loki Delete API 请求体
type LokiDeleteRequest struct {
	Query string `json:"query"`           // LogQL 匹配要删除的日志
	Start string `json:"start,omitempty"` // Unix 纳秒时间戳字符串
	End   string `json:"end,omitempty"`   // Unix 纳秒时间戳字符串
}

// DeleteLogs 提交日志删除请求
//
// 需在 Loki 配置中启用 limits_config.allow_deletes: true
// 删除是异步的（由 compactor 处理），通常几分钟内完成
func (c *LokiClient) DeleteLogs(ctx context.Context, query string, start, end int64) error {
	deleteReq := LokiDeleteRequest{
		Query: query,
	}
	if start > 0 {
		deleteReq.Start = strconv.FormatInt(start, 10)
	}
	if end > 0 {
		deleteReq.End = strconv.FormatInt(end, 10)
	}

	body, err := json.Marshal(deleteReq)
	if err != nil {
		return fmt.Errorf("marshal delete request: %w", err)
	}

	reqURL := fmt.Sprintf("%s/loki/api/v1/delete", c.endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create delete request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete loki logs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("loki delete failed: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}

// QueryLabel 查询标签值（用于调试，例如查看有哪些 log_type）
func (c *LokiClient) QueryLabel(ctx context.Context, label string) ([]string, error) {
	reqURL := fmt.Sprintf("%s/loki/api/v1/label/%s/values", c.endpoint, label)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create label request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query label: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("loki label query failed: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var result struct {
		Status string   `json:"status"`
		Data   []string `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode label response: %w", err)
	}

	return result.Data, nil
}
