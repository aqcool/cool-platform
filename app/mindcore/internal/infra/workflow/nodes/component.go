package nodes

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/go-playground/validator/v10"
)

// ComponentDefinition is the single authoring and runtime contract for a
// workflow component. The same definition is used by the component catalog,
// validation and GraphAgent compilation.
type ComponentDefinition struct {
	Type        string
	DisplayName string
	Description string
	Category    string
	Icon        string
	Inputs      []ComponentInput
	Outputs     []ComponentOutput
	Executable  bool
}

type ComponentInput struct {
	Name            string
	DisplayName     string
	DataType        string
	Control         string
	DefaultValue    any
	Options         []string
	Required        bool
	Advanced        bool
	AllowConnection bool
	Multiple        bool
	Info            string
	ValidationTag   string
}

type ComponentFieldError struct {
	FieldPath string
	Rule      string
	Message   string
}

type ComponentOutput struct {
	Name         string
	DisplayName  string
	DataType     string
	GroupOutputs bool
}

func textInput(name, displayName, defaultValue string) ComponentInput {
	return ComponentInput{Name: name, DisplayName: displayName, DataType: "string", Control: "text", DefaultValue: defaultValue, AllowConnection: true}
}

func variableInput(name, displayName, dataType string, required bool) ComponentInput {
	return ComponentInput{Name: name, DisplayName: displayName, DataType: dataType, Control: "variable", Required: required, AllowConnection: true}
}

func output(name, displayName, dataType string) ComponentOutput {
	return ComponentOutput{Name: name, DisplayName: displayName, DataType: dataType}
}

