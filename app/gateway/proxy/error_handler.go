package proxy

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"log/slog"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"github.com/go-kratos/kratos/v3/transport/http/status"
)

func writeError(w http.ResponseWriter, r *http.Request, e *config.Endpoint, err error, observer Observer) {
	var statusCode int
	errType, errMessage := middleware.SafeErrorForLog(err)
	var maxBytesErr *http.MaxBytesError
	switch {
	case errors.As(err, &maxBytesErr):
		statusCode = http.StatusRequestEntityTooLarge
	case errors.Is(err, context.Canceled),
		err.Error() == "client disconnected":
		statusCode = 499
	case errors.Is(err, context.DeadlineExceeded):
		statusCode = 504
	default:
		slog.ErrorContext(r.Context(), "failed to handle request",
			"method", r.Method,
			"path", r.URL.Path,
			"error_type", errType,
			"error", errMessage,
		)
		statusCode = 502
	}
	observer.HandleRequest(r, w.Header(), statusCode, err)
	if e.Protocol == "GRPC" {
		// see https://github.com/googleapis/googleapis/blob/master/google/rpc/code.proto
		code := strconv.Itoa(int(status.ToGRPCCode(statusCode)))
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Grpc-Status", code)
		w.Header().Set("Grpc-Message", errMessage)
		statusCode = 200
	}
	w.WriteHeader(statusCode)
}

// notFoundHandler replies to the request with an HTTP 404 not found error.
func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	code := http.StatusNotFound
	message := "404 page not found"
	http.Error(w, message, code)
	slog.ErrorContext(r.Context(), "request error",
		"source", "accesslog",
		"host", r.Host,
		"method", r.Method,
		"path", r.URL.Path,
		"user_agent", r.Header.Get("User-Agent"),
		"code", code,
		"error", message,
	)
	MetricRequestsTotal.WithLabelValues("HTTP", r.Method, "/404", strconv.Itoa(code), "", "").Inc()
}

func methodNotAllowedHandler(w http.ResponseWriter, r *http.Request) {
	code := http.StatusMethodNotAllowed
	message := http.StatusText(code)
	http.Error(w, message, code)
	slog.ErrorContext(r.Context(), "request error",
		"source", "accesslog",
		"host", r.Host,
		"method", r.Method,
		"path", r.URL.Path,
		"user_agent", r.Header.Get("User-Agent"),
		"code", code,
		"error", message,
	)
	MetricRequestsTotal.WithLabelValues("HTTP", r.Method, "/405", strconv.Itoa(code), "", "").Inc()
}
