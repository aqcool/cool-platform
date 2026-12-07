package data

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/role"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

type recordedStatement struct {
	query string
	args  []any
}

type recordingDriver struct {
	stmts []recordedStatement
}

func (d *recordingDriver) Exec(_ context.Context, query string, args, v any) error {
	a, _ := args.([]any)
	d.stmts = append(d.stmts, recordedStatement{query: query, args: append([]any(nil), a...)})
	if res, ok := v.(*stdsql.Result); ok {
		*res = driver.RowsAffected(1)
	}
	return nil
}

func (d *recordingDriver) Query(_ context.Context, query string, args, v any) error {
	a, _ := args.([]any)
	d.stmts = append(d.stmts, recordedStatement{query: query, args: append([]any(nil), a...)})
	if rows, ok := v.(*sql.Rows); ok {
		rows.ColumnScanner = &emptyColumnScanner{}
	}
	return nil
}

func (d *recordingDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("tx not supported in recordingDriver")
}

func (d *recordingDriver) Close() error    { return nil }
func (d *recordingDriver) Dialect() string { return dialect.Postgres }

type emptyColumnScanner struct{}

func (*emptyColumnScanner) Close() error                               { return nil }
func (*emptyColumnScanner) ColumnTypes() ([]*stdsql.ColumnType, error) { return nil, nil }
func (*emptyColumnScanner) Columns() ([]string, error)                 { return nil, nil }
func (*emptyColumnScanner) Err() error                                 { return nil }
func (*emptyColumnScanner) Next() bool                                 { return false }
func (*emptyColumnScanner) NextResultSet() bool                        { return false }
func (*emptyColumnScanner) Scan(...any) error                          { return nil }

func newGuardedTestClient() (*ent.Client, *recordingDriver) {
	drv := &recordingDriver{}
	client := ent.NewClient(ent.Driver(drv))
	registerTenantGuard(client)
	return client, drv
}

func containsArg(args []any, want int64) bool {
	for _, a := range args {
		if v, ok := a.(int64); ok && v == want {
			return true
		}
	}
	return false
}

func tenantUserCtx(tenantID int64, isSuper bool) context.Context {
	return authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1001",
		UserID:      1001,
		TenantID:    tenantID,
		IsSuper:     isSuper,
	})
}

func TestTenantGuard_CreateAutoFillAndRejectCrossTenant(t *testing.T) {
	t.Run("auto fills tenant_id when omitted", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		// recordingDriver 返回空行，ENT Create.Save 会在扫描返回 ID 时报 EOF/空行，但不影响断言拦截器与生成的 SQL
		_, _ = client.Role.Create().
			SetID(1).
			SetName("dev").
			SetKey("dev").
			Save(ctx)

		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		if !containsArg(drv.stmts[0].args, 42) {
			t.Fatalf("expected tenant_id=42 to be auto-filled in args %v (query: %s)", drv.stmts[0].args, drv.stmts[0].query)
		}
	})

	t.Run("auto fills tenant_id when explicitly zero", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, _ = client.Role.Create().
			SetID(2).
			SetTenantID(0).
			SetName("dev").
			SetKey("dev").
			Save(ctx)

		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		if !containsArg(drv.stmts[0].args, 42) {
			t.Fatalf("expected tenant_id=42 to replace 0 in args %v", drv.stmts[0].args)
		}
	})

	t.Run("rejects cross-tenant create", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, err := client.Role.Create().
			SetID(3).
			SetTenantID(99).
			SetName("evil").
			SetKey("evil").
			Save(ctx)

		if !errors.Is(err, ErrCrossTenantOperation) {
			t.Fatalf("expected ErrCrossTenantOperation, got %v", err)
		}
		if len(drv.stmts) != 0 {
			t.Fatalf("expected no SQL executed on cross-tenant rejection, got %d", len(drv.stmts))
		}
	})
}

func TestTenantGuard_UpdateAndDeleteInjectWhereP(t *testing.T) {
	t.Run("Update injects tenant_id predicate", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, err := client.Role.Update().
			Where(role.IDEQ(10)).
			SetName("updated").
			Save(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		stmt := drv.stmts[0]
		if !strings.Contains(stmt.query, `"tenant_id" =`) {
			t.Fatalf("expected tenant_id predicate in update query, got: %s", stmt.query)
		}
		if !containsArg(stmt.args, 42) {
			t.Fatalf("expected tenant_id=42 in args %v", stmt.args)
		}
	})

	t.Run("Update rejects cross-tenant tenant_id mutation", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, err := client.Role.Update().
			Where(role.IDEQ(10)).
			SetTenantID(99).
			Save(ctx)
		if !errors.Is(err, ErrCrossTenantOperation) {
			t.Fatalf("expected ErrCrossTenantOperation, got %v", err)
		}
		if len(drv.stmts) != 0 {
			t.Fatalf("expected no SQL executed, got %d", len(drv.stmts))
		}
	})

	t.Run("Delete injects tenant_id predicate", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, err := client.Role.Delete().
			Where(role.IDEQ(10)).
			Exec(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		stmt := drv.stmts[0]
		if !strings.Contains(stmt.query, `"tenant_id" =`) {
			t.Fatalf("expected tenant_id predicate in delete query, got: %s", stmt.query)
		}
		if !containsArg(stmt.args, 42) {
			t.Fatalf("expected tenant_id=42 in args %v", stmt.args)
		}
	})

	t.Run("DeleteOneID injects tenant_id predicate", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		err := client.Role.DeleteOneID(10).Exec(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		stmt := drv.stmts[0]
		if !strings.Contains(stmt.query, `"tenant_id" =`) {
			t.Fatalf("expected tenant_id predicate in delete-one query, got: %s", stmt.query)
		}
		if !containsArg(stmt.args, 42) {
			t.Fatalf("expected tenant_id=42 in args %v", stmt.args)
		}
	})
}

