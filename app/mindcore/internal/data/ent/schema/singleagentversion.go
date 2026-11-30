package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// SingleAgentVersion holds the schema definition for the SingleAgentVersion entity.
type SingleAgentVersion struct {
	ent.Schema
}

// Annotations of the SingleAgentVersion.
func (SingleAgentVersion) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "single_agent_version"},
	}
}

// Mixin of the SingleAgentVersion.
func (SingleAgentVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the SingleAgentVersion.
func (SingleAgentVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("版本ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("connector_id").Default(0).Comment("发布渠道ID，0=草稿/主版本轨"),
		field.Int("version_number").Comment("版本号"),
			field.String("version_name").Default("").Optional().Comment("语义化版本号，如 1.0.0"),
		field.Text("config_json").Default("").Optional().Comment("配置(JSON)"),
		field.String("change_log").Default("").Optional().Comment("变更日志"),
		field.Int64("published_by").Default(0).Comment("发布者ID"),
		field.Time("published_at").Default(time.Now).Immutable().Comment("发布时间"),
		field.Int("status").Default(1).Comment("状态: 1草稿 2已发布 3已下线"),
	}
}

// Edges of the SingleAgentVersion.
func (SingleAgentVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("agent", Agent.Type).
			Ref("versions").
			Field("agent_id").
			Required().
			Unique(),
	}
}

// Indexes of the SingleAgentVersion.
func (SingleAgentVersion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("agent_id", "connector_id", "version_number").Unique(),
		index.Fields("tenant_id", "agent_id", "connector_id", "version_name"),
	}
}
