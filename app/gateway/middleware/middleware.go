package middleware

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/aqcool/cool-platform/app/gateway/config"
)

// SafeErrorForLog 在记录错误前移除携带 URL 的包装层。
// net/url.Error.Error() 包含完整请求 URL，直接记录会泄露 OAuth Code、签名查询参数等凭据。
func SafeErrorForLog(err error) (kind, message string) {
	if err == nil {
		return "", ""
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		inner := urlErr.Err
		for inner != nil {
			var nested *url.Error
			if !errors.As(inner, &nested) {
				break
			}
			inner = nested.Err
		}
		if inner == nil {
			return fmt.Sprintf("%T", urlErr), "URL operation failed"
		}
		return fmt.Sprintf("%T", inner), inner.Error()
	}
	return fmt.Sprintf("%T", err), err.Error()
}

// Factory is a middleware factory.
type Factory func(*config.Middleware) (Middleware, error)

// Middleware is handler middleware.
type Middleware func(http.RoundTripper) http.RoundTripper

// RoundTripperFunc is an adapter to allow the use of
// ordinary functions as HTTP RoundTripper.
type RoundTripperFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f(w, r).
func (f RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type FactoryV2 func(*config.Middleware) (MiddlewareV2, error)
type MiddlewareV2 interface {
	Process(http.RoundTripper) http.RoundTripper
	io.Closer
}

func wrapFactory(in Factory) FactoryV2 {
	return func(m *config.Middleware) (MiddlewareV2, error) {
		v, err := in(m)
		if err != nil {
			return nil, err
		}
		return v, nil
	}
}

func (f Middleware) Process(in http.RoundTripper) http.RoundTripper { return f(in) }
func (f Middleware) Close() error                                   { return nil }

type withCloser struct {
	process Middleware
	closer  io.Closer
}

func (w *withCloser) Process(in http.RoundTripper) http.RoundTripper { return w.process(in) }
func (w *withCloser) Close() error                                   { return w.closer.Close() }
func NewWithCloser(process Middleware, closer io.Closer) MiddlewareV2 {
	return &withCloser{
		process: process,
		closer:  closer,
	}
}

var EmptyMiddleware = emptyMiddleware{}

type emptyMiddleware struct{}

func (emptyMiddleware) Process(next http.RoundTripper) http.RoundTripper { return next }
func (emptyMiddleware) Close() error                                     { return nil }
