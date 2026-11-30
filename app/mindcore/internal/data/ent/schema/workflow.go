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

// Workflow holds the schema definition for the Workflow entity.
type Workflow struct {
	ent.Schema
}

// Annotations of the Workflow.
func (Workflow) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "workflow"},
	}
}

// Mixin of the Workflow.
func (Workflow) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.TimeMixin{},
		mixin.TenantMixin{},
		mixin.SoftDeleteMixin{},
	}
}

// Fields of the Workflow.
func (Workflow) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Unique().Immutable().Comment("工作流ID"),
		field.String("name").Comment("工作流名称"),
		field.String("description").Default("").Optional().Comment("工作流描述"),
		field.Int64("owner_id").Default(0).Comment("所有者ID"),
		field.Text("canvas").Default("").Optional().Comment("画布定义(JSON)"),
		field.Text("input_params").Default("").Optional().Comment("输入参数(JSON)"),
		field.Text("output_params").Default("").Optional().Comment("输出参数(JSON)"),
		field.Text("draft_definition").Default("").Optional().Comment("草稿定义(JSON)"),
		field.Int("current_version").Default(0).Comment("当前版本号"),
		field.Int32("status").Default(0).Comment("状态: 0未发布 1已发布"),
		field.String("flow_mode").Default("").Optional().Comment("流程模式: chatflow/workflow"),
		field.String("schema_type").Default("").Optional().Comment("Schema类型"),
		field.String("collaborator_mode").Default("").Optional().Comment("协作模式"),
		field.Int64("creator_id").Default(0).Comment("创建者ID"),
		field.Int64("author_id").Default(0).Comment("原作者ID"),
		field.Int64("app_id").Default(0).Optional().Comment("应用ID"),
		field.Int64("source_id").Default(0).Optional().Comment("源工作流ID"),
		field.String("content_type").Default("user").Comment("内容类型: user/official"),
		field.Int32("tag").Default(0).Optional().Comment("模板标签: 1=All, 2=Hot, 3=Information, 4=Music, 5=Picture, 6=UtilityTool, 7=Life, 8=Traval, 9=Network, 10=System, 11=Movie, 12=Office, 13=Shopping, 14=Education, 15=Health, 16=Social, 17=Entertainment, 18=Finance, 100=Hidden"),
		field.Int32("mode").Default(0).Comment("模式: 0workflow 3chatflow"),
		field.String("icon_uri").Default("").Optional().Comment("图标URI"),
		field.Int64("updater_id").Default(0).Optional().Comment("更新者ID"),
		field.String("latest_version").Default("").Optional().Comment("最新版本"),
		field.Int64("latest_version_ts").Default(0).Comment("最新版本时间戳"),
		field.Text("draft_input_params").Default("").Optional().Comment("草稿输入参数(JSON)"),
		field.Text("draft_output_params").Default("").Optional().Comment("草稿输出参数(JSON)"),
		field.String("commit_id").Default("").Optional().Comment("提交ID"),
		field.Bool("draft_modified").Default(true).Comment("草稿已修改"),
		field.Bool("draft_test_run_success").Default(false).Comment("草稿测试运行成功"),
	}
}

// Indexes of the Workflow.
func (Workflow) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "owner_id"),
		index.Fields("tenant_id", "status"),
	}
}

// Edges of the Workflow.
func (Workflow) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("release_records", AppReleaseRecord.Type),
		edge.To("chatflow_role_config", ChatFlowRoleConfig.Type),
		edge.To("chatflow_roles", ChatflowRole.Type),
		edge.To("executions", WorkflowExecution.Type),
	}
}
