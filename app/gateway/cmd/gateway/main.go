package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"reflect"
	"time"

	"github.com/aqcool/cool-platform/app/gateway/client"
	"github.com/aqcool/cool-platform/app/gateway/config"
	configLoader "github.com/aqcool/cool-platform/app/gateway/config/config-loader"
	"github.com/aqcool/cool-platform/app/gateway/discovery"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
	"github.com/aqcool/cool-platform/app/gateway/middleware/authn"
	"github.com/aqcool/cool-platform/app/gateway/middleware/cors"
	"github.com/aqcool/cool-platform/app/gateway/proxy"
	"github.com/aqcool/cool-platform/app/gateway/proxy/debug"
	"github.com/aqcool/cool-platform/app/gateway/server"
	pkgAuthn "github.com/aqcool/cool-platform/pkg/authn"

	_ "net/http/pprof"

	_ "github.com/aqcool/cool-platform/app/gateway/discovery/consul"
	_ "github.com/aqcool/cool-platform/app/gateway/discovery/etcd"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/bbr"
	"github.com/aqcool/cool-platform/app/gateway/middleware/circuitbreaker"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/logging"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/rewrite"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/streamrecorder"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/tracing"
	_ "github.com/aqcool/cool-platform/app/gateway/middleware/transcoder"

	_ "go.uber.org/automaxprocs"

	"log/slog"
	"os"

	"github.com/go-kratos/kratos/v3"
	"github.com/go-kratos/kratos/v3/registry"
	"github.com/go-kratos/kratos/v3/transport"
	"github.com/redis/go-redis/v9"
	"golang.org/x/exp/rand"
)

var (
	ctrlName          string
	ctrlService       string
	discoveryDSN      string
	proxyAddrs        = newSliceVar(":8888")
	proxyConfig       string
	priorityConfigDir string
	withDebug         bool
)

type sliceVar struct {
	val        []string
	defaultVal []string
}

func newSliceVar(defaultVal ...string) sliceVar {
	return sliceVar{defaultVal: defaultVal}
}
func (s *sliceVar) Get() []string {
	if len(s.val) <= 0 {
		return s.defaultVal
	}
	return s.val
}
func (s *sliceVar) Set(val string) error {
	s.val = append(s.val, val)
	return nil
}
func (s *sliceVar) String() string { return fmt.Sprintf("%+v", *s) }

func init() {
	rand.Seed(uint64(time.Now().Nanosecond()))

	flag.BoolVar(&withDebug, "debug", false, "enable debug handlers")
	flag.Var(&proxyAddrs, "addr", "proxy address, eg: -addr 0.0.0.0:8080")
	flag.StringVar(&proxyConfig, "conf", "../../configs/config.yaml", "config path, eg: -conf config.yaml")
	flag.StringVar(&priorityConfigDir, "conf.priority", "", "priority config directory, eg: -conf.priority ./canary")
	flag.StringVar(&ctrlName, "ctrl.name", "", "control gateway name (default from config), eg: gateway")
	flag.StringVar(&ctrlService, "ctrl.service", "", "control service host, eg: http://127.0.0.1:8000")
	flag.StringVar(&discoveryDSN, "discovery.dsn", "", "discovery dsn, eg: consul://127.0.0.1:7070?token=secret&datacenter=prod")
}

func makeDiscovery() registry.Discovery {
	if discoveryDSN == "" {
		return nil
	}
	d, err := discovery.Create(discoveryDSN)
	if err != nil {
		slog.Error("failed to create discovery", "error", err)
		os.Exit(1)
	}
	return d
}

