package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TenantStorageConfig holds the schema definition for the TenantStorageConfig entity.
type TenantStorageConfig struct {
	ent.Schema
}

// Annotations of the TenantStorageConfig.
func (TenantStorageConfig) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "tenant_storage_config"},
	}
}

// Fields of the TenantStorageConfig.
func (TenantStorageConfig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("配置ID"),
		field.Int64("tenant_id").Unique().Comment("租户ID"),
		field.String("endpoint").MaxLen(255).Optional().Comment("S3 endpoint"),
		field.String("access_key").MaxLen(100).Optional().Comment("Access Key ID"),
		field.String("secret_key").MaxLen(100).Optional().Sensitive().Comment("Secret Access Key"),
		field.String("bucket").MaxLen(100).Optional().Comment("存储桶名称"),
		field.String("region").MaxLen(50).Optional().Comment("区域"),
		field.Bool("use_ssl").Default(false).Comment("是否使用 SSL"),
		field.Int32("upload_expire").Default(3600).Comment("上传预签名 URL 过期时间（秒）"),
		field.Int32("download_expire").Default(3600).Comment("下载预签名 URL 过期时间（秒）"),
		field.Bool("is_custom").Default(false).Comment("是否使用自定义配置（false 则使用系统默认配置）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the TenantStorageConfig.
func (TenantStorageConfig) Indexes() []ent.Index {
	return []ent.Index{
		// 唯一约束：每个租户只有一个存储配置
		index.Fields("tenant_id").Unique(),
	}
}