package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Tenant holds the schema definition for the Tenant entity.
type Tenant struct {
	ent.Schema
}

// Annotations of the Tenant.
func (Tenant) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant"},
		schema.Comment("租户表"),
	}
}

// Fields of the Tenant.
func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("租户ID"),
		field.String("name").Unique().MaxLen(100).Comment("租户名称"),
		field.String("slug").Unique().MaxLen(50).Comment("租户标识"),
		field.String("logo").Default("").Optional().Comment("租户Logo"),
		field.Int("type").Default(1).Comment("租户类型: 1企业 2个人"),
		field.Int("status").Default(1).Comment("状态: 1正常 2暂停 3删除"),
		field.Int("max_users").Default(100).Comment("最大用户数"),
		field.Int("max_storage").Default(10).Comment("最大存储空间(GB)"),
		field.Time("expire_at").Optional().Nillable().Comment("过期时间"),
		// 独立数据库配置字段（大企业支持）
		field.String("db_driver").Default("").Optional().MaxLen(20).Comment("数据库驱动: mysql, postgres"),
		field.String("db_host").Default("").Optional().MaxLen(255).Comment("数据库主机地址"),
		field.Int("db_port").Default(0).Optional().Comment("数据库端口"),
		field.String("db_name").Default("").Optional().MaxLen(100).Comment("数据库名称"),
		field.String("db_user").Default("").Optional().MaxLen(100).Comment("数据库用户名"),
		field.String("db_password").Default("").Optional().MaxLen(255).Sensitive().Comment("数据库密码"),
		field.String("db_ssl_mode").Default("").Optional().MaxLen(20).Comment("SSL模式: disable, require, verify-ca, verify-full"),
		field.Int("db_pool_max_open").Default(50).Optional().Comment("连接池最大打开连接数"),
		field.Int("db_pool_max_idle").Default(10).Optional().Comment("连接池最大空闲连接数"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the Tenant.
func (Tenant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("slug").Unique(),
		index.Fields("status"),
	}
}
