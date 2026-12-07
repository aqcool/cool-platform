package biz

import (
	"context"
	"log/slog"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubAuditRepo struct {
	loginEntry             *LoginAuditEntry
	adminRecord            *AdminEventRecord
	lastLoginTenantID      int64
	lastAdminTenantID      int64
	deletedLoginCount      int
	deletedAdminEventCount int
}

func (r *stubAuditRepo) ListLoginAudits(ctx context.Context, _ LoginAuditFilter) ([]*LoginAuditEntry, int, error) {
	r.lastLoginTenantID = middleware.GetTenantIDFromContext(ctx)
	return nil, 0, nil
}

func (r *stubAuditRepo) GetLoginAudit(_ context.Context, _ int64) (*LoginAuditEntry, error) {
	return r.loginEntry, nil
}

func (r *stubAuditRepo) DeleteLoginAudits(_ context.Context, _, _ time.Time) error {
	r.deletedLoginCount++
	return nil
}

func (r *stubAuditRepo) RecordAsync(_ *AdminEventRecord) {}

func (r *stubAuditRepo) ListAdminEvents(ctx context.Context, _ AdminEventFilter) ([]*AdminEventRecord, int, error) {
	r.lastAdminTenantID = middleware.GetTenantIDFromContext(ctx)
	return nil, 0, nil
}

func (r *stubAuditRepo) GetAdminEvent(_ context.Context, _ int64) (*AdminEventRecord, error) {
	return r.adminRecord, nil
}

func (r *stubAuditRepo) DeleteAdminEvents(_ context.Context, _, _ time.Time) error {
	r.deletedAdminEventCount++
	return nil
}

func TestAuditUsecaseRejectsUnsupportedLogTypes(t *testing.T) {
	uc := NewAuditUsecase(&stubAuditRepo{}, slog.Default())
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    1,
		IsSuper:     true,
	})

	for _, logType := range []string{"", "access_log", "serve_log", "unknown"} {
		if _, err := uc.ListAuditLogs(superCtx, &v1.ListAuditLogsRequest{LogType: logType}); !errors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest for ListAuditLogs(%q), got: %v", logType, err)
		}
		if _, err := uc.GetAuditLog(superCtx, &v1.GetAuditLogRequest{LogType: logType, LogId: "1"}); !errors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest for GetAuditLog(%q), got: %v", logType, err)
		}
		if err := uc.DeleteAuditLogs(superCtx, &v1.DeleteAuditLogsRequest{LogType: logType}); !errors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest for DeleteAuditLogs(%q), got: %v", logType, err)
		}
	}
}

func TestAuditTenantIsolationAndDeleteGuard(t *testing.T) {
	repo := &stubAuditRepo{
		loginEntry:  &LoginAuditEntry{ID: 1, TenantID: 99, Identity: "victim"},
		adminRecord: &AdminEventRecord{ID: 2, TenantID: 99, EventType: "dept.created"},
	}
	uc := NewAuditUsecase(repo, slog.Default())

	tenantCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "200",
		UserID:      200,
		TenantID:    7,
		IsSuper:     false,
	})
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    1,
		IsSuper:     true,
	})

	// 非超管列表查询强制附带当前租户 ID=7
	if _, err := uc.ListAuditLogs(tenantCtx, &v1.ListAuditLogsRequest{LogType: LogTypeAdminEvent}); err != nil {
		t.Fatalf("ListAuditLogs(admin_event) failed: %v", err)
	}
	if repo.lastAdminTenantID != 7 {
		t.Fatalf("expected non-super admin_event query tenant_id=7, got: %d", repo.lastAdminTenantID)
	}
	if _, err := uc.ListAuditLogs(tenantCtx, &v1.ListAuditLogsRequest{LogType: LogTypeLoginLog}); err != nil {
		t.Fatalf("ListAuditLogs(login_log) failed: %v", err)
	}
	if repo.lastLoginTenantID != 7 {
		t.Fatalf("expected non-super login_log query tenant_id=7, got: %d", repo.lastLoginTenantID)
	}

	// 非超管跨租户读取详情被拒绝
	if _, err := uc.GetAuditLog(tenantCtx, &v1.GetAuditLogRequest{LogType: LogTypeAdminEvent, LogId: "2"}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on cross-tenant admin_event detail, got: %v", err)
	}
	if _, err := uc.GetAuditLog(tenantCtx, &v1.GetAuditLogRequest{LogType: LogTypeLoginLog, LogId: "1"}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on cross-tenant login_log detail, got: %v", err)
	}

	// 非超管删除审计日志被硬拦截
	if err := uc.DeleteAuditLogs(tenantCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeAdminEvent}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on non-super DeleteAuditLogs(admin_event), got: %v", err)
	}
	if err := uc.DeleteAuditLogs(tenantCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeLoginLog}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on non-super DeleteAuditLogs(login_log), got: %v", err)
	}

	// 超管删除审计日志成功
	if err := uc.DeleteAuditLogs(superCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeAdminEvent}); err != nil {
		t.Fatalf("expected super DeleteAuditLogs(admin_event) to succeed, got: %v", err)
	}
	if err := uc.DeleteAuditLogs(superCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeLoginLog}); err != nil {
		t.Fatalf("expected super DeleteAuditLogs(login_log) to succeed, got: %v", err)
	}
	if repo.deletedAdminEventCount != 1 || repo.deletedLoginCount != 1 {
		t.Fatalf("unexpected delete counts: admin=%d login=%d", repo.deletedAdminEventCount, repo.deletedLoginCount)
	}
}
