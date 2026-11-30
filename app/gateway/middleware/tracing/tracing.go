package tracing

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"github.com/go-kratos/kratos/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	defaultTimeout     = time.Duration(10 * time.Second)
	defaultServiceName = "gateway"
	defaultTracerName  = "gateway"
)

var globaltp = &struct {
	provider trace.TracerProvider
	initOnce sync.Once
}{}

func init() {
	middleware.Register("tracing", Middleware)
}

// Middleware is a opentelemetry middleware.
func Middleware(c *config.Middleware) (middleware.Middleware, error) {
	options := &config.TracingConfig{}
	if c.Options != nil {
		if err := json.Unmarshal(c.Options, options); err != nil {
			return nil, err
		}
	}
	if globaltp.provider == nil {
		globaltp.initOnce.Do(func() {
			globaltp.provider = newTracerProvider(context.Background(), options)
			propagator := propagation.NewCompositeTextMapPropagator(propagation.Baggage{}, propagation.TraceContext{})
			otel.SetTracerProvider(globaltp.provider)
			otel.SetTextMapPropagator(propagator)
		})
	}
	tracer := otel.Tracer(defaultTracerName)
	return func(next http.RoundTripper) http.RoundTripper {
		return middleware.RoundTripperFunc(func(req *http.Request) (reply *http.Response, err error) {
			ctx, span := tracer.Start(
				req.Context(),
				fmt.Sprintf("%s %s", req.Method, req.URL.Path),
				trace.WithSpanKind(trace.SpanKindClient),
			)

			// attributes for each request
			span.SetAttributes(
				semconv.HTTPMethodKey.String(req.Method),
				semconv.HTTPTargetKey.String(req.URL.Path),
				semconv.NetPeerIPKey.String(req.RemoteAddr),
			)

			car := propagation.HeaderCarrier(req.Header)
			otel.GetTextMapPropagator().Inject(ctx, car)

			defer func() {
				if err != nil {
					errType, errMessage := middleware.SafeErrorForLog(err)
					safeErr := fmt.Errorf("%s: %s", errType, errMessage)
					span.RecordError(safeErr)
					span.SetStatus(codes.Error, errMessage)
				} else {
					span.SetStatus(codes.Ok, "OK")
				}
				if reply != nil {
					span.SetAttributes(semconv.HTTPStatusCodeKey.Int(reply.StatusCode))
				}
				span.End()
			}()
			return next.RoundTrip(req.WithContext(ctx))
		})
	}, nil
}

func newTracerProvider(ctx context.Context, options *config.TracingConfig) trace.TracerProvider {
	var (
		timeout     = defaultTimeout
		serviceName = defaultServiceName
	)

	if appInfo, ok := kratos.FromContext(ctx); ok {
		serviceName = appInfo.Name()
	}

	if options.Timeout > 0 {
		timeout = options.Timeout.AsDuration()
	}

	var sampler sdktrace.Sampler
	if options.SampleRatio == nil {
		sampler = sdktrace.AlwaysSample()
	} else {
		sampler = sdktrace.TraceIDRatioBased(float64(*options.SampleRatio))
	}

	otlpoptions := []otlptracehttp.Option{
		otlptracehttp.WithTimeout(timeout),
	}
	// Handle endpoint configuration
	if options.HTTPEndpointURL != "" {
		otlpoptions = append(otlpoptions, otlptracehttp.WithEndpointURL(options.HTTPEndpointURL))
	} else if options.HTTPEndpoint != "" {
		otlpoptions = append(otlpoptions, otlptracehttp.WithEndpoint(options.HTTPEndpoint))
	}
	if options.Insecure != nil && *options.Insecure {
		otlpoptions = append(otlpoptions, otlptracehttp.WithInsecure())
	}

	client := otlptracehttp.NewClient(
		otlpoptions...,
	)

	exporter, err := otlptrace.New(ctx, client)
	if err != nil {
		slog.Error("creating OTLP trace exporter", "error", err)
		os.Exit(1)
	}

	// attributes for all requests
	resources := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceNameKey.String(serviceName),
	)

	return sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sampler),
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resources),
	)
}