func defaultComponentDefinitions() []ComponentDefinition {
	return []ComponentDefinition{
		{
			Type: "start", DisplayName: "开始", Description: "定义工作流输入", Category: "inputs", Icon: "play", Executable: true,
			Inputs:  []ComponentInput{{Name: "variables", DisplayName: "输入变量", DataType: "object", Control: "collection"}},
			Outputs: []ComponentOutput{output("input", "输入", "object")},
		},
		{
			Type: "end", DisplayName: "结束", Description: "输出工作流结果", Category: "outputs", Icon: "square", Executable: true,
			Inputs:  []ComponentInput{variableInput("output_variable", "输出变量", "any", true)},
			Outputs: []ComponentOutput{output("result", "结果", "any")},
		},
		{
			Type: "llm", DisplayName: "LLM", Description: "调用大语言模型生成内容", Category: "models", Icon: "bot", Executable: true,
			Inputs: []ComponentInput{
				{Name: "model_ref", DisplayName: "模型", DataType: "model", Control: "model", Required: true, ValidationTag: "required,modelref", Info: "从当前租户已启用的模型能力中选择"},
				{Name: "system_prompt", DisplayName: "系统提示词", DataType: "string", Control: "textarea", AllowConnection: true, Multiple: true},
				{Name: "user_prompt_template", DisplayName: "用户提示词", DataType: "string", Control: "textarea", Required: true, AllowConnection: true, Multiple: true},
				{Name: "enable_thinking", DisplayName: "模型思考", DataType: "boolean", Control: "switch", DefaultValue: false, Advanced: true},
				textInput("output_variable", "输出名称", "answer"),
				{Name: "temperature", DisplayName: "温度", DataType: "number", Control: "number", DefaultValue: 0.7, Advanced: true},
				{Name: "max_tokens", DisplayName: "最大 Token", DataType: "number", Control: "number", DefaultValue: 2000, Advanced: true},
			},
			Outputs: []ComponentOutput{output("response", "响应", "string")},
		},
		{
			Type: "agent", DisplayName: "Agent", Description: "使用模型自主规划并调用工具与技能", Category: "models", Icon: "bot", Executable: true,
			Inputs: []ComponentInput{
				{Name: "model_ref", DisplayName: "模型", DataType: "model", Control: "model", Required: true, ValidationTag: "required,modelref", Info: "从当前租户已启用的模型能力中选择"},
				{Name: "system_prompt", DisplayName: "系统提示词", DataType: "string", Control: "textarea", AllowConnection: true, Multiple: true},
				{Name: "user_prompt_template", DisplayName: "用户任务", DataType: "string", Control: "textarea", Required: true, AllowConnection: true, Multiple: true},
				{Name: "tools", DisplayName: "函数与工具", DataType: "array", Control: "collection", AllowConnection: true, Info: "选择 Agent 可调用的已授权函数或工具；留空时继承运行上下文能力"},
				{Name: "skills", DisplayName: "技能", DataType: "array", Control: "collection", AllowConnection: true, Info: "选择 Agent 可加载的技能；留空时继承运行上下文技能"},
				textInput("output_variable", "输出名称", "answer"),
				{Name: "temperature", DisplayName: "温度", DataType: "number", Control: "number", DefaultValue: 0.7, Advanced: true},
				{Name: "max_tokens", DisplayName: "最大 Token", DataType: "number", Control: "number", DefaultValue: 2000, Advanced: true},
				{Name: "max_iterations", DisplayName: "最大迭代次数", DataType: "number", Control: "number", DefaultValue: 5, Advanced: true},
			},
			Outputs: []ComponentOutput{output("response", "最终响应", "string")},
		},
		{
			Type: "prompt_template", DisplayName: "提示词模板", Description: "渲染可复用提示词", Category: "prompts", Icon: "message-square-text", Executable: true,
			Inputs:  []ComponentInput{textInput("template", "模板", ""), textInput("output_variable", "输出名称", "prompt")},
			Outputs: []ComponentOutput{output("text", "文本", "string")},
		},
		{
			Type: "knowledge_retrieval", DisplayName: "知识检索", Description: "从知识库检索内容", Category: "data", Icon: "book-open", Executable: true,
			Inputs:  []ComponentInput{{Name: "knowledge_id", DisplayName: "知识库", DataType: "resource", Control: "asset", Required: true}, variableInput("query_variable", "查询", "string", true), {Name: "top_k", DisplayName: "Top K", DataType: "number", Control: "number", DefaultValue: 5}},
			Outputs: []ComponentOutput{output("result", "检索结果", "array")},
		},
		{
			Type: "knowledge_indexer", DisplayName: "知识写入", Description: "将内容写入知识库", Category: "data", Icon: "book-open", Executable: true,
			Inputs:  []ComponentInput{{Name: "knowledge_id", DisplayName: "知识库", DataType: "resource", Control: "asset", Required: true}, variableInput("content_variable", "内容", "string", true), textInput("item_title", "内容标题", ""), textInput("output_variable", "输出名称", "index_result")},
			Outputs: []ComponentOutput{output("result", "写入结果", "object")},
		},
		{
			Type: "knowledge_deleter", DisplayName: "知识删除", Description: "删除知识内容", Category: "data", Icon: "book-open", Executable: true,
			Inputs:  []ComponentInput{{Name: "knowledge_id", DisplayName: "知识库", DataType: "resource", Control: "asset", Required: true}, {Name: "item_id", DisplayName: "文档", DataType: "resource", Control: "asset", Required: true}, textInput("output_variable", "输出名称", "delete_result")},
			Outputs: []ComponentOutput{output("result", "删除结果", "object")},
		},
		{
			Type: "condition", DisplayName: "条件分支", Description: "根据条件选择分支", Category: "logic", Icon: "git-branch", Executable: true,
			Inputs:  []ComponentInput{{Name: "conditions", DisplayName: "条件", DataType: "condition", Control: "condition-builder", Required: true, AllowConnection: true, Multiple: true}, textInput("default_branch", "默认分支", "else")},
			Outputs: []ComponentOutput{output("true", "满足条件", "control"), output("false", "不满足条件", "control")},
		},
		{
			Type: "http", DisplayName: "HTTP 请求", Description: "调用外部 HTTP API", Category: "tools", Icon: "globe", Executable: true,
			Inputs:  []ComponentInput{textInput("url", "URL", ""), {Name: "method", DisplayName: "方法", DataType: "string", Control: "select", DefaultValue: "GET", Options: []string{"GET", "POST", "PUT", "PATCH", "DELETE"}}, {Name: "headers", DisplayName: "请求头", DataType: "object", Control: "json-editor", AllowConnection: true}, {Name: "body", DisplayName: "请求体", DataType: "string", Control: "textarea", AllowConnection: true}, {Name: "timeout", DisplayName: "超时秒数", DataType: "number", Control: "number", DefaultValue: 30}, textInput("output_variable", "输出名称", "response")},
			Outputs: []ComponentOutput{output("response", "响应", "object")},
		},
		{
			Type: "variable_assign", DisplayName: "变量赋值", Description: "写入或转换变量", Category: "processing", Icon: "variable", Executable: true,
			Inputs:  []ComponentInput{{Name: "assignments", DisplayName: "赋值项", DataType: "any", Control: "collection", Required: true, AllowConnection: true, Multiple: true}},
			Outputs: []ComponentOutput{output("result", "结果", "any")},
		},
		{
			Type: "code", DisplayName: "代码执行", Description: "执行 Python 或 Bash 代码", Category: "tools", Icon: "code", Executable: true,
			Inputs:  []ComponentInput{{Name: "language", DisplayName: "语言", DataType: "string", Control: "select", DefaultValue: "python", Options: []string{"python", "bash"}}, {Name: "code", DisplayName: "代码", DataType: "string", Control: "code-editor", Required: true}, {Name: "input_variables", DisplayName: "输入变量", DataType: "object", Control: "json-editor", AllowConnection: true}, {Name: "output_variables", DisplayName: "输出变量", DataType: "array", Control: "collection", Required: true}, {Name: "timeout", DisplayName: "超时秒数", DataType: "number", Control: "number", DefaultValue: 30}},
			Outputs: []ComponentOutput{output("result", "结果", "object")},
		},
		{
			Type: "question_classifier", DisplayName: "问题分类", Description: "将输入分类到指定分支", Category: "models", Icon: "list-filter", Executable: true,
			Inputs:  []ComponentInput{variableInput("input_variable", "输入", "string", true), {Name: "classes", DisplayName: "分类", DataType: "array", Control: "collection", Required: true}, textInput("default_class", "默认分类", "")},
			Outputs: []ComponentOutput{output("class", "分类结果", "string"), output("route", "路由", "control")},
		},
		{
			Type: "sub_workflow", DisplayName: "子工作流", Description: "调用另一个工作流", Category: "flow_controls", Icon: "workflow", Executable: true,
			Inputs:  []ComponentInput{{Name: "workflow_id", DisplayName: "工作流", DataType: "resource", Control: "asset", Required: true}, {Name: "input_variables", DisplayName: "输入映射", DataType: "object", Control: "json-editor", AllowConnection: true}, {Name: "output_variables", DisplayName: "输出映射", DataType: "object", Control: "json-editor"}},
			Outputs: []ComponentOutput{output("result", "结果", "object")},
		},
		{
			Type: "text_processor", DisplayName: "文本处理", Description: "处理文本值", Category: "processing", Icon: "type", Executable: true,
			Inputs:  []ComponentInput{{Name: "operation", DisplayName: "操作", DataType: "string", Control: "select", DefaultValue: "template", Options: []string{"template", "join", "replace"}}, {Name: "template", DisplayName: "模板", DataType: "string", Control: "textarea", AllowConnection: true}, {Name: "input_variables", DisplayName: "输入变量", DataType: "array", Control: "variable", AllowConnection: true, Multiple: true}, textInput("separator", "分隔符", ""), textInput("search", "查找", ""), textInput("replacement", "替换", "")},
			Outputs: []ComponentOutput{output("text", "文本", "string")},
		},
		{
			Type: "json_stringify", DisplayName: "JSON 序列化", Description: "将数据序列化为 JSON", Category: "processing", Icon: "braces", Executable: true,
			Inputs: []ComponentInput{variableInput("input_variable", "输入", "any", true)}, Outputs: []ComponentOutput{output("json", "JSON", "string")},
		},
		{
			Type: "json_parser", DisplayName: "JSON 解析", Description: "将 JSON 解析为结构化数据", Category: "processing", Icon: "braces", Executable: true,
			Inputs: []ComponentInput{variableInput("input_variable", "输入", "string", true)}, Outputs: []ComponentOutput{output("data", "数据", "object")},
		},
		{
			Type: "plugin", DisplayName: "插件工具", Description: "调用已配置的插件工具", Category: "tools", Icon: "puzzle", Executable: true,
			Inputs: []ComponentInput{{Name: "plugin_id", DisplayName: "插件", DataType: "resource", Control: "asset", Required: true}, {Name: "tool_id", DisplayName: "工具", DataType: "resource", Control: "asset"}, {Name: "parameters", DisplayName: "参数", DataType: "object", Control: "json-editor", AllowConnection: true}}, Outputs: []ComponentOutput{output("result", "结果", "any")},
		},
		{
			Type: "database", DisplayName: "数据库", Description: "查询或修改结构化数据", Category: "tools", Icon: "database", Executable: true,
			Inputs: []ComponentInput{{Name: "database_id", DisplayName: "数据库", DataType: "resource", Control: "asset", Required: true}, {Name: "operation", DisplayName: "操作", DataType: "string", Control: "select", DefaultValue: "query", Options: []string{"query", "insert", "update", "delete"}}, {Name: "query", DisplayName: "查询", DataType: "string", Control: "textarea", AllowConnection: true}, {Name: "parameters", DisplayName: "参数", DataType: "object", Control: "json-editor", AllowConnection: true}}, Outputs: []ComponentOutput{output("result", "结果", "array")},
		},
		{
			Type: "variable_aggregator", DisplayName: "变量聚合", Description: "聚合多个分支变量", Category: "processing", Icon: "merge", Executable: true,
			Inputs: []ComponentInput{{Name: "variables", DisplayName: "变量", DataType: "any", Control: "collection", Required: true, AllowConnection: true, Multiple: true}}, Outputs: []ComponentOutput{output("result", "结果", "object")},
		},
		{
			Type: "loop", DisplayName: "循环", Description: "迭代执行循环体", Category: "flow_controls", Icon: "repeat", Executable: true,
			Inputs:  []ComponentInput{{Name: "loop_type", DisplayName: "循环类型", DataType: "string", Control: "select", DefaultValue: "for", Options: []string{"for", "forEach", "while"}}, variableInput("items_variable", "迭代集合", "array", false), variableInput("condition_variable", "兼容旧版初始条件", "boolean", false), variableInput("initial_condition_variable", "初始条件", "boolean", false), variableInput("loop_condition_variable", "循环体条件", "boolean", false), textInput("current_item_variable", "当前项变量", "loop_item"), {Name: "max_iterations", DisplayName: "最大迭代次数", DataType: "number", Control: "number", DefaultValue: 1000}},
			Outputs: []ComponentOutput{output("item", "当前项", "any"), output("index", "索引", "number"), output("done", "完成", "control")},
		},
		{Type: "break", DisplayName: "跳出循环", Description: "退出当前循环", Category: "flow_controls", Icon: "skip-forward", Executable: true, Outputs: []ComponentOutput{output("done", "完成", "control")}},
		{Type: "continue", DisplayName: "继续循环", Description: "继续下一次循环", Category: "flow_controls", Icon: "skip-back", Executable: true, Outputs: []ComponentOutput{output("next", "下一次", "control")}},
		{Type: "comment", DisplayName: "注释", Description: "画布说明", Category: "utilities", Icon: "sticky-note", Inputs: []ComponentInput{{Name: "content", DisplayName: "内容", DataType: "string", Control: "textarea"}}, Executable: false},
		{Type: "variable", DisplayName: "变量", Description: "画布变量说明", Category: "utilities", Icon: "variable", Inputs: []ComponentInput{textInput("name", "名称", "")}, Executable: false},
	}
}

