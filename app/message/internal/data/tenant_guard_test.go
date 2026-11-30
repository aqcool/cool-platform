package data

import (
	"context"
	stdsql "database/sql"
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/notification"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

type recordedSQL struct {
	query string
	args  []any
}

type recordingDriver struct {
	execs   []recordedSQL
	queries []recordedSQL
}

func (d *recordingDriver) Exec(_ context.Context, query string, args, v any) error {
	var argList []any
	if s, ok := args.([]any); ok {
		argList = append(argList, s...)
	}
	d.execs = append(d.execs, recordedSQL{query: query, args: argList})
	if res, ok := v.(*stdsql.Result); ok {
		*res = fakeSQLResult(1)
	}
	return nil
}

func (d *recordingDriver) Query(_ context.Context, query string, args, v any) error {
	var argList []any
	if s, ok := args.([]any); ok {
		argList = append(argList, s...)
	}
	d.queries = append(d.queries, recordedSQL{query: query, args: argList})
	return errors.New("stop-after-record")
}

func (d *recordingDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("tx not supported")
}

func (d *recordingDriver) Close() error { return nil }

func (d *recordingDriver) Dialect() string { return dialect.Postgres }

type fakeSQLResult int64

func (r fakeSQLResult) LastInsertId() (int64, error) { return int64(r), nil }
func (r fakeSQLResult) RowsAffected() (int64, error) { return int64(r), nil }

func newTestGuardedClient() (*ent.Client, *recordingDriver) {
	drv := &recordingDriver{}
	client := ent.NewClient(ent.Driver(drv))
	registerTenantGuard(client)
	return client, drv
}

func tenantUserCtx(tenantID int64, isSuper bool) context.Context {
	return authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "100",
		UserID:      100,
		TenantID:    tenantID,
		IsSuper:     isSuper,
	})
}

func containsArg(args []any, target int64) bool {
	for _, a := range args {
		if v, ok := a.(int64); ok && v == target {
			return true
		}
	}
	return false
}

func whereClause(query string) string {
	idx := strings.Index(query, " WHERE ")
	if idx < 0 {
		return ""
	}
	return query[idx:]
}

func TestTenantGuard_CreateAutoFillAndCrossTenantBlock(t *testing.T) {
	client, drv := newTestGuardedClient()
	ctx := tenantUserCtx(42, false)

	// 1. 未显式传 tenant_id 时自动填充上下文租户 ID
	_, err := client.Notification.Create().
		SetID(1).
		SetReceiverID(100).
		SetTitle("hello").
		SetContent("world").
		Save(ctx)
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	if len(drv.execs) != 1 {
		t.Fatalf("expected 1 insert exec, got %d", len(drv.execs))
	}
	if !containsArg(drv.execs[0].args, 42) {
		t.Fatalf("expected auto-filled tenant_id=42 in args, got %v (sql: %s)", drv.execs[0].args, drv.execs[0].query)
	}

	// 2. 跨租户 Create 应被直接拒绝且不触达数据库
	drv.execs = nil
	_, err = client.Notification.Create().
		SetID(2).
		SetTenantID(99).
		SetReceiverID(100).
		SetTitle("cross").
		SetContent("tenant").
		Save(ctx)
	if !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-tenant create, got %v", err)
	}
	if len(drv.execs) != 0 {
		t.Fatalf("expected 0 DB execs on cross-tenant create rejection, got %d", len(drv.execs))
	}
}

