package httpclient

import (
	"net/http"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// MaxBody is the maximum HTTP response body read for plugin/OAuth calls.
const MaxBody = 1 << 20 // 1MB

const maxBody = MaxBody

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
