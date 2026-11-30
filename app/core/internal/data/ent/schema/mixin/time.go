package mixin

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// TimeMixin 时间字段 mixin，包含 created_at, updated_at, deleted_at
type TimeMixin struct {
	mixin.Schema
}

// Fields 定义时间字段
func (TimeMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("创建时间"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("更新时间"),
	}
}

// SoftDeleteMixin 软删除 mixin，包含 created_at, updated_at, deleted_at
type SoftDeleteMixin struct {
	mixin.Schema
}

// Fields 定义时间字段和软删除字段
func (SoftDeleteMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("创建时间"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("更新时间"),
		field.Time("deleted_at").
			Optional().
			Nillable().
			Comment("删除时间"),
	}
}

// StatusMixin 状态字段 mixin
type StatusMixin struct {
	mixin.Schema
}

// Fields 定义状态字段
func (StatusMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Int("status").
			Default(1).
			Comment("状态"),
	}
}

// RemarkMixin 备注字段 mixin
type RemarkMixin struct {
	mixin.Schema
}

// Fields 定义备注字段
func (RemarkMixin) Fields() []ent.Field {
	return []ent.Field{
		field.String("remark").
			Default("").
			Comment("备注"),
	}
}

// SortMixin 排序字段 mixin
type SortMixin struct {
	mixin.Schema
}

// Fields 定义排序字段
func (SortMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Int("sort").
			Default(0).
			Comment("排序"),
	}
}