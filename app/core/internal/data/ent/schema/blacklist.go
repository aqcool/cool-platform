package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Blacklist holds the schema definition for the Blacklist entity.
type Blacklist struct {
	ent.Schema
}

// Annotations of the Blacklist.
func (Blacklist) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "blacklist"},
	}
}

// Fields of the Blacklist.
func (Blacklist) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("黑名单ID"),
		field.String("ip").Comment("IP地址"),
		field.String("remark").Default("").Comment("备注"),
		field.Int("status").Default(1).Comment("状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Blacklist.
func (Blacklist) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ip").Unique(),
		index.Fields("status"),
	}
}
