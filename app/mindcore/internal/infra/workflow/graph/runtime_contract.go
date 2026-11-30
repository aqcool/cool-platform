package graph

import "sort"

// AuthoringRuntimeSupport describes where an authoring node can workflowruntime.
// Keep this contract next to runtimeMappingForNode: the compiler, validation
// layer and node catalog must not maintain independent ideas of trpc support.
type AuthoringRuntimeSupport string

const (
	AuthoringRuntimeTRPC        AuthoringRuntimeSupport = "trpc"
	AuthoringRuntimeAnnotation  AuthoringRuntimeSupport = "annotation"
	AuthoringRuntimeUnsupported AuthoringRuntimeSupport = "unsupported"
)

var authoringExecutableNodeTypes = []string{
	"start",
	"end",
	"llm",
	"agent",
	"knowledge_retrieval",
	"condition",
	"http",
	"variable_assign",
	"code",
	"loop",
	"question_classifier",
	"sub_workflow",
	"text_processor",
	"prompt_template",
	"json_stringify",
	"json_parser",
	"plugin",
	"database",
	"variable_aggregator",
	"knowledge_indexer",
	"knowledge_deleter",
	"break",
	"continue",
}

// AuthoringExecutableNodeTypes returns every canonical node understood by the
// GraphAgent authoring contract.
func AuthoringExecutableNodeTypes() []string {
	return append([]string(nil), authoringExecutableNodeTypes...)
}

// AuthoringNodeRuntimeSupport derives support from the GraphAgent compiler.
func AuthoringNodeRuntimeSupport(nodeType string) AuthoringRuntimeSupport {
	mapping := runtimeMappingForNode(&Node{Type: nodeType, RawType: nodeType, Data: map[string]any{}})
	if mapping.Supported {
		return AuthoringRuntimeTRPC
	}
	if mapping.Strategy == RuntimeStrategyAnnotation {
		return AuthoringRuntimeAnnotation
	}
	return AuthoringRuntimeUnsupported
}

// IsTRPCRuntimeNodeType reports whether a node may be added to a new typed
// workflow. Per-node configuration and topology are validated separately by
// AnalyzeTRPCGraphCompile and the production GraphAgent compiler.
func IsTRPCRuntimeNodeType(nodeType string) bool {
	return AuthoringNodeRuntimeSupport(nodeType) == AuthoringRuntimeTRPC
}

// TRPCRuntimeNodeTypes returns the stable palette/runtime capability set.
func TRPCRuntimeNodeTypes() []string {
	types := make([]string, 0, len(authoringExecutableNodeTypes))
	for _, nodeType := range authoringExecutableNodeTypes {
		if IsTRPCRuntimeNodeType(nodeType) {
			types = append(types, nodeType)
		}
	}
	sort.Strings(types)
	return types
}
