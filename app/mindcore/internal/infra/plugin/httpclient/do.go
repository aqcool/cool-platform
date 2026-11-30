package httpclient

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// Do sends a prepared request with plugin auth applied. oauthAccessToken may be empty to use plugin static auth only.
func Do(ctx context.Context, req *http.Request, plugin *ent.Plugin, oauthAccessToken string) (statusCode int, body string, err error) {
	if req == nil {
		return 0, "", nil
	}
	ApplyAuth(req, plugin, oauthAccessToken)
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	buf := bytes.NewBuffer(nil)
	_, _ = io.Copy(buf, io.LimitReader(resp.Body, maxBody))
	return resp.StatusCode, buf.String(), nil
}
