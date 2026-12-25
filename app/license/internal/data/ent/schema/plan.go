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

// Plan 发卡预设 / 未来自助付费套餐表。
type Plan struct {
	ent.Schema
}

func (Plan) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "plans"},
		schema.Comment("发卡预设/付费套餐表"),
	}
}

func (Plan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

func (Plan) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable(),
		field.Int64("product_id").Comment("所属应用 ID"),
		field.String("name").MaxLen(64).NotEmpty().Comment("方案名"),
		field.String("kind").MaxLen(32).NotEmpty().Comment("trial | subscription | usage | perpetual"),
		field.Int32("duration_days").Default(0).Comment("有效天数(0=永久)"),
		field.Int32("max_machines").Default(1).Comment("最大设备数(0=不限)"),
		field.Int32("max_uses").Default(0).Comment("按件/次数配额(0=不限)"),
		field.JSON("features", []string{}).Default([]string{}).Comment("默认功能权益数组"),
		field.Int32("price_cents").Default(0).Comment("预留：未来自助付费价格(分)"),
		field.Int16("status").Default(1).Comment("1=上架 2=下架"),
	}
}

func (Plan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("product", Product.Type).
			Ref("plans").
			Field("product_id").
			Unique().
			Required(),
		edge.To("licenses", License.Type),
	}
}

func (Plan) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("product_id", "status"),
	}
}
