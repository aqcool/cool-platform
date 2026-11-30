package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// Database holds the schema definition for the Database entity.
type Database struct {
	ent.Schema
}

// Annotations of the Database.
func (Database) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "databases"},
	}
}

// Fields of the Database.
func (Database) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("数据库ID"),
		field.String("name").MaxLen(255).Comment("数据源名称"),
		field.String("type").MaxLen(64).Comment("类型 (mysql, postgresql)"),
		field.String("host").MaxLen(255).Default("").Optional().Comment("主机名/IP"),
		field.Int("port").Default(0).Comment("端口"),
		field.String("username").MaxLen(128).Default("").Optional().Comment("用户名"),
		field.String("password").MaxLen(255).Default("").Optional().Comment("密码 (加密)"),
		field.String("database").MaxLen(128).Default("").Optional().Comment("数据库名"),
		field.String("table_desc").Default("").Optional().Comment("数据表描述"),
		field.String("icon_uri").Default("").Optional().Comment("图标URI"),
		field.String("field_list_json").Default("[]").Comment("字段列表JSON"),
		field.String("records_json").Default("[]").Comment("数据记录JSON"),
		field.Int("rw_mode").Default(3).Comment("读写模式: 1单用户 2只读 3多用户"),
		field.Bool("prompt_disabled").Default(false).Comment("是否禁用Prompt调用"),
		field.Int("status").Default(1).Comment("状态: 1正常 2连通性异常 3已删除"),
	}
}

// Edges of the Database.
func (Database) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("agents", AgentToDatabase.Type),
	}
}

// Mixin of the Database.
func (Database) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TenantMixin{},
		mixin.TimeMixin{},
		mixin.SoftDeleteMixin{},
	}
}
