package data

import (
	"context"
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

var errDriverIntercepted = errors.New("driver call intercepted")

type recordedCall struct {
	op    string
	query string
	args  []any
}

type recordingDriver struct {
	calls []recordedCall
}

func (d *recordingDriver) Exec(_ context.Context, query string, args, _ any) error {
	var argSlice []any
	if s, ok := args.([]any); ok {
		argSlice = append([]any(nil), s...)
	}
	d.calls = append(d.calls, recordedCall{op: "exec", query: query, args: argSlice})
	return errDriverIntercepted
}

func (d *recordingDriver) Query(_ context.Context, query string, args, _ any) error {
	var argSlice []any
	if s, ok := args.([]any); ok {
		argSlice = append([]any(nil), s...)
	}
	d.calls = append(d.calls, recordedCall{op: "query", query: query, args: argSlice})
	return errDriverIntercepted
}

type recordingTx struct {
	drv *recordingDriver
}

func (t *recordingTx) Exec(ctx context.Context, query string, args, v any) error {
	return t.drv.Exec(ctx, query, args, v)
}

func (t *recordingTx) Query(ctx context.Context, query string, args, v any) error {
	return t.drv.Query(ctx, query, args, v)
}

func (t *recordingTx) Commit() error   { return nil }
func (t *recordingTx) Rollback() error { return nil }

func (d *recordingDriver) Tx(context.Context) (dialect.Tx, error) {
	return &recordingTx{drv: d}, nil
}

func (d *recordingDriver) Close() error { return nil }

func (d *recordingDriver) Dialect() string { return dialect.Postgres }

func (d *recordingDriver) reset() {
	d.calls = nil
}

func (d *recordingDriver) lastCall(t *testing.T) recordedCall {
	t.Helper()
	if len(d.calls) == 0 {
		t.Fatal("expected at least one driver call, got 0")
	}
	return d.calls[len(d.calls)-1]
}

func containsArg(args []any, target int64) bool {
	for _, a := range args {
		if v, ok := a.(int64); ok && v == target {
			return true
		}
	}
	return false
}

func newTenantUserCtx(tenantID int64, isSuper bool) context.Context {
	return authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "100",
		UserID:      100,
		TenantID:    tenantID,
		IsSuper:     isSuper,
	})
}

