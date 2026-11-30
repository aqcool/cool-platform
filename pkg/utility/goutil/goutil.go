package goutil

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/go-kratos/kratos/v2/log"
)

var logger = log.NewHelper(log.GetLogger())

func Recovery(ctx context.Context) {
	e := recover()
	if e == nil {
		return
	}

	if ctx == nil {
		ctx = context.Background() // nolint: byted_context_not_reinitialize -- false positive
	}

	err := fmt.Errorf("%v", e)
	logger.Errorf("[catch panic] err = %v \n stacktrace:\n%s", err, debug.Stack())
}
