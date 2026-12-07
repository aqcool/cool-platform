package biz

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
)

// Keycloak AdminEvent 兼容操作类型
const (
	AdminOperationCreate = "CREATE"
	AdminOperationUpdate = "UPDATE"
	AdminOperationDelete = "DELETE"
	AdminOperationAction = "ACTION"
)

// IAM 管理域资源类型
const (
	AdminResourceUser             = "USER"
	AdminResourceUserRoleMapping  = "USER_ROLE_MAPPING"
	AdminResourceUserSession      = "USER_SESSION"
	AdminResourceRole             = "ROLE"
	AdminResourceRolePermMapping  = "ROLE_PERMISSION_MAPPING"
	AdminResourceRoleInclusion    = "ROLE_INCLUSION"
	AdminResourceRoleMembership   = "ROLE_MEMBERSHIP"
	AdminResourcePermission       = "PERMISSION"
	AdminResourcePermissionGroup  = "PERMISSION_GROUP"
	AdminResourceGroup            = "GROUP"
	AdminResourceGroupMembership  = "GROUP_MEMBERSHIP"
	AdminResourceGroupRoleMapping = "GROUP_ROLE_MAPPING"
	AdminResourceOAuthClient      = "OAUTH_CLIENT"
	AdminResourceOAuthProvider    = "OAUTH_PROVIDER"
	AdminResourceAPIKey           = "API_KEY"
	AdminResourceTenant           = "TENANT"
	AdminResourceConfig           = "CONFIG"
)

// 审计多目标关联对象（借鉴 Okta System Log target[]）
type AuditTarget struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
}

// AdminEventRecord 描述一条 IAM 管理变更事件。
type AdminEventRecord struct {
	ID             int64
	TenantID       int64
	EventType      string
	OperationType  string
	ResourceType   string
	ActorID        int64
	ActorType      string
	ActorName      string
	TargetType     string
	TargetID       string
	TargetName     string
	Targets        []AuditTarget
	TargetRefs     string
	Outcome        string
	Summary        string
	Representation map[string]any
	IPAddress      string
	UserAgent      string
	TraceID        string
	CreatedAt      time.Time
}

// AdminEventFilter 定义管理审计事件查询条件。
type AdminEventFilter struct {
	Page          int
	PageSize      int
	ActorID       int64
	ResourceType  string
	OperationType string
	EventType     string
	TargetType    string
	TargetID      string
	Outcome       string
	IPAddress     string
	TraceID       string
	Keyword       string
	StartTime     time.Time
	EndTime       time.Time
}

// AdminEventRecorder 提供非阻塞异步写入管理审计事件的能力。
type AdminEventRecorder interface {
	RecordAsync(record *AdminEventRecord)
}

// AdminEventStore 定义 PostgreSQL admin_events 的持久化查询与清理接口。
type AdminEventStore interface {
	AdminEventRecorder
	ListAdminEvents(ctx context.Context, filter AdminEventFilter) ([]*AdminEventRecord, int, error)
	GetAdminEvent(ctx context.Context, id int64) (*AdminEventRecord, error)
	DeleteAdminEvents(ctx context.Context, start, end time.Time) error
}

var (
	auditRecorderMu      sync.RWMutex
	defaultAdminRecorder AdminEventRecorder
	defaultUserEventPub  event.Publisher
)

// SetDefaultAdminEventRecorder 注册进程级默认管理审计事件写入器。
func SetDefaultAdminEventRecorder(recorder AdminEventRecorder) {
	auditRecorderMu.Lock()
	defaultAdminRecorder = recorder
	auditRecorderMu.Unlock()
}

// SetDefaultUserEventPublisher 注册进程级默认用户安全事件发布器。
func SetDefaultUserEventPublisher(pub event.Publisher) {
	auditRecorderMu.Lock()
	defaultUserEventPub = pub
	auditRecorderMu.Unlock()
}

