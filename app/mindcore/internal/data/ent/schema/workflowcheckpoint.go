package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/pkg/mixin"
)

// WorkflowCheckpoint stores one trpc-agent-go StateGraph checkpoint tuple.
// It is runtime state rather than an audit/event record and is intentionally
// kept separate from trpc session history.
type WorkflowCheckpoint struct {
	ent.Schema
}

// Annotations of the WorkflowCheckpoint.
func (WorkflowCheckpoint) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow_checkpoint"},
		schema.Comment("工作流图检查点"),
	}
}

// Mixin of the WorkflowCheckpoint.
func (WorkflowCheckpoint) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
	}
}

// Fields of the WorkflowCheckpoint.
func (WorkflowCheckpoint) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("内部ID"),
		field.Int64("workflow_id").Default(0).Comment("Workflow资产ID"),
		field.Int64("execution_id").Default(0).Comment("工作流执行ID"),
		field.String("definition_hash").Default("").Comment("不可变定义哈希"),
		field.String("lineage_id").NotEmpty().Comment("trpc graph lineage"),
		field.String("checkpoint_namespace").Default("").Comment("trpc graph checkpoint namespace"),
		field.String("checkpoint_id").NotEmpty().Comment("trpc graph checkpoint ID"),
		field.String("parent_checkpoint_id").Default("").Comment("父检查点ID"),
		field.JSON("checkpoint", json.RawMessage{}).Comment("完整Checkpoint快照"),
		field.JSON("metadata", json.RawMessage{}).Comment("CheckpointMetadata"),
		field.JSON("pending_writes", json.RawMessage{}).Comment("PendingWrite数组"),
		field.Time("checkpoint_ts").Comment("trpc checkpoint时间"),
		field.Int64("revision").Default(0).Comment("PendingWrite乐观锁版本"),
	}
}

// Indexes of the WorkflowCheckpoint.
func (WorkflowCheckpoint) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "lineage_id", "checkpoint_namespace", "checkpoint_id").Unique(),
		index.Fields("tenant_id", "execution_id"),
		index.Fields("tenant_id", "lineage_id", "checkpoint_namespace", "checkpoint_ts"),
	}
}