func encodeDefault(value any) string {
	if value == nil {
		return ""
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func (r *Registry) Components() []ComponentDefinition {
	definitions := defaultComponentDefinitions()
	for i := range definitions {
		for j := range definitions[i].Inputs {
			input := &definitions[i].Inputs[j]
			if input.ValidationTag == "" && input.Required {
				input.ValidationTag = "required"
			}
			if input.ValidationTag == "" && len(input.Options) > 0 {
				input.ValidationTag = "oneof=" + strings.Join(input.Options, " ")
			}
			if definitions[i].Inputs[j].DefaultValue == nil {
				continue
			}
			// Normalize through JSON once so the HTTP/proto catalog and the
			// persisted template use identical scalar/list semantics.
			var normalized any
			if err := json.Unmarshal([]byte(encodeDefault(definitions[i].Inputs[j].DefaultValue)), &normalized); err == nil {
				definitions[i].Inputs[j].DefaultValue = normalized
			}
		}
	}
	sort.Slice(definitions, func(i, j int) bool { return definitions[i].Type < definitions[j].Type })
	return definitions
}

// ValidateComponentTemplate validates one Component template and returns
// field-level errors that can be rendered by both the API and the editor.
func (r *Registry) ValidateComponentTemplate(typeName string, template map[string]any) []ComponentFieldError {
	definition, ok := r.Component(typeName)
	if !ok {
		return []ComponentFieldError{{FieldPath: "component", Rule: "supported", Message: fmt.Sprintf("unsupported workflow component %q", typeName)}}
	}
	validate := validator.New(validator.WithRequiredStructEnabled())
	_ = validate.RegisterValidation("modelref", func(field validator.FieldLevel) bool {
		_, err := workflowruntime.ParseModelReference(field.Field().String())
		return err == nil
	})
	known := make(map[string]struct{}, len(definition.Inputs))
	var result []ComponentFieldError
	for _, input := range definition.Inputs {
		known[input.Name] = struct{}{}
		value, exists := template[input.Name]
		if !exists {
			value = nil
		}
		if input.ValidationTag == "" {
			continue
		}
		if err := validate.Var(value, input.ValidationTag); err != nil {
			if fieldErrors, ok := err.(validator.ValidationErrors); ok && len(fieldErrors) > 0 {
				fieldError := fieldErrors[0]
				result = append(result, ComponentFieldError{
					FieldPath: "template." + input.Name,
					Rule:      fieldError.Tag(),
					Message:   componentFieldErrorMessage(input, fieldError),
				})
				continue
			}
			result = append(result, ComponentFieldError{FieldPath: "template." + input.Name, Rule: "invalid", Message: err.Error()})
		}
	}
	for field := range template {
		if _, exists := known[field]; !exists {
			result = append(result, ComponentFieldError{FieldPath: "template." + field, Rule: "unknown", Message: fmt.Sprintf("unknown component field %q", field)})
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].FieldPath < result[j].FieldPath })
	return result
}

func componentFieldErrorMessage(input ComponentInput, fieldError validator.FieldError) string {
	label := input.DisplayName
	if label == "" {
		label = input.Name
	}
	switch fieldError.Tag() {
	case "required":
		return label + "不能为空"
	case "oneof":
		return fmt.Sprintf("%s必须是：%s", label, fieldError.Param())
	case "url":
		return label + "必须是有效 URL"
	case "modelref":
		return label + "必须选择当前租户能力集成中的模型"
	case "min", "gte":
		return fmt.Sprintf("%s不能小于%s", label, fieldError.Param())
	case "max", "lte":
		return fmt.Sprintf("%s不能大于%s", label, fieldError.Param())
	default:
		return fmt.Sprintf("%s不满足校验规则 %s", label, fieldError.Tag())
	}
}

func (r *Registry) Component(typeName string) (ComponentDefinition, bool) {
	for _, definition := range r.Components() {
		if definition.Type == NormalizeType(typeName) {
			return definition, true
		}
	}
	return ComponentDefinition{}, false
}
