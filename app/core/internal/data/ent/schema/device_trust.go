package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// DeviceTrust holds the schema definition for the DeviceTrust entity.
type DeviceTrust struct {
	ent.Schema
}

// Annotations of the DeviceTrust.
func (DeviceTrust) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "device_trust"},
		schema.Comment("设备信任表"),
	}
}

// Fields of the DeviceTrust.
func (DeviceTrust) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("主键"),
		field.Int64("user_id").Comment("用户ID"),
		field.String("device_name").Default("").Comment("设备名称（用户自定义）"),
		field.String("ip_address").Comment("IP地址"),
		field.String("user_agent").Comment("User-Agent"),
		field.Int("trust_level").Default(1).Comment("信任等级: 1-低 2-中 3-高"),
		field.Time("last_used_at").Default(time.Now).Comment("最后使用时间"),
		field.Time("expires_at").Comment("过期时间（30天）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
	}
}

// Indexes of the DeviceTrust.
func (DeviceTrust) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("user_id", "ip_address", "user_agent").Unique(),
		index.Fields("expires_at"),
	}
}
