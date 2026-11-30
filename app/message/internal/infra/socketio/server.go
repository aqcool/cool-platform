package socketio

import (
	"log/slog"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/pkg/authn"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// Config holds Socket.IO server configuration.
type Config struct {
	Address        string
	EnablePresence bool
	EnableHistory  bool
	HistorySize    int
	HistoryTTL     time.Duration
	AdapterConfig  *AdapterConfig
}

// Server wraps the Socket.IO server.
type Server struct {
	server *socketio.Server
	config *Config
	log    *slog.Logger
}

// NewServer creates a new Socket.IO server.
func NewServer(cfg *Config, logger *slog.Logger) (*Server, error) {
	if cfg.HistorySize == 0 {
		cfg.HistorySize = 100
	}
	if cfg.HistoryTTL == 0 {
		cfg.HistoryTTL = 24 * time.Hour
	}

	// Use default server options
	opts := socketio.DefaultServerOptions()

	// Configure adapter for distributed deployment
	if cfg.AdapterConfig != nil {
		adapter, err := NewPostgreSQLAdapter(cfg.AdapterConfig)
		if err != nil {
			return nil, err
		}
		opts.SetAdapter(adapter)
	}

	srv := socketio.NewServer(nil, opts)
	srv.Use(NamespaceAuthMiddleware(logger))

	return &Server{
		server: srv,
		config: cfg,
		log:    logger,
	}, nil
}

// Server returns the underlying Socket.IO server.
func (s *Server) Server() *socketio.Server {
	if s == nil {
		return nil
	}
	return s.server
}

// Run starts the Socket.IO server on the configured address.
func (s *Server) Run() error {
	s.log.Info("Starting Socket.IO server", "address", s.config.Address)
	s.server.Listen(s.config.Address, socketio.DefaultServerOptions())
	return nil
}

// Close closes the Socket.IO server.
func (s *Server) Close() error {
	s.log.Info("Closing Socket.IO server")
	done := make(chan error, 1)
	s.server.Close(func(err error) {
		done <- err
	})
	return <-done
}

// UserInfo contains authenticated user information.
type UserInfo = authn.Claims

// GetUserInfo extracts user info from socket data.
func GetUserInfo(s *socketio.Socket) *UserInfo {
	data := s.Data()
	if data == nil {
		return nil
	}
	if userInfo, ok := data.(*UserInfo); ok {
		return userInfo
	}
	return nil
}

// ExtractUserInfoFromToken verifies a short-lived IM/internal token and returns UserInfo.
func ExtractUserInfoFromToken(token string) *UserInfo {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil
	}
	claims, err := authn.DefaultInternalTokenCodec().Verify(token)
	if err != nil || claims.SubjectType != authn.SubjectUser || claims.UserID <= 0 || claims.TenantID <= 0 || claims.ExpiresAt.IsZero() {
		return nil
	}
	return &claims
}

// ExtractUserInfoFromHeaders extracts user info from HTTP headers.
// 优先校验可信内部令牌头 X-Internal-Token，再回退到网关注入的身份头。
func ExtractUserInfoFromHeaders(headers map[string]any) *UserInfo {
	h := socketHeaders(headers)
	if internalToken := strings.TrimSpace(h.Get(authn.HeaderInternalToken)); internalToken != "" {
		return ExtractUserInfoFromToken(internalToken)
	}
	claims, ok, err := authn.ClaimsFromHeaders(h)
	if err != nil || !ok || claims.SubjectType != authn.SubjectUser || claims.TenantID <= 0 || claims.ExpiresAt.IsZero() {
		return nil
	}
	return &claims
}

type socketHeaders map[string]any

func (headers socketHeaders) Get(name string) string {
	for key, value := range headers {
		if !strings.EqualFold(key, name) {
			continue
		}
		switch typed := value.(type) {
		case string:
			return typed
		case []string:
			// 重复身份头没有明确语义；拼接成无效值，让统一解析器拒绝握手。
			return strings.Join(typed, "\x00")
		default:
			return "\x00"
		}
	}
	return ""
}

func (headers socketHeaders) Keys() []string {
	keys := make([]string, 0, len(headers))
	for key := range headers {
		keys = append(keys, key)
	}
	return keys
}

func (headers socketHeaders) Values(name string) []string {
	for key, value := range headers {
		if !strings.EqualFold(key, name) {
			continue
		}
		switch typed := value.(type) {
		case string:
			return []string{typed}
		case []string:
			return append([]string(nil), typed...)
		default:
			return []string{"\x00"}
		}
	}
	return nil
}
