// Package agent owns MindCore's Agent runtime infrastructure on top of
// trpc-agent-go.
//
// It resolves persisted Agent bindings into model, plugin, workflow, database,
// knowledge, Skill, session, code-execution and artifact capabilities. Direct
// Agent runs and Workflow Agent nodes share the same Runtime implementation.
// Workflow-specific providers are injected through narrow interfaces; the
// trpc-agent-go types stay inside this package.
//
// Layering:
//
//	Agent Biz/Data assembly ───────────────┐
//	Workflow Agent node → external contract ├→ agent.Runtime
//	Workflow adapter providers ────────────┘       ↓
//	                                      trpc-agent-go
package agent
