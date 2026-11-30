package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// SingleAgentPublish holds the schema definition for the SingleAgentPublish entity.
type SingleAgentPublish struct {
	ent.Schema
}

// Annotations of the SingleAgentPublish.
func (SingleAgentPublish) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "single_agent_publish"},
	}
}

// Mixin of the SingleAgentPublish.
func (SingleAgentPublish) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the SingleAgentPublish.
func (SingleAgentPublish) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("发布ID"),
		field.Int64("agent_id").Comment("Agent ID"),
		field.Int64("version_id").Comment("版本ID"),
		field.Int64("published_by").Default(0).Comment("发布者ID"),
		field.Time("published_at").Default(time.Now).Immutable().Comment("发布时间"),
		field.Int("status").Default(1).Comment("状态: 1已发布 2已下线"),
	}
}

// Indexes of the SingleAgentPublish.
func (SingleAgentPublish) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "agent_id"),
		index.Fields("version_id"),
	}
}
