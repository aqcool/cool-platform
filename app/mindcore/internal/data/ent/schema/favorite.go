package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

type Favorite struct{ ent.Schema }

func (Favorite) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "favorite"}, schema.Comment("用户资源收藏关系")}
}
func (Favorite) Mixin() []ent.Mixin { return []ent.Mixin{mixin.TimeMixin{}, mixin.TenantMixin{}} }
func (Favorite) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("user_id"),
		field.Enum("resource_type").Values("agent", "prompt_template", "skill", "knowledge"),
		field.Int64("resource_id"),
	}
}
func (Favorite) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id", "resource_type", "resource_id").Unique(),
		index.Fields("tenant_id", "user_id", "created_at"),
	}
}
