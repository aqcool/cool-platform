package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// IMPresence holds the schema for user presence status.
type IMPresence struct {
	ent.Schema
}

// Annotations of the IMPresence.
func (IMPresence) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "im_presence"},
	}
}

// Mixin of the IMPresence.
func (IMPresence) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the IMPresence.
func (IMPresence) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id").
			Unique().
			Positive().
			Comment("用户ID"),
		field.String("status").
			NotEmpty().
			MaxLen(20).
			Default("offline").
			Comment("状态: online/offline/away/busy"),
		field.String("device").
			MaxLen(50).
			Optional().
			Nillable().
			Comment("设备类型"),
		field.Time("last_seen").
			Optional().
			Nillable().
			Comment("最后在线时间"),
	}
}

// Indexes of the IMPresence.
func (IMPresence) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id").Unique(),
		index.Fields("status"),
	}
}
