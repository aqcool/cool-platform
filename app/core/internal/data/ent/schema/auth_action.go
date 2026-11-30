package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AuthAction 认证流程扩展 Action
// 支持在登录前后、Token签发前后等触发点执行自定义逻辑
type AuthAction struct {
	ent.Schema
}

func (AuthAction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "auth_actions"},
	}
}

func (AuthAction) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("Action ID"),

		// 租户关联
		field.Int64("tenant_id").Default(0).Comment("租户ID，0=全局Action"),

		// Action 名称
		field.String("name").MaxLen(128).Comment("Action名称"),

		// Action 描述
		field.String("description").MaxLen(512).Optional().Nillable().Comment("Action描述"),

		// 触发点：pre_login/post_login/pre_token_issuance/post_logout
		field.String("trigger_point").MaxLen(64).Comment("触发点"),

		// 执行类型：http/webhook/script
		field.String("executor_type").MaxLen(32).Default("http").Comment("执行器类型"),

		// 执行配置（JSON格式）
		// HTTP: {"url": "https://...", "method": "POST", "headers": {}, "timeout": 30}
		// Webhook: {"url": "https://...", "secret": "...", "events": [...]}
		// Script: {"language": "lua", "code": "..."}
		field.Text("executor_config").Comment("执行器配置(JSON)"),

		// 条件表达式（可选，用于条件执行）
		// 示例：{"user.role": "admin", "tenant.id": {"$gt": 100}}
		field.Text("condition").Optional().Nillable().Comment("执行条件(JSON)"),

		// 失败策略：ignore/retry/abort
		field.String("failure_strategy").MaxLen(32).Default("ignore").Comment("失败策略"),

		// 重试次数
		field.Int32("retry_count").Default(0).Comment("重试次数"),

		// 超时时间（秒）
		field.Int32("timeout_seconds").Default(30).Comment("超时时间"),

		// 是否异步执行
		field.Bool("async_execution").Default(false).Comment("异步执行"),

		// 执行顺序（同一触发点按顺序执行）
		field.Int32("execution_order").Default(100).Comment("执行顺序"),

		// 状态：1=启用, 0=禁用
		field.Int32("status").Default(1).Comment("状态: 1=启用, 0=禁用"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),

		// 更新时间
		field.Time("updated_at").Default(nil).UpdateDefault(nil).Comment("更新时间"),

		// 创建者
		field.Int64("created_by").Optional().Nillable().Comment("创建者ID"),
	}
}

func (AuthAction) Indexes() []ent.Index {
	return []ent.Index{
		// 租户索引
		index.Fields("tenant_id"),
		// 触发点索引（用于快速查找）
		index.Fields("trigger_point", "status"),
		// 执行顺序索引
		index.Fields("trigger_point", "execution_order"),
	}
}

// ActionExecutionLog Action 执行日志
type ActionExecutionLog struct {
	ent.Schema
}

func (ActionExecutionLog) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "action_execution_logs"},
	}
}

func (ActionExecutionLog) Fields() []ent.Field {
	return []ent.Field{
		// 主键
		field.Int64("id").Unique().Immutable().Comment("日志ID"),

		// 关联 Action
		field.Int64("action_id").Immutable().Comment("Action ID"),

		// 触发点
		field.String("trigger_point").MaxLen(64).Immutable().Comment("触发点"),

		// 用户ID（可能为空）
		field.Int64("user_id").Optional().Nillable().Immutable().Comment("用户ID"),

		// 租户ID
		field.Int64("tenant_id").Default(0).Immutable().Comment("租户ID"),

		// 会话ID（可选）
		field.Int64("session_id").Optional().Nillable().Immutable().Comment("会话ID"),

		// 请求ID（用于追踪）
		field.String("request_id").MaxLen(64).Optional().Nillable().Immutable().Comment("请求ID"),

		// 输入数据（JSON格式，触发时的上下文）
		field.Text("input_data").Optional().Nillable().Immutable().Comment("输入数据(JSON)"),

		// 输出数据（JSON格式，执行结果）
		field.Text("output_data").Optional().Nillable().Immutable().Comment("输出数据(JSON)"),

		// 执行状态：success/failure/timeout/skipped
		field.String("status").MaxLen(32).Immutable().Comment("执行状态"),

		// 错误信息（失败时）
		field.String("error_message").MaxLen(1024).Optional().Nillable().Immutable().Comment("错误信息"),

		// 执行时长（毫秒）
		field.Int64("duration_ms").Default(0).Immutable().Comment("执行时长(ms)"),

		// 重试次数
		field.Int32("retry_count").Default(0).Immutable().Comment("实际重试次数"),

		// 创建时间
		field.Time("created_at").Immutable().Default(nil).Comment("创建时间"),
	}
}

func (ActionExecutionLog) Indexes() []ent.Index {
	return []ent.Index{
		// Action 索引
		index.Fields("action_id"),
		// 用户索引
		index.Fields("user_id"),
		// 时间索引（用于清理）
		index.Fields("created_at"),
		// 状态索引
		index.Fields("status", "created_at"),
	}
}