package service

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"

	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	socketioinfra "github.com/aqcool/cool-platform/app/message/internal/infra/socketio"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

// EventHandler handles Socket.IO events.
type EventHandler struct {
	imUsecase  *imbiz.ImUsecase
	enhUsecase *imbiz.IMEnhancementUsecase
	log        *slog.Logger
}

// NewEventHandler creates a new event handler.
func NewEventHandler(
	imUsecase *imbiz.ImUsecase,
	enhUsecase *imbiz.IMEnhancementUsecase,
	logger *slog.Logger,
) *EventHandler {
	return &EventHandler{
		imUsecase:  imUsecase,
		enhUsecase: enhUsecase,
		log:        logger,
	}
}

// Register registers all event handlers on the Socket.IO server.
func (h *EventHandler) Register(server *socketio.Server) {
	// Handle connection event
	server.On("connection", h.onConnection)
}

// onConnection handles new socket connections.
func (h *EventHandler) onConnection(args ...any) {
	if len(args) == 0 {
		h.log.Error("No socket in connection event")
		return
	}

	socket, ok := args[0].(*socketio.Socket)
	if !ok {
		h.log.Error("Invalid socket type in connection event")
		return
	}

	// Get user info from socket data (set by AuthMiddleware)
	userInfo := socketioinfra.GetUserInfo(socket)
	if userInfo == nil {
		h.log.Error("No user info in socket data")
		socket.Disconnect(true)
		return
	}

	h.log.Info("Socket connected",
		"socket_id", socket.Id(),
		"user_id", userInfo.UserID,
		"tenant_id", userInfo.TenantID,
	)

	// Auto join user room
	userRoom := socketio.Room(fmt.Sprintf("user:%d", userInfo.UserID))
	socket.Join(userRoom)

	// Register event handlers
	// 初始 HTTP 请求在握手后即结束，业务上下文应绑定连接生命周期，并携带可信身份。
	ctx := middleware.WithTenantID(authn.NewContext(context.Background(), *userInfo), userInfo.TenantID)
	ctx, cancel := context.WithDeadline(ctx, userInfo.ExpiresAt)
	socket.Once("disconnect", func(...any) { cancel() })
	socket.On("message:send", h.onMessageSend(ctx, socket, userInfo))
	socket.On("typing:start", h.onTypingStart(ctx, socket, userInfo))
	socket.On("typing:stop", h.onTypingStop(ctx, socket, userInfo))
	socket.On("presence:update", h.onPresenceUpdate(ctx, socket, userInfo))
	socket.On("receipt:read", h.onReceiptRead(ctx, socket, userInfo))
	socket.On("subscribe:conversation", h.onSubscribeConversation(ctx, socket, userInfo))
	socket.On("unsubscribe:conversation", h.onUnsubscribeConversation(socket, userInfo))
	socket.On("disconnect", h.onDisconnect(socket, userInfo))
}

// onMessageSend handles message send event.
func (h *EventHandler) onMessageSend(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			socket.Emit("error", "message data required")
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			socket.Emit("error", "invalid message data")
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}
		content, _ := data["content"].(string)
		msgType, ok := readSocketInteger(socket, data, "type", false)
		if !ok {
			return
		}
		extra, _ := data["extra"].(string)
		replyToID, ok := readSocketInteger(socket, data, "reply_to_id", true)
		if !ok {
			return
		}

		msg, err := h.imUsecase.CreateMessageFromSocketIO(ctx, userInfo.TenantID, userInfo.UserID, conversationID, content, int(msgType), extra, replyToID)
		if err != nil {
			h.log.Error("Failed to create message", "err", err)
			socket.Emit("error", err.Error())
			return
		}

		// Broadcast to conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.To(room).Emit("message:new", map[string]any{
			"id":              msg.Id,
			"conversation_id": msg.ConversationId,
			"sender_id":       msg.SenderId,
			"content":         msg.Content,
			"type":            msg.Type,
			"extra":           msg.Extra,
			"reply_to_id":     msg.ReplyToId,
			"created_at":      msg.CreatedAt,
		})

		// Acknowledge to sender
		socket.Emit("message:ack", map[string]any{
			"message_id": msg.Id,
			"status":     "sent",
		})
	}
}

// onTypingStart handles typing start event.
func (h *EventHandler) onTypingStart(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}

		if err := h.enhUsecase.SendTyping(ctx, userInfo.UserID, conversationID, true); err != nil {
			h.log.Error("Failed to send typing indicator", "err", err)
			return
		}

		// Broadcast to conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.To(room).Emit("typing:start", map[string]any{
			"user_id":         userInfo.UserID,
			"conversation_id": conversationID,
		})
	}
}

