package safego

import (
	"context"

	"github.com/aqcool/cool-platform/pkg/utility/goutil"
)

func Go(ctx context.Context, fn func()) {
	go func() {
		defer goutil.Recovery(ctx)
		fn()
	}()
}
