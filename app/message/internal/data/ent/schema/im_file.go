package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/message/internal/data/ent/schema/mixin"
)

// IMFile holds the schema for the IM file uploads.
type IMFile struct {
	ent.Schema
}

// Annotations of the IMFile.
func (IMFile) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "im_files"},
	}
}

// Mixin of the IMFile.
func (IMFile) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the IMFile.
func (IMFile) Fields() []ent.Field {
	return []ent.Field{
		field.String("file_id").
			Unique().
			NotEmpty().
			Comment("文件唯一标识"),
		field.String("filename").
			NotEmpty().
			MaxLen(255).
			Comment("文件名"),
		field.String("content_type").
			NotEmpty().
			MaxLen(100).
			Comment("内容类型"),
		field.Int64("size").
			Positive().
			Comment("文件大小（字节）"),
		field.String("storage_url").
			NotEmpty().
			MaxLen(500).
			Comment("存储路径"),
		field.String("storage_provider").
			NotEmpty().
			MaxLen(50).
			Default("s3").
			Comment("存储提供商: s3/minio"),
		field.Int64("uploader_id").
			Positive().
			Comment("上传者ID"),
		field.Int64("conversation_id").
			Positive().
			Comment("所属会话ID"),
		field.Bool("is_deleted").
			Default(false).
			Comment("是否已删除"),
		field.Time("expires_at").
			Nillable().
			Optional().
			Comment("过期时间"),
	}
}

// Indexes of the IMFile.
func (IMFile) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("file_id").Unique(),
		index.Fields("tenant_id", "conversation_id"),
		index.Fields("tenant_id", "uploader_id"),
		index.Fields("expires_at"),
	}
}
