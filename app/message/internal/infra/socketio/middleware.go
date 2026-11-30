package socketio

import (
	"log/slog"
	"time"

	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// NamespaceAuthMiddleware creates authentication middleware for Socket.IO namespace.
// It extracts user information from gateway-injected HTTP headers.
func NamespaceAuthMiddleware(logger *slog.Logger) func(*socketio.Socket, func(*socketio.ExtendedError)) {
	return func(s *socketio.Socket, next func(*socketio.ExtendedError)) {
		// Extract user info from handshake headers
		handshake := s.Handshake()
		if handshake == nil {
			logger.Error("No handshake data available")
			next(socketio.NewExtendedError("authentication failed", map[string]any{"code": "AUTH_REQUIRED"}))
			return
		}

		// Convert headers to map
		headers := make(map[string]any)
		for k, v := range handshake.Headers {
			headers[k] = v
		}

		userInfo := ExtractUserInfoFromHeaders(headers)
		if userInfo == nil && handshake.Auth != nil {
			if rawToken, ok := handshake.Auth["token"].(string); ok {
				userInfo = ExtractUserInfoFromToken(rawToken)
			}
		}
		if userInfo == nil {
			logger.Error("Failed to extract user info from handshake")
			next(socketio.NewExtendedError("authentication failed", map[string]any{"code": "AUTH_REQUIRED"}))
			return
		}
		if !userInfo.ExpiresAt.After(time.Now()) {
			next(socketio.NewExtendedError("authentication expired", map[string]any{"code": "AUTH_EXPIRED"}))
			return
		}

		// Store user info in socket data
		s.SetData(userInfo)

		// JWT 由 Gateway 验证。长连接只消费可信到期时间，并沿用初始握手身份，
		// 不能因为 WebSocket 升级或后续 polling 请求携带新 Token 而延长旧会话。
		expiry := time.AfterFunc(time.Until(userInfo.ExpiresAt), func() {
			s.Enqueue(func() {
				_ = s.Emit("auth:expired")
				s.Disconnect(true)
			})
		})
		_ = s.Conn().Once("close", func(...any) { expiry.Stop() })
		_ = s.Once("disconnect", func(...any) { expiry.Stop() })
		// 定时器可能等待事件队列；到期后的新事件必须在派发前被拒绝。
		s.Use(func(_ []any, next func(error)) {
			if !userInfo.ExpiresAt.After(time.Now()) {
				next(ErrUnauthorized)
				return
			}
			next(nil)
		})

		logger.Info("Socket authenticated",
			"socket_id", s.Id(),
			"user_id", userInfo.UserID,
			"tenant_id", userInfo.TenantID,
		)

		// Continue to next middleware
		next(nil)
	}
}
