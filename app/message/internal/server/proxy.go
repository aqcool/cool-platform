package server

import (
	"encoding/json"
	"io"
	nethttp "net/http"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// proxySubscribeRequest is the Centrifugo Subscribe Proxy request body.
type proxySubscribeRequest struct {
	Client  string `json:"client"`
	User    string `json:"user"`
	Channel string `json:"channel"`
}

// proxyPublishRequest is the Centrifugo Publish Proxy request body.
type proxyPublishRequest struct {
	Client  string          `json:"client"`
	User    string          `json:"user"`
	Channel string          `json:"channel"`
	Data    json.RawMessage `json:"data"`
}

// proxyErrorResponse is the Centrifugo error response format.
type proxyErrorResponse struct {
	Error proxyError `json:"error"`
}

type proxyError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// proxySuccessResponse is the Centrifugo success response format.
type proxySuccessResponse struct {
	Result interface{} `json:"result"`
}

func registerProxyRoutes(srv *khttp.Server, uc *biz.ProxyUsecase, logger log.Logger) {
	helper := log.NewHelper(logger)

	// POST /centrifugo/subscribe - Subscribe Proxy
	srv.HandleFunc("/centrifugo/subscribe", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.Method != nethttp.MethodPost {
			nethttp.Error(w, "method not allowed", nethttp.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeProxyError(w, 400, "failed to read request body")
			return
		}
		defer r.Body.Close()

		var req proxySubscribeRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeProxyError(w, 400, "invalid request format")
			return
		}

		allowed, err := uc.HandleSubscribe(r.Context(), req.Channel, req.User)
		if err != nil {
			helper.Errorf("Subscribe proxy error: %v", err)
			writeProxyError(w, 500, "internal error")
			return
		}

		if !allowed {
			writeProxyError(w, 403, "not a participant of this conversation")
			return
		}

		writeProxySuccess(w, map[string]interface{}{})
	})

	// POST /centrifugo/publish - Publish Proxy
	srv.HandleFunc("/centrifugo/publish", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.Method != nethttp.MethodPost {
			nethttp.Error(w, "method not allowed", nethttp.StatusMethodNotAllowed)
			return
		}

		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeProxyError(w, 400, "failed to read request body")
			return
		}
		defer r.Body.Close()

		var req proxyPublishRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeProxyError(w, 400, "invalid request format")
			return
		}

		data, err := uc.HandlePublish(r.Context(), req.Channel, req.User, req.Data)
		if err != nil {
			helper.Errorf("Publish proxy error: %v", err)
			writeProxyError(w, 403, err.Error())
			return
		}

		writeProxySuccess(w, map[string]interface{}{
			"data": data,
		})
	})
}

func writeProxyError(w nethttp.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(nethttp.StatusOK) // Centrifugo expects 200 with error body
	json.NewEncoder(w).Encode(proxyErrorResponse{
		Error: proxyError{
			Code:    code,
			Message: message,
		},
	})
}

func writeProxySuccess(w nethttp.ResponseWriter, result interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(nethttp.StatusOK)
	json.NewEncoder(w).Encode(proxySuccessResponse{
		Result: result,
	})
}
