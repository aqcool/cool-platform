package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// File holds the schema definition for the File entity.
type File struct {
	ent.Schema
}

// Annotations of the File.
func (File) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "file"},
	}
}

// Fields of the File.
func (File) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("资源ID"),
		field.Int64("tenant_id").Comment("租户ID"),
		field.String("type").Default("file").Comment("类型：folder 或 file"),
		field.Int64("parent_id").Default(0).Comment("父级ID，0表示根目录"),
		field.Int32("level").Default(0).Comment("层级深度"),
		field.String("tree").MaxLen(500).Default("").Comment("树路径"),
		field.String("name").MaxLen(255).Comment("名称"),
		field.String("ext").MaxLen(20).Optional().Comment("扩展名（文件特有）"),
		field.String("mime_type").MaxLen(100).Optional().Comment("MIME类型（文件特有）"),
		field.Int64("size").Default(0).Comment("大小"),
		field.String("bucket").MaxLen(100).Optional().Comment("存储桶（文件特有）"),
		field.String("object_key").MaxLen(500).Optional().Unique().Comment("对象键（文件特有）"),
		field.String("sha256").MaxLen(64).Optional().Comment("SHA256（文件特有）"),
		field.Int32("status").Default(0).Comment("状态：0 待上传，1 已上传"),
		field.Int32("biz_type").Default(1).Comment("业务类型：1 通用，2 头像，3 文档"),
		field.Int32("visibility").Default(1).Comment("可见性：1 私有，2 租户，3 公开"),
		field.Int64("uploaded_by").Optional().Comment("上传者（文件特有）"),
		field.Time("created_at").Default(time.Now).Immutable().Comment("创建时间"),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now).Comment("更新时间"),
	}
}

// Indexes of the File.
func (File) Indexes() []ent.Index {
	return []ent.Index{
		// 查询优化：按租户和父级查询
		index.Fields("tenant_id", "parent_id"),
		// 查询优化：按租户+父级+类型查询（最频繁的列表查询）
		index.Fields("tenant_id", "parent_id", "type"),
		// 查询优化：按租户和状态查询
		index.Fields("tenant_id", "status"),
		// 查询优化：按租户和上传者查询
		index.Fields("tenant_id", "uploaded_by"),
		// 唯一约束：同目录下名称唯一
		index.Fields("tenant_id", "parent_id", "name").Unique(),
		// 唯一约束：SHA256 唯一（用于去重）
		index.Fields("sha256").Unique(),
	}
}
