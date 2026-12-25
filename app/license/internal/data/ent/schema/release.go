package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/aqcool/cool-platform/pkg/mixin"
)

// Release 软件版本与产物分发表（Phase 2 对接 pkg/storage 预留）。
type Release struct {
	ent.Schema
}

func (Release) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "releases"},
		schema.Comment("软件版本与产物分发表"),
	}
}

func (Release) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Release) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("product_id").Comment("所属应用 ID"),
		field.String("version").MaxLen(64).NotEmpty().Comment("SemVer 版本号"),
		field.String("channel").MaxLen(32).Default("stable").Comment("stable | beta | rc"),
		field.String("platform").MaxLen(32).NotEmpty().Comment("darwin | linux | windows"),
		field.String("arch").MaxLen(32).NotEmpty().Comment("amd64 | arm64"),
		field.String("object_key").MaxLen(512).NotEmpty().Comment("pkg/storage 对象存储 Key"),
		field.String("filename").MaxLen(255).NotEmpty().Comment("安装包文件名"),
		field.Int64("size_bytes").Default(0).Comment("文件大小(字节)"),
		field.String("sha256").MaxLen(64).NotEmpty().Comment("SHA-256 校验值"),
		field.JSON("required_features", []string{}).Default([]string{}).Comment("升级所需功能权益"),
		field.Text("changelog").Default("").Comment("更新日志(Markdown)"),
		field.Int16("status").Default(1).Comment("1=草稿 2=已发布 3=已撤回"),
		field.Time("published_at").Optional().Nillable().Comment("发布时间"),
	}
}

func (Release) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("product", Product.Type).
			Ref("releases").
			Field("product_id").
			Unique().
			Required(),
	}
}

func (Release) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("product_id", "version", "platform", "arch").Unique(),
	}
}
