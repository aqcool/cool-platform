package data

import (
	"context"
	stdsql "database/sql"
	"database/sql/driver"
	"errors"
	"slices"
	"strings"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	pkgmiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

type recordedSQL struct {
	query string
	args  []any
}

type recordingDriver struct {
	queries []recordedSQL
	execs   []recordedSQL
}

func (d *recordingDriver) Dialect() string { return dialect.Postgres }

func (d *recordingDriver) Close() error { return nil }

func (d *recordingDriver) Tx(context.Context) (dialect.Tx, error) {
	return nil, errors.New("tx not supported in recordingDriver")
}

func (d *recordingDriver) Query(_ context.Context, query string, args, v any) error {
	argSlice, _ := args.([]any)
	d.queries = append(d.queries, recordedSQL{
		query: query,
		args:  slices.Clone(argSlice),
	})
	if rows, ok := v.(*entsql.Rows); ok {
		rows.ColumnScanner = &emptyColumnScanner{}
	}
	return nil
}

func (d *recordingDriver) Exec(_ context.Context, query string, args, v any) error {
	argSlice, _ := args.([]any)
	d.execs = append(d.execs, recordedSQL{
		query: query,
		args:  slices.Clone(argSlice),
	})
	if res, ok := v.(*stdsql.Result); ok {
		*res = driver.RowsAffected(1)
	}
	return nil
}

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

func tenantUserCtx(tenantID int64, isSuper bool) context.Context {
	return authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "42",
		UserID:      42,
		TenantID:    tenantID,
		IsSuper:     isSuper,
	})
}

func TestTenantGuard_CreateAutoFillAndCrossTenantRejection(t *testing.T) {
	client, drv := newGuardedTestClient()
	ctx := tenantUserCtx(1001, false)

	// 未显式设置 tenant_id 时自动填充上下文租户 ID。
	_, err := client.Agent.Create().SetID(1).SetName("agent-a").Save(ctx)
	if err != nil {
		t.Fatalf("expected create auto-fill to succeed, got %v", err)
	}
	if len(drv.execs) != 1 {
		t.Fatalf("expected 1 insert exec, got %d", len(drv.execs))
	}
	if !strings.Contains(drv.execs[0].query, `"tenant_id"`) {
		t.Fatalf("expected insert SQL to contain tenant_id, got %s", drv.execs[0].query)
	}
	if !slices.Contains(drv.execs[0].args, any(int64(1001))) {
		t.Fatalf("expected insert args to include tenant_id 1001, got %#v", drv.execs[0].args)
	}

	// 显式写入其他租户 ID 时被拦截拒绝且不触发底层 SQL。
	_, err = client.Agent.Create().SetID(2).SetTenantID(2002).SetName("agent-b").Save(ctx)
	if !errors.Is(err, ErrCrossTenantMutation) {
		t.Fatalf("expected ErrCrossTenantMutation, got %v", err)
	}
	if len(drv.execs) != 1 {
		t.Fatalf("expected rejected cross-tenant create not to hit driver, got %d execs", len(drv.execs))
	}
}

