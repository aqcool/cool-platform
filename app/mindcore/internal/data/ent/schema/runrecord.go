package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// RunRecord holds the schema definition for the RunRecord entity.
type RunRecord struct {
	ent.Schema
}

// Annotations of the RunRecord.
func (RunRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "run_record"},
	}
}

// Mixin of the RunRecord.
func (RunRecord) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the RunRecord.
func (RunRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("运行记录ID"),
		field.Int64("conversation_id").Comment("会话ID"),
		field.Int64("section_id").Comment("Section ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.String("user_id").Comment("用户ID"),
		field.Int32("source").Default(0).Comment("执行来源: 0=API"),
		field.String("status").Default("created").Comment("状态: created/in_progress/completed/failed/expired/cancelled/requires_action"),
		field.Int64("creator_id").Comment("创建者ID"),
		field.Int64("failed_at").Default(0).Comment("失败时间(毫秒)"),
		field.Text("last_error").Optional().Comment("错误信息"),
		field.Int64("completed_at").Default(0).Comment("完成时间(毫秒)"),
		field.Text("chat_request").Optional().Comment("原始请求"),
		field.Text("ext").Optional().Comment("扩展信息(JSON)"),
		field.Text("usage_json").Optional().Comment("Token使用量(JSON)"),
	}
}

// Edges of the RunRecord.
func (RunRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("run_records").
			Field("agent_id").
			Required().
			Unique(),
	}
}

// Indexes of the RunRecord.
func (RunRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "conversation_id"),
		index.Fields("tenant_id", "agent_id"),
		index.Fields("tenant_id", "user_id"),
		index.Fields("status"),
	}
}