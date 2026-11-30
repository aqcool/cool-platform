package nodes

// Result is the output of a single node execution.
type Result struct {
	BranchLabel string // for condition / classifier nodes: edge label to follow
	OutputJSON  string // for end / output nodes: workflow final output JSON
	NextNodeID  string // if set, engine jumps here (e.g. after loop body)
}
