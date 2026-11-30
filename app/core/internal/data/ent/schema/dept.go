package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Dept holds the schema definition for the Dept entity.
type Dept struct {
	ent.Schema
}

// Annotations of the Dept.
func (Dept) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "dept"},
		schema.Comment("部门表"),
	}
}

// Fields of the Dept.
func (Dept) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("部门ID"),
		field.Int64("tenant_id").Default(0).Comment("租户ID"),
		field.Int64("pid").Default(0).Comment("父部门ID"),
		field.String("name").Comment("部门名称"),
		field.String("code").Default("").Comment("部门编码"),
		field.String("type").Default("").Comment("部门类型"),
		field.String("leader").Default("").Comment("负责人"),
		field.String("phone").Default("").Comment("联系电话"),
		field.String("email").Default("").Comment("邮箱"),
		field.Int("level").Default(0).Comment("关系树等级"),
		field.String("tree").Default("").Comment("关系树"),
		field.Int("sort").Default(0).Comment("排序"),
		field.Int("status").Default(1).Comment("部门状态"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Dept.
func (Dept) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
		index.Fields("pid"),
		index.Fields("status"),
	}
}