func TestTenantGuard_UpdateAndDeleteInjectTenantPredicate(t *testing.T) {
	client, drv := newTestGuardedClient()
	ctx := tenantUserCtx(42, false)

	// 1. Update 追加 tenant_id 过滤条件
	_, err := client.Notification.Update().
		Where(notification.IDEQ(10)).
		SetTitle("updated").
		Save(ctx)
	if err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if len(drv.execs) != 1 {
		t.Fatalf("expected 1 exec for update, got %d", len(drv.execs))
	}
	if !strings.Contains(whereClause(drv.execs[0].query), `"tenant_id" =`) || !containsArg(drv.execs[0].args, 42) {
		t.Fatalf("expected tenant_id=42 filter in update SQL, got sql=%q args=%v", drv.execs[0].query, drv.execs[0].args)
	}

	// 2. Update 试图修改为其他 tenant_id 应被拒绝
	drv.execs = nil
	_, err = client.Notification.Update().
		Where(notification.IDEQ(10)).
		SetTenantID(99).
		Save(ctx)
	if !errors.Is(err, authz.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for cross-tenant update, got %v", err)
	}
	if len(drv.execs) != 0 {
		t.Fatalf("expected 0 DB execs on cross-tenant update rejection, got %d", len(drv.execs))
	}

	// 3. Delete 追加 tenant_id 过滤条件
	_, err = client.Notification.Delete().
		Where(notification.IDEQ(10)).
		Exec(ctx)
	if err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if len(drv.execs) != 1 {
		t.Fatalf("expected 1 exec for delete, got %d", len(drv.execs))
	}
	if !strings.Contains(whereClause(drv.execs[0].query), `"tenant_id" =`) || !containsArg(drv.execs[0].args, 42) {
		t.Fatalf("expected tenant_id=42 filter in delete SQL, got sql=%q args=%v", drv.execs[0].query, drv.execs[0].args)
	}
}

func TestTenantGuard_QueryInjectsTenantPredicate(t *testing.T) {
	client, drv := newTestGuardedClient()
	ctx := tenantUserCtx(42, false)

	_, _ = client.Notification.Query().
		Where(notification.IDEQ(10)).
		All(ctx)

	if len(drv.queries) != 1 {
		t.Fatalf("expected 1 select query, got %d", len(drv.queries))
	}
	if !strings.Contains(whereClause(drv.queries[0].query), `"tenant_id" =`) || !containsArg(drv.queries[0].args, 42) {
		t.Fatalf("expected tenant_id=42 filter in select SQL, got sql=%q args=%v", drv.queries[0].query, drv.queries[0].args)
	}
}

func TestTenantGuard_SuperAdminAndSkipTenantScopeBypass(t *testing.T) {
	t.Run("super admin bypasses create and query guard", func(t *testing.T) {
		client, drv := newTestGuardedClient()
		ctx := tenantUserCtx(1, true)

		_, err := client.Notification.Create().
			SetID(1).
			SetTenantID(99).
			SetReceiverID(100).
			SetTitle("super").
			SetContent("admin").
			Save(ctx)
		if err != nil {
			t.Fatalf("unexpected super admin create error: %v", err)
		}
		if len(drv.execs) != 1 || !containsArg(drv.execs[0].args, 99) {
			t.Fatalf("expected super admin cross-tenant create to pass with tenant_id=99, got execs=%v", drv.execs)
		}

		drv.queries = nil
		_, _ = client.Notification.Query().Where(notification.IDEQ(10)).All(ctx)
		if len(drv.queries) != 1 {
			t.Fatalf("expected 1 select query, got %d", len(drv.queries))
		}
		if strings.Contains(whereClause(drv.queries[0].query), `"tenant_id"`) {
			t.Fatalf("expected super admin query not to inject tenant_id in WHERE, got sql=%q", drv.queries[0].query)
		}
	})

	t.Run("SkipTenantScope bypasses delete and query guard", func(t *testing.T) {
		client, drv := newTestGuardedClient()
		ctx := pkgMiddleware.SkipTenantScope(tenantUserCtx(42, false))

		_, err := client.Notification.Delete().Where(notification.IDEQ(10)).Exec(ctx)
		if err != nil {
			t.Fatalf("unexpected delete error: %v", err)
		}
		if len(drv.execs) != 1 || strings.Contains(whereClause(drv.execs[0].query), `"tenant_id"`) {
			t.Fatalf("expected SkipTenantScope delete not to inject tenant_id in WHERE, got execs=%v", drv.execs)
		}

		_, _ = client.Notification.Query().Where(notification.IDEQ(10)).All(ctx)
		if len(drv.queries) != 1 || strings.Contains(whereClause(drv.queries[0].query), `"tenant_id"`) {
			t.Fatalf("expected SkipTenantScope query not to inject tenant_id in WHERE, got queries=%v", drv.queries)
		}
	})
}
