package workflowruntime

import "context"

type callMetadataContextKey struct{}

type CallMetadata struct {
	InvocationID   string
	NodeID         string
	ExecutionKey   string
	IdempotencyKey string
	GraphStep      int
	Attempt        int
	Resuming       bool
}

func WithCallMetadata(ctx context.Context, metadata CallMetadata) context.Context {
	return context.WithValue(ctx, callMetadataContextKey{}, metadata)
}

func CallMetadataFromContext(ctx context.Context) (CallMetadata, bool) {
	if ctx == nil {
		return CallMetadata{}, false
	}
	metadata, ok := ctx.Value(callMetadataContextKey{}).(CallMetadata)
	return metadata, ok
}
