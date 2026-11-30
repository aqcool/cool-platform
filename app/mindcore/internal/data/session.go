package data

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"trpc.group/trpc-go/trpc-agent-go/event"
	"trpc.group/trpc-go/trpc-agent-go/session"
	sessioninmemory "trpc.group/trpc-go/trpc-agent-go/session/inmemory"
	sessionpostgres "trpc.group/trpc-go/trpc-agent-go/session/postgres"
)

type sessionRepo struct {
	session.Service
}

func (r *sessionRepo) AppendEvent(ctx context.Context, sess *session.Session, next *event.Event, options ...session.Option) error {
	if isDuplicateAdjacentTextEvent(sess, next) {
		return nil
	}
	return r.Service.AppendEvent(ctx, sess, next, options...)
}

func NewSessionRepo(c *conf.Data, logger *slog.Logger) (*sessionRepo, func(), error) {
	l := logger.With("module", "data/mindcore/session")
	if c != nil && c.Database != nil && strings.EqualFold(c.Database.Driver, "postgres") {
		svc, err := sessionpostgres.NewService(
			sessionpostgres.WithPostgresClientDSN(c.Database.Source),
			sessionpostgres.WithTablePrefix("mindcore_agent_"),
			sessionpostgres.WithSoftDelete(true),
		)
		if err != nil {
			return nil, nil, fmt.Errorf("create postgres session service: %w", err)
		}
		cleanup := func() {
			if err := svc.Close(); err != nil {
				l.Error(fmt.Sprintf("failed to close session service: %v", err))
			}
		}
		return &sessionRepo{Service: svc}, cleanup, nil
	}

	l.Warn("postgres database is not configured; using in-memory trpc session service")
	svc := sessioninmemory.NewSessionService()
	cleanup := func() {
		if err := svc.Close(); err != nil {
			l.Error(fmt.Sprintf("failed to close session service: %v", err))
		}
	}
	return &sessionRepo{Service: svc}, cleanup, nil
}

func isDuplicateAdjacentTextEvent(sess *session.Session, next *event.Event) bool {
	if sess == nil || next == nil || len(sess.Events) == 0 {
		return false
	}
	prev := sess.Events[len(sess.Events)-1]
	prevAuthor, prevContent := textEventAuthorContent(&prev)
	nextAuthor, nextContent := textEventAuthorContent(next)
	return prevAuthor != "" &&
		prevAuthor == nextAuthor &&
		strings.TrimSpace(prevContent) != "" &&
		prevContent == nextContent
}

func textEventAuthorContent(ev *event.Event) (string, string) {
	if ev == nil {
		return "", ""
	}
	content := ""
	if ev.Response != nil && len(ev.Response.Choices) > 0 {
		content = ev.Response.Choices[0].Message.Content
	}
	return strings.TrimSpace(ev.Author), strings.TrimSpace(content)
}
