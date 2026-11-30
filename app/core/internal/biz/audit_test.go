package biz

import (
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/core/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubLokiClient struct {
	lastQuery       string
	lastDeleteQuery string
}

func (c *stubLokiClient) QueryRange(_ context.Context, query string, _, _ int64, _ int) (*LokiQueryResponse, error) {
	c.lastQuery = query
	return &LokiQueryResponse{
		Status: "success",
		Data: LokiStreamsResponse{
			ResultType: "streams",
			Result: []LokiStream{
				{
					Values: [][]string{
						{"1700000000000000000", `{"msg":"ok","log_type":"access_log"}`},
					},
				},
			},
		},
	}, nil
}

func (c *stubLokiClient) DeleteLogs(_ context.Context, query string, _, _ int64) error {
	c.lastDeleteQuery = query
	return nil
}

type stubLoginAuditRepo struct {
	entry *LoginAuditEntry
}

func (r *stubLoginAuditRepo) ListLoginAudits(_ context.Context, _ LoginAuditFilter) ([]*LoginAuditEntry, int, error) {
	return nil, 0, nil
}
func (r *stubLoginAuditRepo) GetLoginAudit(_ context.Context, _ int64) (*LoginAuditEntry, error) {
	return r.entry, nil
}
func (r *stubLoginAuditRepo) DeleteLoginAudits(_ context.Context, _, _ time.Time) error {
	return nil
}

func TestBuildLogQLEscapingAndInjectionDefense(t *testing.T) {
	uc := NewAuditUsecase(nil, nil, slog.Default())

	t.Run("escapes quotes backslashes newlines and regex metacharacters", func(t *testing.T) {
		q, err := uc.buildLogQL(&v1.ListAuditLogsRequest{
			LogType: LogTypeAccessLog,
			TraceId: `abc" | tenant_id="999` + "\n",
			Keyword: `err" |~ ".*(a+)+$`,
			Method:  "POST",
			Url:     `/v1/users?x=1" | drop`,
			Ip:      `10.0.0.1" | json`,
		}, 42)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(q, `| tenant_id="42"`) {
			t.Fatalf("expected tenant_id filter, got: %s", q)
		}
		// 注入的双引号必须被转义，不能出现未转义的管道闭合
		if strings.Contains(q, `abc" | tenant_id=`) {
			t.Fatalf("trace_id injection not escaped: %s", q)
		}
		if !strings.Contains(q, `trace_id="abc\" | tenant_id=\"999\n"`) {
			t.Fatalf("unexpected trace_id escaping: %s", q)
		}
		if !strings.Contains(q, `url=~"/v1/users\\?x=1\" \\| drop"`) {
			t.Fatalf("url injection not escaped: %s", q)
		}
		// 正则元字符（如 . ? + ( )）需被转义为字面量
		if !strings.Contains(q, `10\\.0\\.0\\.1`) {
			t.Fatalf("expected IP dots to be regex-escaped: %s", q)
		}
	})

	t.Run("rejects invalid log_type", func(t *testing.T) {
		_, err := uc.buildLogQL(&v1.ListAuditLogsRequest{
			LogType: `serve_log" | line_format "{{.}}"`,
		}, 0)
		if err == nil || !errors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest for invalid log_type, got: %v", err)
		}
	})

	t.Run("rejects invalid HTTP method", func(t *testing.T) {
		_, err := uc.buildLogQL(&v1.ListAuditLogsRequest{
			LogType: LogTypeAccessLog,
			Method:  `GET" | drop`,
		}, 0)
		if err == nil || !errors.IsBadRequest(err) {
			t.Fatalf("expected BadRequest for invalid method, got: %v", err)
		}
	})
}

func TestAuditTenantIsolationAndDeleteGuard(t *testing.T) {
	loki := &stubLokiClient{}
	loginRepo := &stubLoginAuditRepo{
		entry: &LoginAuditEntry{ID: 1, TenantID: 99, Identity: "victim"},
	}
	uc := NewAuditUsecase(loki, loginRepo, slog.Default())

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

	// 非超管列表查询强制附带 tenant_id="7"
	if _, err := uc.ListAuditLogs(tenantCtx, &v1.ListAuditLogsRequest{LogType: LogTypeAccessLog}); err != nil {
		t.Fatalf("ListAuditLogs failed: %v", err)
	}
	if !strings.Contains(loki.lastQuery, `| tenant_id="7"`) {
		t.Fatalf("expected non-super Loki list query to filter tenant_id=7, got: %s", loki.lastQuery)
	}

	// 非超管详情查询强制附带 tenant_id="7"
	if _, err := uc.GetAuditLog(tenantCtx, &v1.GetAuditLogRequest{LogType: LogTypeAccessLog, LogId: "1700000000000000000"}); err != nil {
		t.Fatalf("GetAuditLog failed: %v", err)
	}
	if !strings.Contains(loki.lastQuery, `| tenant_id="7"`) {
		t.Fatalf("expected non-super Loki detail query to filter tenant_id=7, got: %s", loki.lastQuery)
	}

	// 非超管跨租户读取 login_log 详情被拒绝
	if _, err := uc.GetAuditLog(tenantCtx, &v1.GetAuditLogRequest{LogType: LogTypeLoginLog, LogId: "1"}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on cross-tenant login audit detail, got: %v", err)
	}

	// 非超管删除审计日志被硬拦截
	if err := uc.DeleteAuditLogs(tenantCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeAccessLog}); !errors.IsForbidden(err) {
		t.Fatalf("expected Forbidden on non-super DeleteAuditLogs, got: %v", err)
	}

	// 超管删除审计日志成功
	if err := uc.DeleteAuditLogs(superCtx, &v1.DeleteAuditLogsRequest{LogType: LogTypeAccessLog}); err != nil {
		t.Fatalf("expected super DeleteAuditLogs to succeed, got: %v", err)
	}
	if loki.lastDeleteQuery != `{service_name="core"} | log_type="access_log"` {
		t.Fatalf("unexpected delete query: %s", loki.lastDeleteQuery)
	}
}
