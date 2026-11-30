package httpclient

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/security"
)

// Do sends a prepared request with plugin auth applied. oauthAccessToken may be empty to use plugin static auth only.
func Do(ctx context.Context, req *http.Request, plugin *ent.Plugin, oauthAccessToken string) (statusCode int, body string, err error) {
	if req == nil {
		return 0, "", nil
	}
	if req.URL == nil {
		return 0, "", fmt.Errorf("request URL is nil")
	}
	ApplyAuth(req, plugin, oauthAccessToken)
	if ctx != nil {
		req = req.WithContext(ctx)
	} else {
		ctx = req.Context()
	}
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(ctx, req.URL.String(), allowPrivate); err != nil {
		return 0, "", err
	}
	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      60 * time.Second,
	})
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	data, err := security.ReadBodyWithLimit(resp.Body, maxBody)
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(data), nil
}
