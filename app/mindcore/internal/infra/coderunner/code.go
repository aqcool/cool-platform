package coderunner

import "context"

type Language string

const (
	Python     Language = "Python"
	JavaScript Language = "JavaScript"
)

type RunRequest struct {
	Code     string
	Params   map[string]any
	Language Language
}
type RunResponse struct {
	Result map[string]any
}

type Runner interface {
	Run(ctx context.Context, request *RunRequest) (*RunResponse, error)
}

func GetCodeRunner() Runner {
	return runnerImpl
}

func SetCodeRunner(runner Runner) {
	runnerImpl = runner
}

var runnerImpl Runner
