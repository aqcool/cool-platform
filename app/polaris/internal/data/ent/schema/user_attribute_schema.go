package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// UserAttributeSchema 租户级自定义用户扩展属性元数据定义。
type UserAttributeSchema struct {
	ent.Schema
}

func (UserAttributeSchema) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "user_attribute_schemas"},
		schema.Comment("租户自定义用户属性定义表"),
	}
}

func (UserAttributeSchema) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("属性定义ID"),
		field.Int64("tenant_id").Immutable().Comment("所属租户ID"),
		field.String("key").MaxLen(64).Comment("属性键名（字母数字下划线）"),
		field.String("label").MaxLen(100).Comment("展示名称"),
		field.String("value_type").Default("string").MaxLen(32).Comment("类型: string/number/bool/enum/array"),
		field.Bool("required").Default(false).Comment("是否必填"),
		field.Bool("user_editable").Default(true).Comment("用户是否可在个人中心自行编辑"),
		field.String("oidc_claim").Default("").MaxLen(64).Comment("映射到的 OIDC Claim 名称（留空不映射）"),
		field.Strings("enum_options").Optional().Comment("枚举可选项"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

func (UserAttributeSchema) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("tenant_id", "key").Unique(),
	}
}
