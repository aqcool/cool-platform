package external

import "context"

// Plugin invokes a plugin tool from workflow nodes.
type Plugin interface {
	Invoke(ctx context.Context, pluginID, toolID int64, params map[string]string) (string, error)
}
