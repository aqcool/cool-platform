package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"time"

	"github.com/aqcool/cool-platform/app/license/internal/conf"
	"github.com/aqcool/cool-platform/app/license/internal/infra/crypto"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"
	pkgOtel "github.com/aqcool/cool-platform/pkg/otel"
	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/config"
	"github.com/go-kratos/kratos/v3/config/file"
	"github.com/go-kratos/kratos/v3/log"
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	_ "go.uber.org/automaxprocs"
)

//go:generate go run github.com/google/wire/cmd/wire

var (
	Name     = "license"
	Version  = "dev"
	flagconf string
	id, _    = os.Hostname()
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
		kratos.Server(gs, hs),
	)
}

func main() {
	flag.Parse()

	bootLogger := slog.New(log.NewHandler(
		log.WithWriter(os.Stdout),
		log.WithFormat(log.FormatJSON),
		log.WithAddSource(true),
	))

	c := config.New(config.WithSource(file.NewSource(flagconf)))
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

	if masterKey := os.Getenv("LICENSE_MASTER_KEY"); masterKey != "" {
		if bc.Encryption == nil {
			bc.Encryption = &conf.Encryption{}
		}
		bc.Encryption.MasterKey = masterKey
	}
	if bc.Encryption == nil || bc.Encryption.MasterKey == "" {
		bootLogger.Error("LICENSE_MASTER_KEY is required")
		os.Exit(1)
	}
	if _, err := crypto.ParseMasterKey(bc.Encryption.MasterKey); err != nil {
		bootLogger.Error("invalid LICENSE_MASTER_KEY", "err", err)
		os.Exit(1)
	}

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
		bootLogger.Warn("failed to init otel, continuing without otel", "err", err)
	}

	logger := slog.New(log.NewHandler(
		log.WithFormat(log.FormatJSON),
		log.WithAddSource(true),
	)).With(
		slog.String("service.id", id),
		slog.String("service.name", Name),
		slog.String("service.version", Version),
	)
	log.SetDefault(logger)

	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Encryption, logger)
	if err != nil {
		logger.Error("failed to wire license app", "err", err)
		os.Exit(1)
	}
	defer func() {
		cleanup()
		if otelSDK != nil {
			_ = otelSDK.ShutdownWithTimeout(5 * time.Second)
		}
	}()

	if err := app.Run(); err != nil {
		logger.Error("license app exited with error", "err", err)
		os.Exit(1)
	}
}
