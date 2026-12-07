package main

import (
	"context"
	"flag"
	"io"
	"os"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/crypto"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	pkgOtel "github.com/aqcool/cool-platform/pkg/otel"

	otelContrib "github.com/go-kratos/kratos/contrib/otel/v3/log"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"

	"log/slog"

	_ "go.uber.org/automaxprocs"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name = "mindcore"
	// Version is the version of the compiled software.
	Version = "dev"
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()
)

func init() {
	flag.StringVar(&flagconf, "conf", "../../configs", "config path, eg: -conf config.yaml")
}

func newApp(logger *slog.Logger, gs *grpc.Server, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			gs,
			hs,
		),
	)
}

func main() {
	flag.Parse()

	// 先用基础 stdout logger 加载配置
	bootLogger := slog.New(log.NewHandler(
		log.WithWriter(os.Stdout),
		log.WithFormat(log.FormatJSON),
		log.WithAddSource(true),
	))

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer c.Close()

	if err := c.Load(); err != nil {
		bootLogger.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		bootLogger.Error("failed to scan config", "err", err)
		os.Exit(1)
	}
	if err := pkgAuthn.InitDefaultInternalTokenCodec(); err != nil {
		bootLogger.Error("failed to init internal JWT", "err", err)
		os.Exit(1)
	}
	if secretKey := os.Getenv("MINDCORE_ENCRYPTION_SECRET_KEY"); secretKey != "" {
		if bc.Encryption == nil {
			bc.Encryption = &conf.Encryption{}
		}
		bc.Encryption.SecretKey = secretKey
	}

	// 校验加密密钥
	if bc.Encryption != nil && bc.Encryption.SecretKey != "" {
		if err := crypto.ValidateKey([]byte(bc.Encryption.SecretKey)); err != nil {
			bootLogger.Error("encryption key validation failed", "err", err)
			os.Exit(1)
		}
		bootLogger.Info("encryption key validated successfully")
	} else {
		bootLogger.Error("encryption key is required; refusing to start with plaintext-capable secret storage")
		os.Exit(1)
	}

	// 初始化 OTel SDK（endpoint 为空时返回未启用的 SDK）
	ctx := context.Background()
	var otelCfg pkgOtel.Config
	if bc.Observability != nil && bc.Observability.Otel != nil {
		otelCfg = pkgOtel.Config{
			Endpoint:       bc.Observability.Otel.Endpoint,
			TracingEnabled: bc.Observability.Otel.TracingEnabled,
			SamplingRatio:  bc.Observability.Otel.SamplingRatio,
			ServiceName:    Name,
			ServiceVersion: Version,
			ServiceID:      id,
		}
	}
	otelSDK, err := pkgOtel.InitSDK(ctx, otelCfg)
	if err != nil {
		bootLogger.Error("failed to init OTel SDK", "err", err)
		os.Exit(1)
	}

	// 构建 slog logger：
	// - OTel 已启用 → stdout + OTel handler 双写
	// - OTel 未启用 → 仅 stdout（开发环境降级）
	var slogHandler slog.Handler
	stdoutHandler := log.NewHandler(
		log.WithFormat(log.FormatJSON),
		log.WithAddSource(true),
	)

	if otelSDK.Enabled() {
		otelHandler := otelContrib.NewHandler(Name,
			otelContrib.WithSource(true),
		)
		slogHandler = newMultiHandler(stdoutHandler, otelHandler)
	} else {
		slogHandler = stdoutHandler
	}

	logger := slog.New(slogHandler).With(
		slog.String("service.id", id),
		slog.String("service.name", Name),
		slog.String("service.version", Version),
	)
	log.SetDefault(logger)

	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Encryption, bc.Storage, bc.Hatchet, bc.Knowledge, logger)
	if err != nil {
		logger.Error("failed to init application", "err", err)
		os.Exit(1)
	}

	// 优雅关闭：先关应用，再刷 OTel 缓冲区
	defer func() {
		cleanup()
		_ = otelSDK.ShutdownWithTimeout(5 * time.Second)
	}()

	// start and wait for stop signal
	if err := app.Run(); err != nil {
		logger.Error("failed to run application", "err", err)
		os.Exit(1)
	}
}

// newMultiHandler 组合多个 slog.Handler，日志同时写入所有 handler
func newMultiHandler(handlers ...slog.Handler) slog.Handler {
	return &multiHandler{handlers: handlers}
}

type multiHandler struct {
	handlers []slog.Handler
}

func (h *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *multiHandler) Handle(ctx context.Context, record slog.Record) error {
	var errs []error
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, record.Level) {
			if err := handler.Handle(ctx, record.Clone()); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return io.ErrClosedPipe // 不影响主流程，仅记录错误
	}
	return nil
}

func (h *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithAttrs(attrs)
	}
	return &multiHandler{handlers: handlers}
}

func (h *multiHandler) WithGroup(name string) slog.Handler {
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithGroup(name)
	}
	return &multiHandler{handlers: handlers}
}