// RecordAdminEvent 从上下文自动补全操作人、租户、IP、UA、TraceID 并规范化多目标索引后异步落库。
func RecordAdminEvent(ctx context.Context, ev AdminEventRecord) {
	auditRecorderMu.RLock()
	recorder := defaultAdminRecorder
	auditRecorderMu.RUnlock()
	if recorder == nil {
		return
	}

	if claims, ok := authn.FromContext(ctx); ok {
		if ev.TenantID == 0 {
			ev.TenantID = claims.TenantID
		}
		if ev.ActorID == 0 {
			ev.ActorID = claims.UserID
		}
		if ev.ActorType == "" {
			if claims.SubjectType != "" {
				ev.ActorType = string(claims.SubjectType)
			} else {
				ev.ActorType = "user"
			}
		}
		if ev.ActorName == "" && claims.SubjectType != authn.SubjectUser && claims.SubjectID != "" {
			ev.ActorName = claims.SubjectID
		}
	}
	if ev.TenantID == 0 {
		ev.TenantID = middleware.GetTenantIDFromContext(ctx)
	}
	if ev.ActorType == "" {
		if ev.ActorID > 0 {
			ev.ActorType = "user"
		} else {
			ev.ActorType = "system"
		}
	}
	if ev.Outcome == "" {
		ev.Outcome = "success"
	}

	ip, ua := extractTransportInfo(ctx)
	if ev.IPAddress == "" {
		ev.IPAddress = ip
	}
	if ev.UserAgent == "" {
		ev.UserAgent = ua
	}
	if ev.TraceID == "" {
		ev.TraceID = traceIDFromContext(ctx)
	}
	if ev.CreatedAt.IsZero() {
		ev.CreatedAt = time.Now()
	}

	ev.TargetType = strings.ToLower(strings.TrimSpace(ev.TargetType))
	ev.TargetID = strings.TrimSpace(ev.TargetID)
	normalizedTargets, refs := normalizeAuditTargets(ev.TargetType, ev.TargetID, ev.TargetName, ev.Targets)
	ev.Targets = normalizedTargets
	ev.TargetRefs = refs

	recorder.RecordAsync(&ev)
}

func normalizeAuditTargets(primaryType, primaryID, primaryName string, extra []AuditTarget) ([]AuditTarget, string) {
	seen := make(map[string]int)
	targets := make([]AuditTarget, 0, len(extra)+1)

	appendTarget := func(t AuditTarget) {
		t.Type = strings.ToLower(strings.TrimSpace(t.Type))
		t.ID = strings.TrimSpace(t.ID)
		t.Name = strings.TrimSpace(t.Name)
		if t.Type == "" || t.ID == "" {
			return
		}
		key := t.Type + ":" + t.ID
		if idx, ok := seen[key]; ok {
			if targets[idx].Name == "" && t.Name != "" {
				targets[idx].Name = t.Name
			}
			return
		}
		seen[key] = len(targets)
		targets = append(targets, t)
	}

	if primaryType != "" && primaryID != "" {
		appendTarget(AuditTarget{Type: primaryType, ID: primaryID, Name: primaryName})
	}
	for _, t := range extra {
		appendTarget(t)
	}

	if len(targets) == 0 {
		return nil, ""
	}
	var b strings.Builder
	b.WriteByte('|')
	for _, t := range targets {
		b.WriteString(t.Type)
		b.WriteByte(':')
		b.WriteString(t.ID)
		b.WriteByte('|')
	}
	return targets, b.String()
}

// RecordUserSecurityEvent 向 session_events 发布结构化用户安全事件（改密、重置密码、联系信息修改、第三方绑定等）。
func RecordUserSecurityEvent(ctx context.Context, eventType event.EventType, userID, tenantID int64, identity string, metadata map[string]any) {
	auditRecorderMu.RLock()
	pub := defaultUserEventPub
	auditRecorderMu.RUnlock()
	if pub == nil {
		return
	}
	if tenantID == 0 {
		if claims, ok := authn.FromContext(ctx); ok && claims.TenantID > 0 {
			tenantID = claims.TenantID
		} else {
			tenantID = middleware.GetTenantIDFromContext(ctx)
		}
	}
	ip, ua := extractTransportInfo(ctx)
	evt := event.NewSessionEvent(eventType, 0, userID, tenantID).
		WithIdentity(identity).
		WithIPAddress(ip).
		WithUserAgent(ua).
		WithTraceID(traceIDFromContext(ctx))
	for k, v := range metadata {
		evt.WithMetadata(k, v)
	}
	_ = pub.PublishAsync(ctx, evt)
}

func maskAuditContact(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if at := strings.Index(s, "@"); at >= 0 {
		local := s[:at]
		domain := s[at:]
		if len(local) <= 1 {
			return "*" + domain
		}
		if len(local) == 2 {
			return local[:1] + "*" + domain
		}
		return local[:2] + "***" + domain
	}
	if len(s) >= 7 {
		return s[:3] + "****" + s[len(s)-4:]
	}
	if len(s) <= 2 {
		return "**"
	}
	return s[:1] + "***" + s[len(s)-1:]
}

func auditID(id int64) string {
	return strconv.FormatInt(id, 10)
}

func auditTarget(typ string, id int64, name string) AuditTarget {
	return AuditTarget{
		Type: typ,
		ID:   auditID(id),
		Name: name,
	}
}
