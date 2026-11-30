// Package goutil provides Go utility functions.
package goutil

import (
	"context"
	"fmt"
	"runtime/debug"
)

// Recovery recovers from panics in goroutines and logs the error.
func Recovery(ctx context.Context) {
	if r := recover(); r != nil {
		stack := debug.Stack()
		fmt.Printf("[PANIC] recovered: %v\nStack: %s\n", r, stack)
	}
}