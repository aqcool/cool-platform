package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/schema/mixin"
)

// ChatFlowRoleConfig holds the schema definition for the ChatFlowRoleConfig entity.
type ChatFlowRoleConfig struct {
	ent.Schema
}

// Annotations of the ChatFlowRoleConfig.
func (ChatFlowRoleConfig) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "chat_flow_role_config"},
	}
}

// Mixin of the ChatFlowRoleConfig.
func (ChatFlowRoleConfig) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the ChatFlowRoleConfig.
func (ChatFlowRoleConfig) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("配置ID"),
		field.Int64("workflow_id").Comment("工作流ID"),
		field.String("name").Comment("角色名称"),
		field.String("description").Default("").Optional().Comment("角色描述"),
		field.String("version").Default("").Optional().Comment("版本"),
		field.String("avatar_uri").Default("").Optional().Comment("头像URI"),
		field.String("opening_message").Default("").Optional().Comment("开场白"),
		field.Text("suggested_questions_json").Default("").Optional().Comment("建议问题(JSON)"),
		field.String("background_image_uri").Default("").Optional().Comment("背景图URI"),
		field.Text("audio_config_json").Default("").Optional().Comment("音频配置(JSON)"),
		field.Text("user_input_config_json").Default("").Optional().Comment("用户输入配置(JSON)"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Int64("connector_id").Default(0).Optional().Comment("发布渠道ID"),
	}
}

// Edges of the ChatFlowRoleConfig.
func (ChatFlowRoleConfig) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("workflow", Workflow.Type).
			Ref("chatflow_role_config").
			Field("workflow_id").
			Required().
			Unique(),
	}
}

// Indexes of the ChatFlowRoleConfig.
func (ChatFlowRoleConfig) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "workflow_id"),
	}
}