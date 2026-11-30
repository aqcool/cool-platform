package mixin

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// SoftDeleteMixin 软删除字段 mixin，包含 deleted_at
type SoftDeleteMixin struct {
	mixin.Schema
}

// Fields 定义软删除字段
func (SoftDeleteMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("删除时间(软删除)"),
	}
}
