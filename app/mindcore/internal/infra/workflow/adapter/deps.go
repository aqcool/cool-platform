package adapter

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// TenantIDFromContext resolves tenant ID for workflow persistence (from data layer).
type TenantIDFromContext func(ctx context.Context) int64

// IntegrationLLMSource lists model integrations and decrypts secrets for LLM calls.
type IntegrationLLMSource interface {
	ListIntegrations(ctx context.Context, opts ...biz.ListOption) ([]*ent.Integration, error)
	DecryptIntegrationSecret(ctx context.Context, integrationID int64) (string, error)
}

// PluginToolExecutor runs a plugin tool (used by workflow plugin nodes).
type PluginToolExecutor interface {
	ExecutePluginTool(ctx context.Context, plugin *ent.Plugin, tool *ent.Tool, parametersJSON string) (*biz.ExecuteToolResult, error)
}