func TestTenantGuard_QueryInterceptor(t *testing.T) {
	t.Run("injects tenant_id on tenant-scoped table", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		_, err := client.Account.Query().All(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		stmt := drv.stmts[0]
		if !strings.Contains(stmt.query, `"tenant_id" =`) {
			t.Fatalf("expected tenant_id predicate in account query, got: %s", stmt.query)
		}
		if !containsArg(stmt.args, 42) {
			t.Fatalf("expected tenant_id=42 in args %v", stmt.args)
		}
	})

	t.Run("injects tenant_id on WebauthnCredential query", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		if _, err := client.WebauthnCredential.Query().All(ctx); err != nil {
			t.Fatalf("unexpected webauthn credential query error: %v", err)
		}
		if len(drv.stmts) != 1 {
			t.Fatalf("expected 1 SQL statement, got %d", len(drv.stmts))
		}
		stmt := drv.stmts[0]
		if !strings.Contains(stmt.query, `"tenant_id" =`) {
			t.Fatalf("expected tenant_id predicate in webauthn credential query, got: %s", stmt.query)
		}
		if !containsArg(stmt.args, 42) {
			t.Fatalf("expected tenant_id=42 in args %v", stmt.args)
		}
	})

	t.Run("skips global platform tables", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, false)

		if _, err := client.Permission.Query().All(ctx); err != nil {
			t.Fatalf("unexpected permission query error: %v", err)
		}
		if _, err := client.Tenant.Query().All(ctx); err != nil {
			t.Fatalf("unexpected tenant query error: %v", err)
		}
		if len(drv.stmts) != 2 {
			t.Fatalf("expected 2 SQL statements, got %d", len(drv.stmts))
		}
		for _, stmt := range drv.stmts {
			if strings.Contains(stmt.query, `"tenant_id" =`) {
				t.Fatalf("expected global table query without tenant_id predicate, got: %s", stmt.query)
			}
		}
	})
}

func TestTenantGuard_SkipAndSuperAdminBypass(t *testing.T) {
	t.Run("super admin bypasses create, update, delete and query", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := tenantUserCtx(42, true)

		_, _ = client.Role.Create().SetID(1).SetTenantID(99).SetName("cross").SetKey("cross").Save(ctx)
		if _, err := client.Role.Update().Where(role.IDEQ(1)).SetName("x").Save(ctx); err != nil {
			t.Fatalf("super admin update failed: %v", err)
		}
		if _, err := client.Role.Delete().Where(role.IDEQ(1)).Exec(ctx); err != nil {
			t.Fatalf("super admin delete failed: %v", err)
		}
		if _, err := client.Role.Query().All(ctx); err != nil {
			t.Fatalf("super admin query failed: %v", err)
		}

		if len(drv.stmts) != 4 {
			t.Fatalf("expected 4 SQL statements, got %d", len(drv.stmts))
		}
		if !containsArg(drv.stmts[0].args, 99) {
			t.Fatalf("expected super admin create to keep tenant_id=99, args=%v", drv.stmts[0].args)
		}
		for i := 1; i < len(drv.stmts); i++ {
			if strings.Contains(drv.stmts[i].query, `"tenant_id" =`) {
				t.Fatalf("expected super admin stmt[%d] without tenant_id predicate, got: %s", i, drv.stmts[i].query)
			}
		}
	})

	t.Run("SkipTenantScope bypasses create, update, delete and query", func(t *testing.T) {
		client, drv := newGuardedTestClient()
		ctx := pkgMiddleware.SkipTenantScope(tenantUserCtx(42, false))

		_, _ = client.Role.Create().SetID(1).SetTenantID(99).SetName("cross").SetKey("cross").Save(ctx)
		if _, err := client.Role.Update().Where(role.IDEQ(1)).SetName("x").Save(ctx); err != nil {
			t.Fatalf("skip scope update failed: %v", err)
		}
		if _, err := client.Role.Delete().Where(role.IDEQ(1)).Exec(ctx); err != nil {
			t.Fatalf("skip scope delete failed: %v", err)
		}
		if _, err := client.Role.Query().All(ctx); err != nil {
			t.Fatalf("skip scope query failed: %v", err)
		}

		if len(drv.stmts) != 4 {
			t.Fatalf("expected 4 SQL statements, got %d", len(drv.stmts))
		}
		if !containsArg(drv.stmts[0].args, 99) {
			t.Fatalf("expected SkipTenantScope create to keep tenant_id=99, args=%v", drv.stmts[0].args)
		}
		for i := 1; i < len(drv.stmts); i++ {
			if strings.Contains(drv.stmts[i].query, `"tenant_id" =`) {
				t.Fatalf("expected SkipTenantScope stmt[%d] without tenant_id predicate, got: %s", i, drv.stmts[i].query)
			}
		}
	})
}
