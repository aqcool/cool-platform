package nodes

import "strings"

// NormalizeType maps VueFlow / Coze Canvas type strings to canonical executor keys.
func NormalizeType(nodeType string) string {
	switch strings.TrimSpace(nodeType) {
	case "Entry":
		return "start"
	case "Exit":
		return "end"
	case "Selector":
		return "condition"
	case "HTTPRequester":
		return "http"
	case "VariableAssigner", "VariableAssignerWithinLoop":
		return "variable_assign"
	case "KnowledgeRetriever":
		return "knowledge_retrieval"
	case "CodeRunner":
		return "code"
	case "IntentDetector":
		return "question_classifier"
	case "SubWorkflow":
		return "sub_workflow"
	case "TextProcessor":
		return "text_processor"
	case "JsonSerialization":
		return "json_stringify"
	case "JsonDeserialization":
		return "json_parser"
	case "QuestionAnswer":
		return "question"
	case "OutputEmitter":
		return "output"
	case "InputReceiver":
		return "input"
	case "Plugin":
		return "plugin"
	case "DatabaseQuery", "DatabaseCustomSQL":
		return "database"
	case "DatabaseInsert", "DatabaseUpdate", "DatabaseDelete":
		return "database"
	case "Comment":
		return "comment"
	case "VariableAggregator":
		return "variable_aggregator"
	case "KnowledgeIndexer":
		return "knowledge_indexer"
	case "KnowledgeDeleter":
		return "knowledge_deleter"
	case "CreateConversation":
		return "create_conversation"
	case "ConversationHistory":
		return "conversation_history"
	case "ClearConversationHistory":
		return "clear_conversation_history"
	case "CreateMessage":
		return "create_message"
	case "Batch":
		return "batch"
	case "Break":
		return "break"
	case "Continue":
		return "continue"
	case "set_variable":
		return "variable_assign"
	case "knowledge-retriever":
		return "knowledge_retrieval"
	default:
		return nodeType
	}
}

// IsTerminal returns true when the node ends workflow execution.
func IsTerminal(nodeType string) bool {
	switch NormalizeType(nodeType) {
	case "end", "output":
		return true
	default:
		return false
	}
}

// IsAnnotation returns true for canvas-only nodes (no execution).
func IsAnnotation(nodeType string) bool {
	switch NormalizeType(nodeType) {
	case "comment", "variable":
		return true
	default:
		return false
	}
}
