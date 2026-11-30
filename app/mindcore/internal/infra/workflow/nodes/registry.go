package nodes

import (
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// StreamEmit pushes a stream event (type, content, nodeID, optional data).
type StreamEmit func(eventType, content, nodeID string, data ...map[string]any)

// Deps holds external providers for GraphAgent node executors.
type Deps struct {
	Providers *external.Providers
	Stream    StreamEmit
}

// Registry maps node type strings to executors.
type Registry struct {
	executors map[string]TypedExecutor
}

// NewRegistry builds the workflow executor registry for current MindCore runtime nodes.
func NewRegistry() *Registry {
	r := &Registry{executors: make(map[string]TypedExecutor)}

	register := func(types []string, exec TypedExecutor) {
		for _, t := range types {
			r.executors[t] = exec
		}
	}

	start := &StartExecutor{}
	end := &EndExecutor{}
	llm := &LLMExecutor{}
	agent := &AgentExecutor{}
	knowledge := &KnowledgeExecutor{}
	condition := &ConditionExecutor{}
	http := &HTTPExecutor{}
	assign := &VariableAssignExecutor{}
	code := &CodeExecutor{}
	classifier := &QuestionClassifierExecutor{}
	sub := &SubWorkflowExecutor{}
	text := &TextProcessorExecutor{}
	jsonStr := &JSONStringifyExecutor{}
	jsonParse := &JSONParserExecutor{}
	plugin := &PluginExecutor{}
	db := &DatabaseExecutor{}
	aggregator := &VariableAggregatorExecutor{}
	kIndexer := &KnowledgeIndexerExecutor{}
	kDeleter := &KnowledgeDeleterExecutor{}

	register([]string{"start"}, start)
	register([]string{"end"}, end)
	register([]string{"llm"}, llm)
	register([]string{"agent"}, agent)
	register([]string{"knowledge_retrieval"}, knowledge)
	register([]string{"condition"}, condition)
	register([]string{"http"}, http)
	register([]string{"variable_assign"}, assign)
	register([]string{"code"}, code)
	register([]string{"question_classifier"}, classifier)
	register([]string{"sub_workflow"}, sub)
	register([]string{"text_processor"}, text)
	register([]string{"prompt_template"}, text)
	register([]string{"json_stringify"}, jsonStr)
	register([]string{"json_parser"}, jsonParse)
	register([]string{"plugin"}, plugin)
	register([]string{"database"}, db)
	register([]string{"variable_aggregator"}, aggregator)
	register([]string{"knowledge_indexer"}, kIndexer)
	register([]string{"knowledge_deleter"}, kDeleter)

	return r
}

// Get returns an executor for node type (after NormalizeType).
func (r *Registry) Get(nodeType string) (TypedExecutor, error) {
	t := NormalizeType(nodeType)
	e, ok := r.executors[t]
	if !ok {
		return nil, fmt.Errorf("unsupported node type: %s", nodeType)
	}
	return e, nil
}

// SupportedTypes lists canonical executable types for validation.
func SupportedTypes() []string {
	return graph.AuthoringExecutableNodeTypes()
}

// AnnotationTypes are allowed on canvas but not executed.
func AnnotationTypes() map[string]bool {
	return map[string]bool{"comment": true, "variable": true}
}
