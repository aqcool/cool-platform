package middleware

import "log/slog"

type Option func(*options)

type options struct {
	logger *slog.Logger
}

func WithLogger(logger slog.Logger) Option {
	return func(o *options) {
		o.logger = &logger
	}
}
