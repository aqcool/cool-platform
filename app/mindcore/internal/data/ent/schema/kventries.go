package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// KVEntries holds the schema definition for the KVEntries entity.
type KVEntries struct {
	ent.Schema
}

// Annotations of the KVEntries.
func (KVEntries) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "kv_entries"},
	}
}

// Mixin of the KVEntries.
func (KVEntries) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the KVEntries.
func (KVEntries) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("KV条目ID"),
		field.String("namespace").Default("").Comment("命名空间"),
		field.String("key_data").Comment("键"),
		field.Text("value_data").Default("").Optional().Comment("值"),
		field.Time("expires_at").Optional().Nillable().Comment("过期时间"),
	}
}

// Indexes of the KVEntries.
func (KVEntries) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "namespace", "key_data").Unique(),
		index.Fields("namespace"),
	}
}
