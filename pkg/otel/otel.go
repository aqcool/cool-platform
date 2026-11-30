package otel

import (
	"context"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"
	trpcagenttrace "trpc.group/trpc-go/trpc-agent-go/telemetry/trace"
)

// Config OTel SDK 配置
type Config struct {
	Endpoint       string  // OTLP gRPC 端点，例如 "127.0.0.1:4317"
	TracingEnabled bool    // 是否启用链路追踪
	SamplingRatio  float64 // 采样率 0.0-1.0
	ServiceName    string  // 服务名称
	ServiceVersion string  // 服务版本
	ServiceID      string  // 服务实例 ID
}

// SDK 封装已初始化的 OTel 资源，提供 Shutdown 方法优雅关闭
type SDK struct {
	loggerProvider *sdklog.LoggerProvider
	tracerProvider *sdktrace.TracerProvider
	enabled        atomic.Bool
}

// Enabled 返回 OTel 是否已启用（endpoint 非空）
func (s *SDK) Enabled() bool {
	return s.enabled.Load()
}

// Shutdown 优雅关闭所有 exporter，确保缓冲区数据刷出
func (s *SDK) Shutdown(ctx context.Context) error {
	if !s.enabled.Load() {
		return nil
	}
	var errs []error
	if s.loggerProvider != nil {
		if err := s.loggerProvider.ForceFlush(ctx); err != nil {
			errs = append(errs, fmt.Errorf("flush logs: %w", err))
		}
		if err := s.loggerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("shutdown logger provider: %w", err))
		}
	}
	if s.tracerProvider != nil {
		if err := s.tracerProvider.ForceFlush(ctx); err != nil {
			errs = append(errs, fmt.Errorf("flush traces: %w", err))
		}
		if err := s.tracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("shutdown tracer provider: %w", err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%v", errs)
	}
	return nil
}

// InitSDK 初始化 OTel SDK（TracerProvider + LoggerProvider）
//
// 如果 endpoint 为空，返回未启用的 SDK（应用仅使用 stdout）。
// 初始化成功后会将 provider 注册为全局，otelslog bridge 和 otelhttp/otelgrpc 会自动使用。
func InitSDK(ctx context.Context, cfg Config) (*SDK, error) {
	// 未配置 endpoint → 不启用 OTel
	if cfg.Endpoint == "" {
		slog.Info("OTel SDK disabled (no endpoint configured), using stdout only")
		return &SDK{}, nil
	}

	if cfg.SamplingRatio <= 0 {
		cfg.SamplingRatio = 1.0
	}

	// 构建公共 Resource（标识服务身份）
	res, err := sdkresource.New(ctx,
		sdkresource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
			semconv.ServiceVersion(cfg.ServiceVersion),
			semconv.ServiceInstanceID(cfg.ServiceID),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create resource: %w", err)
	}

	sdk := &SDK{enabled: atomic.Bool{}}

	// 初始化 LoggerProvider（OTLP gRPC → Collector → Loki）
	logExporter, err := otlploggrpc.New(ctx,
		otlploggrpc.WithEndpoint(cfg.Endpoint),
		otlploggrpc.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create otlp log exporter: %w", err)
	}

	sdk.loggerProvider = sdklog.NewLoggerProvider(
		sdklog.WithResource(res),
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
	)
	global.SetLoggerProvider(sdk.loggerProvider)

	// 初始化 TracerProvider（仅当 tracing 启用时）
	if cfg.TracingEnabled {
		traceExporter, err := otlptracegrpc.New(ctx,
			otlptracegrpc.WithEndpoint(cfg.Endpoint),
			otlptracegrpc.WithInsecure(),
		)
		if err != nil {
			return nil, fmt.Errorf("create otlp trace exporter: %w", err)
		}

		sampler := sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.SamplingRatio))
		sdk.tracerProvider = sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
			sdktrace.WithSampler(sampler),
			sdktrace.WithSpanProcessor(sdktrace.NewBatchSpanProcessor(traceExporter)),
		)
		otel.SetTracerProvider(sdk.tracerProvider)
		InstallTRPCAgentTelemetry(sdk.tracerProvider)
	}

	// 设置全局 TextMapPropagator（W3C Trace Context + Baggage）
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	sdk.enabled.Store(true)
	slog.Info("OTel SDK initialized",
		slog.String("endpoint", cfg.Endpoint),
		slog.Bool("tracing", cfg.TracingEnabled),
		slog.Float64("sampling_ratio", cfg.SamplingRatio),
	)
	return sdk, nil
}

// InstallTRPCAgentTelemetry connects trpc-agent-go's exported telemetry tracer
// to the project's OpenTelemetry provider. trpc-agent-go keeps its own package
// level tracer, so registering the global OTel provider alone is not enough.
func InstallTRPCAgentTelemetry(provider oteltrace.TracerProvider) {
	if provider == nil {
		provider = otel.GetTracerProvider()
	}
	trpcagenttrace.TracerProvider = provider
	trpcagenttrace.Tracer = provider.Tracer("trpc-agent-go")
}

// ForceFlush 强制刷新所有缓冲区数据到 exporter（审计日志可靠性保障）
func (s *SDK) ForceFlush(ctx context.Context) {
	if !s.enabled.Load() {
		return
	}
	if s.loggerProvider != nil {
		_ = s.loggerProvider.ForceFlush(ctx)
	}
	if s.tracerProvider != nil {
		_ = s.tracerProvider.ForceFlush(ctx)
	}
}

// ShutdownWithTimeout 带超时的 Shutdown 便捷方法
func (s *SDK) ShutdownWithTimeout(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return s.Shutdown(ctx)
}