func main() {
	flag.Parse()

	if err := pkgAuthn.InitDefaultInternalTokenCodec(); err != nil {
		slog.Error("failed to init internal JWT", "error", err)
		os.Exit(1)
	}

	clientFactory := client.NewFactory(makeDiscovery())
	p, err := proxy.New(clientFactory, middleware.Create)
	if err != nil {
		slog.Error("failed to new proxy", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	var ctrlLoader *configLoader.CtrlConfigLoader
	if ctrlService != "" {
		slog.Info(fmt.Sprintf("setup control service to: %q", ctrlService))
		ctrlLoader = configLoader.New(ctrlName, ctrlService, proxyConfig, priorityConfigDir)
		if err := ctrlLoader.Load(ctx); err != nil {
			slog.Error(fmt.Sprintf("failed to do initial load from control service: %v, using local config instead", err))
		}
		if err := ctrlLoader.LoadFeatures(ctx); err != nil {
			slog.Error(fmt.Sprintf("failed to do initial feature load from control service: %v, using default value instead", err))
		}
		go ctrlLoader.Run(ctx)
	}

	confLoader, err := config.NewFileLoader(proxyConfig, priorityConfigDir)
	if err != nil {
		slog.Error("failed to create config file loader", "error", err)
		os.Exit(1)
	}
	defer confLoader.Close()

	bc, err := confLoader.Load(context.Background())
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	if bc.Auth == nil || bc.Auth.Redis == nil || bc.Auth.Redis.Addr == "" {
		slog.Error("auth.redis.addr is required")
		os.Exit(1)
	}

	redisConfig := bc.Auth.Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisConfig.Addr,
		Password: redisConfig.Password,
		DB:       redisConfig.DB,
	})
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = redisClient.Ping(pingCtx).Err()
	cancel()
	if err != nil {
		_ = redisClient.Close()
		slog.Error("redis ping failed", "error", err)
		os.Exit(1)
	}
	defer func() { _ = redisClient.Close() }()

	authenticator, err := authn.New(bc.Auth, redisClient, slog.Default())
	if err != nil {
		errType, errMessage := middleware.SafeErrorForLog(err)
		slog.Error("authn init failed", "type", errType, "error", errMessage)
		os.Exit(1)
	}

	buildContext := client.NewBuildContext(bc)
	circuitbreaker.Init(buildContext, clientFactory)
	if err := p.Update(buildContext, bc); err != nil {
		slog.Error("failed to update service config", "error", err)
		os.Exit(1)
	}

	reloader := func() error {
		nextConfig, err := confLoader.Load(context.Background())
		if err != nil {
			slog.Error(fmt.Sprintf("failed to load config: %v", err))
			return err
		}
		// Auth/CORS 处于 Proxy 外层，它们的生命周期与 Router 不同。
		// 热更时拒绝这类变更，确保旧 Router 和旧安全边界继续成对工作。
		if !reflect.DeepEqual(nextConfig.Auth, bc.Auth) || !reflect.DeepEqual(nextConfig.CORS, bc.CORS) {
			err := fmt.Errorf("auth and cors configuration changes require a gateway restart")
			slog.Error("rejected static gateway configuration change", "error", err)
			return err
		}
		nextBuildContext := client.NewBuildContext(nextConfig)
		circuitbreaker.SetBuildContext(nextBuildContext)
		if err := p.Update(nextBuildContext, nextConfig); err != nil {
			circuitbreaker.SetBuildContext(buildContext)
			slog.Error(fmt.Sprintf("failed to update service config: %v", err))
			return err
		}
		buildContext = nextBuildContext
		slog.Info("config reloaded")
		return nil
	}
	confLoader.Watch(reloader)

	var proxyHandler http.Handler = p
	if withDebug {
		debug.Register("proxy", p)
		debug.Register("config", confLoader)
		if ctrlLoader != nil {
			debug.Register("ctrl", ctrlLoader)
		}
		proxyHandler = debug.MashupWithDebugHandler(p)
	}
	serverHandler := cors.Server(bc.CORS)(authn.Server(authenticator)(proxyHandler))
	servers := make([]transport.Server, 0, len(proxyAddrs.Get()))
	for _, addr := range proxyAddrs.Get() {
		servers = append(servers, server.NewProxy(serverHandler, addr))
	}
	app := kratos.New(
		kratos.Name(bc.Name),
		kratos.Context(ctx),
		kratos.Server(
			servers...,
		),
	)
	if err := app.Run(); err != nil {
		slog.Error(fmt.Sprintf("failed to run servers: %v", err))
	}
}
