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

// Machine 设备绑定与心跳表（Phase 2 在线校验与浮动心跳预留）。
type Machine struct {
	ent.Schema
}

func (Machine) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "machines"},
		schema.Comment("设备绑定与心跳表"),
	}
}

func (Machine) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

func (Machine) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("license_id").Comment("关联许可证 ID"),
		field.String("fingerprint").MaxLen(255).NotEmpty().Comment("客户端硬件指纹"),
		field.String("name").MaxLen(128).Default("").Comment("设备名/主机名"),
		field.String("platform").MaxLen(32).Default("").Comment("darwin | linux | windows"),
		field.String("arch").MaxLen(32).Default("").Comment("amd64 | arm64"),
		field.String("ip").MaxLen(64).Default("").Comment("最近上报 IP"),
		field.Int16("status").Default(1).Comment("1=已激活 2=已解绑"),
		field.Time("last_heartbeat_at").Optional().Nillable().Comment("最近心跳时间"),
	}
}

func (Machine) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("license", License.Type).
			Ref("machines").
			Field("license_id").
			Unique().
			Required(),
	}
}

func (Machine) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("license_id", "fingerprint").Unique(),
		index.Fields("last_heartbeat_at"),
	}
}
