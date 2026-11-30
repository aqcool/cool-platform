package server

import (
	"context"
	"log/slog"

	imbiz "github.com/aqcool/cool-platform/app/message/internal/biz/im"
	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/infra/socketio"
	"github.com/aqcool/cool-platform/app/message/internal/service"
	socketioserver "github.com/zishang520/socket.io/servers/socket/v3"
)

// NewSocketIOServer creates a new Socket.IO server.
func NewSocketIOServer(
	cfg *conf.SocketIO,
	db *conf.Data,
	imUsecase *imbiz.ImUsecase,
	enhUsecase *imbiz.IMEnhancementUsecase,
	logger *slog.Logger,
) (*socketio.Server, error) {
	// Build Socket.IO config
	socketioCfg := &socketio.Config{
		Address:        cfg.Address,
		EnablePresence: cfg.EnablePresence,
		EnableHistory:  cfg.EnableHistory,
		HistorySize:    int(cfg.HistorySize),
	}

	// Create Socket.IO server
	srv, err := socketio.NewServer(socketioCfg, logger)
	if err != nil {
		return nil, err
	}

	// Register event handlers
	handler := service.NewEventHandler(imUsecase, enhUsecase, logger)
	handler.Register(srv.Server())

	return srv, nil
}

// SocketIOServerWrapper wraps Socket.IO server for Kratos.
type SocketIOServerWrapper struct {
	server *socketio.Server
}

// NewSocketIOServerWrapper creates a new wrapper.
func NewSocketIOServerWrapper(server *socketio.Server) *SocketIOServerWrapper {
	return &SocketIOServerWrapper{server: server}
}

// Start starts the Socket.IO server.
func (w *SocketIOServerWrapper) Start(ctx context.Context) error {
	return w.server.Run()
}

// Stop stops the Socket.IO server.
func (w *SocketIOServerWrapper) Stop(ctx context.Context) error {
	return w.server.Close()
}

// Server returns the underlying Socket.IO server (for compatibility).
func (w *SocketIOServerWrapper) Server() *socketioserver.Server {
	return w.server.Server()
}
