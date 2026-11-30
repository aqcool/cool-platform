package nodes

import (
	"context"
	"fmt"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/execute"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/graph"
)

// Executor runs a single workflow node.
type Executor interface {
	Execute(ctx context.Context, node *graph.Node, execCtx *execute.Context, deps *Deps) (*Result, error)
}

// StreamEmit pushes a stream event (type, content, nodeID).
type StreamEmit func(eventType, content, nodeID string)

// RunChainFunc executes nodes from startID until stopBeforeID is reached (loop body).
type RunChainFunc func(ctx context.Context, startID, stopBeforeID string) error

// Deps holds external providers and engine callbacks for node executors.
type Deps struct {
	Providers *external.Providers
	Stream    StreamEmit
	Graph     *graph.Graph
	RunChain  RunChainFunc
}

// Registry maps node type strings to executors.
type Registry struct {
	executors map[string]Executor
}

// NewRegistry builds the full workflow executor registry (VueFlow + Coze type aliases).
func NewRegistry() *Registry {
	r := &Registry{executors: make(map[string]Executor)}

	register := func(types []string, exec Executor) {
		for _, t := range types {
			r.executors[t] = exec
		}
	}

	start := &StartExecutor{}
	end := &EndExecutor{}
	llm := &LLMExecutor{}
	knowledge := &KnowledgeExecutor{}
	condition := &ConditionExecutor{}
	http := &HTTPExecutor{}
	assign := &VariableAssignExecutor{}
	code := &CodeExecutor{}
	loop := &LoopExecutor{}
	classifier := &QuestionClassifierExecutor{}
	sub := &SubWorkflowExecutor{}
	text := &TextProcessorExecutor{}
	jsonStr := &JSONStringifyExecutor{}
	jsonParse := &JSONParserExecutor{}
	plugin := &PluginExecutor{}
	db := &DatabaseExecutor{}
	question := &QuestionExecutor{}
	input := &InputExecutor{}
	output := &OutputExecutor{}
	comment := &CommentExecutor{}
	aggregator := &VariableAggregatorExecutor{}
	kIndexer := &KnowledgeIndexerExecutor{}
	kDeleter := &KnowledgeDeleterExecutor{}
	createConv := &CreateConversationExecutor{}
	convHist := &ConversationHistoryExecutor{}
	clearConv := &ClearConversationHistoryExecutor{}
	createMsg := &CreateMessageExecutor{}
	batch := &BatchExecutor{}
	brk := &BreakExecutor{}
	cont := &ContinueExecutor{}

	register([]string{"start", "Entry"}, start)
	register([]string{"end", "Exit"}, end)
	register([]string{"llm", "LLM"}, llm)
	register([]string{"knowledge_retrieval", "KnowledgeRetriever", "knowledge-retriever"}, knowledge)
	register([]string{"condition", "Selector"}, condition)
	register([]string{"http", "HTTPRequester"}, http)
	register([]string{"variable_assign", "VariableAssigner", "VariableAssignerWithinLoop", "set_variable"}, assign)
	register([]string{"code", "CodeRunner"}, code)
	register([]string{"loop", "Loop"}, loop)
	register([]string{"question_classifier", "IntentDetector"}, classifier)
	register([]string{"sub_workflow", "SubWorkflow"}, sub)
	register([]string{"text_processor", "TextProcessor"}, text)
	register([]string{"json_stringify", "JsonSerialization"}, jsonStr)
	register([]string{"json_parser", "JsonDeserialization"}, jsonParse)
	register([]string{"plugin", "Plugin"}, plugin)
	register([]string{"database", "DatabaseQuery", "DatabaseCustomSQL", "DatabaseInsert", "DatabaseUpdate", "DatabaseDelete"}, db)
	register([]string{"question", "QuestionAnswer"}, question)
	register([]string{"input", "InputReceiver"}, input)
	register([]string{"output", "OutputEmitter"}, output)
	register([]string{"comment", "Comment", "variable"}, comment)
	register([]string{"variable_aggregator", "VariableAggregator"}, aggregator)
	register([]string{"knowledge_indexer", "KnowledgeIndexer"}, kIndexer)
	register([]string{"knowledge_deleter", "KnowledgeDeleter"}, kDeleter)
	register([]string{"create_conversation", "CreateConversation"}, createConv)
	register([]string{"conversation_history", "ConversationHistory"}, convHist)
	register([]string{"clear_conversation_history", "ClearConversationHistory"}, clearConv)
	register([]string{"create_message", "CreateMessage"}, createMsg)
	register([]string{"batch", "Batch"}, batch)
	register([]string{"break", "Break"}, brk)
	register([]string{"continue", "Continue"}, cont)

	return r
}

// Get returns an executor for node type (after NormalizeType).
func (r *Registry) Get(nodeType string) (Executor, error) {
	t := NormalizeType(nodeType)
	e, ok := r.executors[t]
	if !ok {
		return nil, fmt.Errorf("unsupported node type: %s", nodeType)
	}
	return e, nil
}

// SupportedTypes lists canonical executable types for validation.
func SupportedTypes() []string {
	return []string{
		"start", "end", "llm", "knowledge_retrieval", "condition", "http", "variable_assign",
		"code", "loop", "question_classifier", "sub_workflow",
		"text_processor", "json_stringify", "json_parser",
		"plugin", "database", "question", "input", "output", "comment",
		"variable_aggregator",
		"knowledge_indexer", "knowledge_deleter",
		"create_conversation", "conversation_history", "clear_conversation_history", "create_message",
		"batch", "break", "continue",
	}
}

// AnnotationTypes are allowed on canvas but not executed.
func AnnotationTypes() map[string]bool {
	return map[string]bool{"comment": true, "variable": true}
}
