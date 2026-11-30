package circuitbreaker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"log/slog"

	"github.com/aqcool/cool-platform/app/gateway/client"
	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"github.com/aqcool/cool-platform/app/gateway/proxy/condition"
	"github.com/go-kratos/aegis/circuitbreaker"
	"github.com/go-kratos/aegis/circuitbreaker/sre"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/exp/rand"
)

var clientBuildContext atomic.Pointer[client.BuildContext]

func init() {
	clientBuildContext.Store(client.EmptyBuildContext())
	prometheus.MustRegister(_metricDeniedTotal)
}

func Init(buildContext *client.BuildContext, clientFactory client.Factory) {
	SetBuildContext(buildContext)
	breakerFactory := New(clientFactory)
	middleware.RegisterV2("circuitbreaker", breakerFactory)
}

func SetBuildContext(buildContext *client.BuildContext) {
	clientBuildContext.Store(buildContext)
}

var (
	_metricDeniedTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "go",
		Subsystem: "gateway",
		Name:      "requests_circuit_breaker_denied_total",
		Help:      "The total number of denied requests",
	}, []string{"protocol", "method", "path", "service", "basePath"})
)

type ratioTrigger struct {
	ratio int64
	lock  sync.Mutex
	rand  *rand.Rand
}

func newRatioTrigger(ratio int64) *ratioTrigger {
	return &ratioTrigger{
		ratio: ratio,
		rand:  rand.New(rand.NewSource(uint64(time.Now().UnixNano()))),
	}
}

func (r *ratioTrigger) Allow() error {
	r.lock.Lock()
	defer r.lock.Unlock()
	if r.rand.Int63n(10000) < r.ratio {
		return nil
	}
	return circuitbreaker.ErrNotAllowed
}
func (*ratioTrigger) MarkSuccess() {}
func (*ratioTrigger) MarkFailed()  {}

type nopTrigger struct{}

func (nopTrigger) Allow() error { return nil }
func (nopTrigger) MarkSuccess() {}
func (nopTrigger) MarkFailed()  {}

func makeBreakerTrigger(in *config.CircuitBreakerConfig) circuitbreaker.CircuitBreaker {
	if in.SuccessRatio != nil {
		var opts []sre.Option
		if in.SuccessRatio.Bucket != 0 {
			opts = append(opts, sre.WithBucket(int(in.SuccessRatio.Bucket)))
		}
		if in.SuccessRatio.Request != 0 {
			opts = append(opts, sre.WithRequest(int64(in.SuccessRatio.Request)))
		}
		if in.SuccessRatio.Success != 0 {
			opts = append(opts, sre.WithSuccess(in.SuccessRatio.Success))
		}
		if in.SuccessRatio.Window > 0 {
			opts = append(opts, sre.WithWindow(in.SuccessRatio.Window.AsDuration()))
		}
		return sre.NewBreaker(opts...)
	}
	if in.Ratio != nil {
		return newRatioTrigger(*in.Ratio)
	}
	return nopTrigger{}
}

func makeOnBreakHandler(buildContext *client.BuildContext, in *config.CircuitBreakerConfig, factory client.Factory) (http.RoundTripper, io.Closer, error) {
	if in.BackupService != nil && in.BackupService.Endpoint != nil {
		slog.Info(fmt.Sprintf("Making backup service as on break handler: %+v", in.BackupService))
		client, err := factory(buildContext, in.BackupService.Endpoint)
		if err != nil {
			return nil, nil, err
		}
		return client, client, nil
	}
	if in.ResponseData != nil {
		slog.Info(fmt.Sprintf("Making static response data as on break handler: %+v", in.ResponseData))
		return middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
			resp := &http.Response{
				StatusCode: int(in.ResponseData.StatusCode),
				Header:     http.Header{},
			}
			for _, h := range in.ResponseData.Header {
				resp.Header[h.Key] = h.Value
			}
			resp.Body = io.NopCloser(bytes.NewReader(in.ResponseData.Body))
			return resp, nil
		}), io.NopCloser(nil), nil
	}
	// Default fallback
	return middleware.RoundTripperFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Header:     http.Header{},
			Body:       io.NopCloser(&bytes.Buffer{}),
		}, nil
	}), io.NopCloser(nil), nil
}

func isSuccessResponse(conditions []condition.Condition, resp *http.Response) bool {
	return condition.JudgeConditons(conditions, resp, true)
}

func deniedRequestIncr(req *http.Request) {
	labels, ok := middleware.MetricsLabelsFromContext(req.Context())
	if ok {
		_metricDeniedTotal.WithLabelValues(labels.Protocol(), labels.Method(), labels.Path(), labels.Service(), labels.BasePath()).Inc()
		return
	}
}

func New(factory client.Factory) middleware.FactoryV2 {
	return func(c *config.Middleware) (middleware.MiddlewareV2, error) {
		options := &config.CircuitBreakerConfig{}
		if c.Options != nil {
			if err := json.Unmarshal(c.Options, options); err != nil {
				return nil, err
			}
		}
		breaker := makeBreakerTrigger(options)
		onBreakHandler, closer, err := makeOnBreakHandler(clientBuildContext.Load(), options, factory)
		if err != nil {
			return nil, err
		}
		assertCondtions, err := condition.ParseConditon(options.AssertConditions...)
		if err != nil {
			return nil, err
		}

		return middleware.NewWithCloser(func(next http.RoundTripper) http.RoundTripper {
			return middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
				if err := breaker.Allow(); err != nil {
					// rejected
					// NOTE: when client reject requests locally,
					// continue add counter let the drop ratio higher.
					breaker.MarkFailed()
					deniedRequestIncr(req)
					return onBreakHandler.RoundTrip(req)
				}
				resp, err := next.RoundTrip(req)
				if err != nil {
					breaker.MarkFailed()
					return nil, err
				}
				if !isSuccessResponse(assertCondtions, resp) {
					breaker.MarkFailed()
					return resp, nil
				}
				breaker.MarkSuccess()
				return resp, nil
			})
		}, closer), nil
	}
}