func TestTenantGuard_Create(t *testing.T) {
	drv := &recordingDriver{}
	client := ent.NewClient(ent.Driver(drv))
	attachTenantGuard(client)

	tenantCtx := newTenantUserCtx(42, false)

	t.Run("auto-fills tenant_id when omitted", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Create().
			SetID(1).
			SetName("doc.txt").
			Save(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id"`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id=42 in INSERT, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("auto-fills tenant_id when zero", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Create().
			SetID(2).
			SetTenantID(0).
			SetName("doc2.txt").
			Save(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id=42 in INSERT args, got %v", call.args)
		}
	})

	t.Run("rejects cross-tenant create before hitting db", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Create().
			SetID(3).
			SetTenantID(99).
			SetName("evil.txt").
			Save(tenantCtx)
		if !errors.Is(err, filebiz.ErrTenantIsolation) {
			t.Fatalf("expected ErrTenantIsolation, got %v", err)
		}
		if len(drv.calls) != 0 {
			t.Fatalf("expected 0 driver calls on rejected create, got %d", len(drv.calls))
		}
	})

	t.Run("allows super admin cross-tenant create", func(t *testing.T) {
		drv.reset()
		superCtx := newTenantUserCtx(42, true)
		_, err := client.File.Create().
			SetID(4).
			SetTenantID(99).
			SetName("admin.txt").
			Save(superCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !containsArg(call.args, 99) {
			t.Fatalf("expected tenant_id=99 preserved for super admin, args=%v", call.args)
		}
	})

	t.Run("allows SkipTenantScope cross-tenant create", func(t *testing.T) {
		drv.reset()
		skipCtx := pkgMiddleware.SkipTenantScope(tenantCtx)
		_, err := client.File.Create().
			SetID(5).
			SetTenantID(99).
			SetName("skip.txt").
			Save(skipCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !containsArg(call.args, 99) {
			t.Fatalf("expected tenant_id=99 preserved for SkipTenantScope, args=%v", call.args)
		}
	})
}

func TestTenantGuard_UpdateAndDelete(t *testing.T) {
	drv := &recordingDriver{}
	client := ent.NewClient(ent.Driver(drv))
	attachTenantGuard(client)

	tenantCtx := newTenantUserCtx(42, false)

	t.Run("Update appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Update().SetName("renamed.txt").Save(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in UPDATE, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("UpdateOneID appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.UpdateOneID(1001).SetName("renamed.txt").Save(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in UpdateOneID, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("Update rejects changing tenant_id to another tenant", func(t *testing.T) {
		drv.reset()
		_, err := client.File.UpdateOneID(1001).SetTenantID(99).Save(tenantCtx)
		if !errors.Is(err, filebiz.ErrTenantIsolation) {
			t.Fatalf("expected ErrTenantIsolation, got %v", err)
		}
		if len(drv.calls) != 0 {
			t.Fatalf("expected 0 driver calls on rejected update, got %d", len(drv.calls))
		}
	})

	t.Run("Delete appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Delete().Exec(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in DELETE, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("DeleteOneID appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		err := client.File.DeleteOneID(1001).Exec(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in DeleteOneID, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("SkipTenantScope and super admin bypass Delete predicate", func(t *testing.T) {
		for name, ctx := range map[string]context.Context{
			"skip":  pkgMiddleware.SkipTenantScope(tenantCtx),
			"super": newTenantUserCtx(42, true),
		} {
			t.Run(name, func(t *testing.T) {
				drv.reset()
				err := client.File.DeleteOneID(1001).Exec(ctx)
				if !errors.Is(err, errDriverIntercepted) {
					t.Fatalf("expected driver intercepted error, got %v", err)
				}
				call := drv.lastCall(t)
				if strings.Contains(call.query, `"tenant_id"`) {
					t.Fatalf("expected no tenant_id predicate for %s, query=%q", name, call.query)
				}
			})
		}
	})
}

func TestTenantGuard_Query(t *testing.T) {
	drv := &recordingDriver{}
	client := ent.NewClient(ent.Driver(drv))
	attachTenantGuard(client)

	tenantCtx := newTenantUserCtx(42, false)

	t.Run("Query All appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Query().All(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in SELECT, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("Query Count appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Query().Count(tenantCtx)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in COUNT, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("Get by ID appends tenant_id predicate", func(t *testing.T) {
		drv.reset()
		_, err := client.File.Get(tenantCtx, 1001)
		if !errors.Is(err, errDriverIntercepted) {
			t.Fatalf("expected driver intercepted error, got %v", err)
		}
		call := drv.lastCall(t)
		if !strings.Contains(call.query, `"tenant_id" = $`) || !containsArg(call.args, 42) {
			t.Fatalf("expected tenant_id predicate in Get, query=%q args=%v", call.query, call.args)
		}
	})

	t.Run("SkipTenantScope, super admin, and empty ctx bypass query predicate", func(t *testing.T) {
		for name, ctx := range map[string]context.Context{
			"skip":  pkgMiddleware.SkipTenantScope(tenantCtx),
			"super": newTenantUserCtx(42, true),
			"empty": context.Background(),
		} {
			t.Run(name, func(t *testing.T) {
				drv.reset()
				_, err := client.File.Query().All(ctx)
				if !errors.Is(err, errDriverIntercepted) {
					t.Fatalf("expected driver intercepted error, got %v", err)
				}
				call := drv.lastCall(t)
				if strings.Contains(call.query, "WHERE") {
					t.Fatalf("expected no WHERE tenant_id predicate for %s, query=%q", name, call.query)
				}
			})
		}
	})
}