// onTypingStop handles typing stop event.
func (h *EventHandler) onTypingStop(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}

		if err := h.enhUsecase.SendTyping(ctx, userInfo.UserID, conversationID, false); err != nil {
			h.log.Error("Failed to stop typing indicator", "err", err)
			return
		}

		// Broadcast to conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.To(room).Emit("typing:stop", map[string]any{
			"user_id":         userInfo.UserID,
			"conversation_id": conversationID,
		})
	}
}

// onPresenceUpdate handles presence update event.
func (h *EventHandler) onPresenceUpdate(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		status, _ := data["status"].(string)
		device, _ := data["device"].(string)

		if err := h.enhUsecase.UpdatePresence(ctx, userInfo.UserID, status, device); err != nil {
			h.log.Error("Failed to update presence", "err", err)
			return
		}

		// Broadcast to user room
		userRoom := socketio.Room(fmt.Sprintf("user:%d", userInfo.UserID))
		socket.To(userRoom).Emit("presence:update", map[string]any{
			"user_id": userInfo.UserID,
			"status":  status,
			"device":  device,
		})
	}
}

// onReceiptRead handles read receipt event.
func (h *EventHandler) onReceiptRead(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}
		lastMessageID, ok := readSocketInteger(socket, data, "last_message_id", false)
		if !ok {
			return
		}

		if err := h.enhUsecase.MarkAsRead(ctx, userInfo.UserID, conversationID, lastMessageID); err != nil {
			h.log.Error("Failed to mark messages as read", "err", err)
			return
		}

		// Broadcast to conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.To(room).Emit("receipt:read", map[string]any{
			"user_id":         userInfo.UserID,
			"conversation_id": conversationID,
			"last_message_id": lastMessageID,
		})
	}
}

// onSubscribeConversation handles conversation subscription event.
func (h *EventHandler) onSubscribeConversation(ctx context.Context, socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}

		isParticipant, err := h.imUsecase.IsParticipant(ctx, conversationID, userInfo.UserID)
		if err != nil {
			h.log.Error("Failed to check participant status", "err", err)
			socket.Emit("error", "failed to check participant status")
			return
		}

		if !isParticipant {
			socket.Emit("error", "not a participant")
			return
		}

		// Join conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.Join(room)

		socket.Emit("subscribe:ack", map[string]any{
			"conversation_id": conversationID,
			"status":          "joined",
		})
	}
}

// onUnsubscribeConversation handles conversation unsubscription event.
func (h *EventHandler) onUnsubscribeConversation(socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) == 0 {
			return
		}

		data, ok := args[0].(map[string]any)
		if !ok {
			return
		}

		conversationID, ok := readSocketInteger(socket, data, "conversation_id", false)
		if !ok {
			return
		}

		// Leave conversation room
		room := socketio.Room(fmt.Sprintf("conversation:%d", conversationID))
		socket.Leave(room)

		socket.Emit("unsubscribe:ack", map[string]any{
			"conversation_id": conversationID,
			"status":          "left",
		})
	}
}

// onDisconnect handles socket disconnect event.
func (h *EventHandler) onDisconnect(socket *socketio.Socket, userInfo *socketioinfra.UserInfo) func(...any) {
	return func(args ...any) {
		if len(args) > 0 {
			reason, ok := args[0].(string)
			if ok {
				h.log.Info("Socket disconnected",
					"socket_id", socket.Id(),
					"user_id", userInfo.UserID,
					"reason", reason,
				)
			}
		}
	}
}

// Socket.IO 的 JSON 数字被解析成 float64；ID 同时接受十进制字符串，避免
// 将浏览器传来的合法 ID 静默变成 0，或接受已丢失精度的大整数。
func readSocketInteger(socket *socketio.Socket, data map[string]any, field string, optional bool) (int64, bool) {
	value := data[field]
	if value == nil && optional {
		return 0, true
	}
	var id int64
	var valid bool
	switch value := value.(type) {
	case string:
		parsed, err := strconv.ParseInt(value, 10, 64)
		id, valid = parsed, err == nil
	case float64:
		if value >= 0 && value <= 9007199254740991 && math.Trunc(value) == value {
			id, valid = int64(value), true
		}
	}
	if valid && (id > 0 || optional && id == 0) {
		return id, true
	}
	_ = socket.Emit("message:error", map[string]any{"message": "invalid " + field})
	return 0, false
}
