package mixin

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
)

// TenantMixin 租户字段 mixin，包含 tenant_id 及索引
type TenantMixin struct {
	mixin.Schema
}

// Fields 定义租户字段
func (TenantMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").
			Default(0).
			Comment("租户ID"),
	}
}

// Indexes 定义租户索引
func (TenantMixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id"),
	}
}
