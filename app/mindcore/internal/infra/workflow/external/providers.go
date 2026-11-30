package external

// Providers bundles workflow external dependencies (replaces crossdomain facades).
type Providers struct {
	LLM              LLM
	Knowledge        Knowledge
	Memory           Memory
	Storage          Storage // optional; workflow nodes that need blob upload
	DefinitionLoader DefinitionLoader
	Plugin           Plugin     // optional
	Database         Database   // optional
	SubWorkflow      SubWorkflow // optional
	Conversation     Conversation // optional
}