func TestTenantGuard_UpdateAndDeleteAppendTenantPredicate(t *testing.T) {
	client, drv := newGuardedTestClient()
	ctx := tenantUserCtx(1001, false)

	// 批量 Update 追加 tenant_id 过滤。
	if _, err := client.Agent.Update().SetName("updated").Save(ctx); err != nil {
		t.Fatalf("expected update to succeed, got %v", err)
	}
	if len(drv.execs) != 1 {
		t.Fatalf("expected 1 update exec, got %d", len(drv.execs))
	}
	if !strings.Contains(drv.execs[0].query, `"tenant_id" =`) {
		t.Fatalf("expected update SQL to enforce tenant_id predicate, got %s", drv.execs[0].query)
	}
	if !slices.Contains(drv.execs[0].args, any(int64(1001))) {
		t.Fatalf("expected update args to include tenant_id 1001, got %#v", drv.execs[0].args)
	}

	// 禁止 Update 篡改 tenant_id。
	if _, err := client.Agent.Update().SetTenantID(2002).Save(ctx); !errors.Is(err, ErrCrossTenantMutation) {
		t.Fatalf("expected ErrCrossTenantMutation on tenant reassignment, got %v", err)
	}

	// Delete 追加 tenant_id 过滤。
	if _, err := client.Agent.Delete().Exec(ctx); err != nil {
		t.Fatalf("expected delete to succeed, got %v", err)
	}
	if len(drv.execs) != 2 {
		t.Fatalf("expected 2 total execs, got %d", len(drv.execs))
	}
	if !strings.Contains(drv.execs[1].query, `"tenant_id" =`) {
		t.Fatalf("expected delete SQL to enforce tenant_id predicate, got %s", drv.execs[1].query)
	}
	if !slices.Contains(drv.execs[1].args, any(int64(1001))) {
		t.Fatalf("expected delete args to include tenant_id 1001, got %#v", drv.execs[1].args)
	}

	// DeleteOneID 同样追加 tenant_id 过滤。
	if err := client.Agent.DeleteOneID(99).Exec(ctx); err != nil {
		t.Fatalf("expected delete one to succeed, got %v", err)
	}
	if len(drv.execs) != 3 {
		t.Fatalf("expected 3 total execs, got %d", len(drv.execs))
	}
	if !strings.Contains(drv.execs[2].query, `"tenant_id" =`) {
		t.Fatalf("expected delete one SQL to enforce tenant_id predicate, got %s", drv.execs[2].query)
	}
	if !slices.Contains(drv.execs[2].args, any(int64(1001))) {
		t.Fatalf("expected delete one args to include tenant_id 1001, got %#v", drv.execs[2].args)
	}
}

func TestTenantGuard_QueryInterceptor(t *testing.T) {
	client, drv := newGuardedTestClient()
	ctx := tenantUserCtx(1001, false)

	if _, err := client.Workflow.Query().All(ctx); err != nil {
		t.Fatalf("expected query to succeed, got %v", err)
	}
	if len(drv.queries) != 1 {
		t.Fatalf("expected 1 select query, got %d", len(drv.queries))
	}
	if !strings.Contains(drv.queries[0].query, `"tenant_id" =`) {
		t.Fatalf("expected select SQL to enforce tenant_id predicate, got %s", drv.queries[0].query)
	}
	if !slices.Contains(drv.queries[0].args, any(int64(1001))) {
		t.Fatalf("expected select args to include tenant_id 1001, got %#v", drv.queries[0].args)
	}
}

func TestTenantGuard_SuperAdminAndSkipTenantScopeBypass(t *testing.T) {
	client, drv := newGuardedTestClient()

	// 超管跳过租户隔离，允许跨租户写入与全局查询。
	superCtx := tenantUserCtx(1001, true)
	if _, err := client.Agent.Create().SetID(10).SetTenantID(2002).SetName("super-agent").Save(superCtx); err != nil {
		t.Fatalf("expected super admin cross-tenant create to succeed, got %v", err)
	}
	if _, err := client.Agent.Query().All(superCtx); err != nil {
		t.Fatalf("expected super admin query to succeed, got %v", err)
	}
	if strings.Contains(drv.queries[0].query, `"tenant_id" =`) {
		t.Fatalf("expected super admin query not to inject tenant_id filter, got %s", drv.queries[0].query)
	}

	// SkipTenantScope 跳过租户隔离（后台维护任务路径）。
	skipCtx := pkgmiddleware.SkipTenantScope(tenantUserCtx(1001, false))
	if _, err := client.Agent.Create().SetID(11).SetTenantID(2002).SetName("bg-agent").Save(skipCtx); err != nil {
		t.Fatalf("expected SkipTenantScope cross-tenant create to succeed, got %v", err)
	}
	if _, err := client.Agent.Query().All(skipCtx); err != nil {
		t.Fatalf("expected SkipTenantScope query to succeed, got %v", err)
	}
	if strings.Contains(drv.queries[1].query, `"tenant_id" =`) {
		t.Fatalf("expected SkipTenantScope query not to inject tenant_id filter, got %s", drv.queries[1].query)
	}

	// 无租户上下文（后台系统路径）同样放行。
	if _, err := client.Agent.Query().All(context.Background()); err != nil {
		t.Fatalf("expected background query to succeed, got %v", err)
	}
	if strings.Contains(drv.queries[2].query, `"tenant_id" =`) {
		t.Fatalf("expected background query not to inject tenant_id filter, got %s", drv.queries[2].query)
	}
}
