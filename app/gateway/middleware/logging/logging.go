package logging

import (
	"net/http"
	"strings"
	"time"

	"log/slog"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
)

func init() {
	middleware.Register("logging", Middleware)
}

// Middleware is a logging middleware.
func Middleware(c *config.Middleware) (middleware.Middleware, error) {
	return func(next http.RoundTripper) http.RoundTripper {
		return middleware.RoundTripperFunc(func(req *http.Request) (reply *http.Response, err error) {
			startTime := time.Now()
			reply, err = next.RoundTrip(req)
			level := slog.LevelInfo
			code := http.StatusBadGateway
			errType := ""
			errMsg := ""
			if err != nil {
				level = slog.LevelError
				errType, errMsg = middleware.SafeErrorForLog(err)
			} else {
				code = reply.StatusCode
			}
			ctx := req.Context()
			reqOpt, _ := middleware.FromRequestContext(ctx)
			isStream := false
			if reqOpt.Endpoint != nil {
				isStream = reqOpt.Endpoint.Stream
			}
			if isStream && reply != nil {
				streamBody, ok := reply.Body.(middleware.StreamBody)
				if ok {
					go func() {
						<-streamBody.CloseNotify()
						slog.Default().Log(ctx, level, "",
							"source", "accesslog",
							"host", req.Host,
							"method", req.Method,
							"scheme", req.URL.Scheme,
							"path", req.URL.Path,
							"code", code,
							"error_type", errType,
							"error", errMsg,
							"latency", time.Since(startTime).Seconds(),
							"backend", strings.Join(reqOpt.Backends, ","),
							"backend_code", reqOpt.UpstreamStatusCode,
							"backend_latency", reqOpt.UpstreamResponseTime,
							"last_attempt", reqOpt.LastAttempt,
							"stream", isStream,
							"stream_body", streamBody,
						)
					}()
					return reply, err
				}
			}
			slog.Default().Log(ctx, level, "",
				"source", "accesslog",
				"host", req.Host,
				"method", req.Method,
				"scheme", req.URL.Scheme,
				"path", req.URL.Path,
				"code", code,
				"error_type", errType,
				"error", errMsg,
				"latency", time.Since(startTime).Seconds(),
				"backend", strings.Join(reqOpt.Backends, ","),
				"backend_code", reqOpt.UpstreamStatusCode,
				"backend_latency", reqOpt.UpstreamResponseTime,
				"last_attempt", reqOpt.LastAttempt,
				"stream", isStream,
			)
			return reply, err
		})
	}, nil
}
