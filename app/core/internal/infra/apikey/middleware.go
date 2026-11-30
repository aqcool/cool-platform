package apikey

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"
)

const (
	// HeaderAPIKey API Key Header 名称
	HeaderAPIKey = "X-API-Key"
	
	// HeaderAPISecret API Secret Header 名称
	HeaderAPISecret = "X-API-Secret"
	
	// HeaderAPISignature API Signature Header 名称
	HeaderAPISignature = "X-API-Signature"
	
	// HeaderAPITimestamp API Timestamp Header 名称
	HeaderAPITimestamp = "X-API-Timestamp"
	
	// ContextAPIKeyInfo Context 中的 API Key 信息键
	ContextAPIKeyInfo = "apikey_info"
)

// APIKeyLoader API Key 加载接口（由 Data 层实现）
type APIKeyLoader interface {
	LoadByKey(ctx context.Context, key string) (*APIKeyInfo, error)
	RecordUsage(ctx context.Context, keyID int64) error
}

// MiddlewareOption 中间件选项
type MiddlewareOption func(*middlewareConfig)

type middlewareConfig struct {
	loader         APIKeyLoader
	requiredScopes []string
	skipPaths      []string
}

// WithLoader 设置 API Key 加载器
func WithLoader(loader APIKeyLoader) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.loader = loader
	}
}

// WithRequiredScopes 设置必需的 Scope
func WithRequiredScopes(scopes []string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.requiredScopes = scopes
	}
}

// WithSkipPaths 设置跳过验证的路径
func WithSkipPaths(paths []string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.skipPaths = paths
	}
}

// HTTPMiddleware 创建 HTTP API Key 中间件
func HTTPMiddleware(validator *Validator, logger log.Logger, opts ...MiddlewareOption) middleware.Middleware {
	cfg := &middlewareConfig{
		requiredScopes: []string{},
		skipPaths:      []string{},
	}
	
	for _, opt := range opts {
		opt(cfg)
	}
	
	if cfg.loader == nil {
		log.NewHelper(logger).Fatal("APIKeyLoader is required for HTTP middleware")
	}
	
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// 获取 HTTP Transport 信息
			if tr, ok := transport.FromServerContext(ctx); ok {
				if ht, ok := tr.(http.Transporter); ok {
					// 检查是否跳过验证
					path := ht.Request().URL.Path
					if shouldSkipPath(path, cfg.skipPaths) {
						return handler(ctx, req)
					}
					
					// 提取 API Key 信息
					key := ht.Request().Header.Get(HeaderAPIKey)
					if key == "" {
						return nil, errors.Unauthorized("APIKEY_MISSING", "API key is required")
					}
					
					secretOrSignature := ht.Request().Header.Get(HeaderAPISecret)
					if secretOrSignature == "" {
						secretOrSignature = ht.Request().Header.Get(HeaderAPISignature)
					}
					
					// 加载 API Key 信息
					info, err := cfg.loader.LoadByKey(ctx, key)
					if err != nil {
						log.NewHelper(logger).Warnf("failed to load API key: %v", err)
						return nil, ErrKeyNotFound
					}
					
					// 获取客户端信息
					clientIP := getClientIP(ht)
					origin := ht.Request().Header.Get("Origin")
					if origin == "" {
						origin = ht.Request().Header.Get("Referer")
					}
					
					// 验证请求
					method := ht.Request().Method
					body := []byte{} // HTTP 中间件中 body 需要特殊处理
					requiredScope := getRequiredScopeForPath(path, cfg.requiredScopes)
					
					err = validator.ValidateKeyInfo(ctx, info, secretOrSignature, method, path, clientIP, origin, body, requiredScope)
					if err != nil {
						log.NewHelper(logger).Warnf("API key validation failed: %v", err)
						return nil, err
					}
					
					// 记录使用
					if err := cfg.loader.RecordUsage(ctx, info.KeyID); err != nil {
						log.NewHelper(logger).Warnf("failed to record API key usage: %v", err)
					}
					
					// 将 API Key 信息注入 Context
					ctx = context.WithValue(ctx, ContextAPIKeyInfo, info)
				}
			}
			
			return handler(ctx, req)
		}
	}
}

// GetAPIKeyInfo 从 Context 中获取 API Key 信息
func GetAPIKeyInfo(ctx context.Context) (*APIKeyInfo, bool) {
	info, ok := ctx.Value(ContextAPIKeyInfo).(*APIKeyInfo)
	return info, ok
}

// shouldSkipPath 检查是否跳过路径验证
func shouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if strings.HasPrefix(path, skipPath) {
			return true
		}
	}
	return false
}

// getClientIP 获取客户端 IP
func getClientIP(ht http.Transporter) string {
	// 优先从 X-Forwarded-For 获取
	xForwardedFor := ht.Request().Header.Get("X-Forwarded-For")
	if xForwardedFor != "" {
		ips := strings.Split(xForwardedFor, ",")
		if len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}
	
	// 其次从 X-Real-IP 获取
	xRealIP := ht.Request().Header.Get("X-Real-IP")
	if xRealIP != "" {
		return xRealIP
	}
	
	// 最后使用 RemoteAddr
	return ht.Request().RemoteAddr
}

// getRequiredScopeForPath 根据路径获取必需的 Scope
func getRequiredScopeForPath(path string, requiredScopes []string) string {
	// 简单实现：返回第一个配置的 Scope
	// 实际可以根据路径动态匹配
	if len(requiredScopes) > 0 {
		return requiredScopes[0]
	}
	return ""
}