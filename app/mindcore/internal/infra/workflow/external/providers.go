package external

import "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/codeexec"

// Providers bundles workflow external dependencies (replaces crossdomain facades).
type Providers struct {
	LLM          LLM
	Knowledge    Knowledge
	Storage      Storage  // optional; workflow nodes that need blob upload
	Plugin       Plugin   // optional
	Database     Database // optional
	CodeExecutor codeexec.Executor
	SubWorkflow  SubWorkflow // optional
	AgentRunner  AgentRunner // optional; infra/agent runtime for autonomous Agent nodes
}
