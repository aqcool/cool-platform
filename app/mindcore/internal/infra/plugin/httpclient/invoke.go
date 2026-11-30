package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
)

// MaxBody is the maximum HTTP response body read for plugin/OAuth calls.
const MaxBody = 1 << 20 // 1MB

const maxBody = MaxBody

// InvokeTool calls a plugin tool HTTP endpoint (server_url + sub_url).
func InvokeTool(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, params map[string]string, oauthAccessToken string) (string, error) {
	base := strings.TrimSpace(plugin.ServerURL)
	if base == "" {
		return "", fmt.Errorf("plugin %d has empty server_url", plugin.ID)
	}
	base = strings.TrimRight(base, "/")
	sub := strings.TrimSpace(tool.SubURL)
	if sub == "" {
		return "", fmt.Errorf("tool %d has empty sub_url", tool.ID)
	}
	if !strings.HasPrefix(sub, "/") {
		sub = "/" + sub
	}
	target, err := url.Parse(base + sub)
	if err != nil {
		return "", fmt.Errorf("invalid plugin URL: %w", err)
	}

	method := openapi.APIMethodIntToHTTP(tool.Method)
	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var bodyReader io.Reader
	if method == http.MethodGet || method == http.MethodDelete {
		q := target.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		target.RawQuery = q.Encode()
	} else {
		b, err := json.Marshal(params)
		if err != nil {
			return "", err
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(reqCtx, method, target.String(), bodyReader)
	if err != nil {
		return "", err
	}
	if bodyReader != nil && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	status, respBody, err := Do(reqCtx, req, plugin, oauthAccessToken)
	if err != nil {
		return "", err
	}
	if status == http.StatusUnauthorized && plugin.AuthType == 3 {
		return "", fmt.Errorf("plugin OAuth unauthorized: bind OAuth for plugin %d first", plugin.ID)
	}
	if status >= 400 {
		return "", fmt.Errorf("plugin tool HTTP %d: %s", status, Truncate(respBody, 512))
	}
	return respBody, nil
}

// ApplyAuth sets Authorization or custom auth headers/query on the request.
func ApplyAuth(req *http.Request, plugin *ent.Plugin, oauthAccessToken string) {
	if token := strings.TrimSpace(oauthAccessToken); token != "" {
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		req.Header.Set("Authorization", token)
		return
	}
	key := strings.TrimSpace(plugin.AuthKey)
	token := strings.TrimSpace(plugin.AuthToken)
	if key == "" || token == "" {
		return
	}
	if plugin.AuthLocation == 2 {
		q := req.URL.Query()
		q.Set(key, token)
		req.URL.RawQuery = q.Encode()
		return
	}
	req.Header.Set(key, token)
}

// Truncate shortens a string for error messages.
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
