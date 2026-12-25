package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

// AuditLog 许可证签发、导出、续期、吊销与迁移审计流水表。
type AuditLog struct {
	ent.Schema
}

func (AuditLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "audit_logs"},
		schema.Comment("许可证操作审计日志表"),
	}
}

func (AuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
	}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("license_id").Comment("关联许可证 ID"),
		field.Int64("actor_user_id").Default(0).Comment("操作人 IAM 用户 ID"),
		field.String("action").MaxLen(32).NotEmpty().Comment("issue | download_lic | renew | revoke | restore | suspend | migrate"),
		field.String("ip").MaxLen(64).Default("").Comment("操作 IP"),
		field.JSON("detail", map[string]any{}).Default(map[string]any{}).Comment("变更详情快照"),
		field.Time("created_at").Immutable().Default(time.Now).Comment("操作时间"),
	}
}

func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("license", License.Type).
			Ref("audit_logs").
			Field("license_id").
			Unique().
			Required(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("license_id", "created_at"),
		index.Fields("action", "created_at"),
	}
}
