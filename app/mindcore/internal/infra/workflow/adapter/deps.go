package adapter

import (
	"context"

	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

// TenantIDFromContext resolves tenant ID for workflow persistence (from data layer).
type TenantIDFromContext func(ctx context.Context) int64

// IntegrationLLMSource lists model integrations and decrypts secrets for LLM calls.
type IntegrationLLMSource interface {
	ListIntegrations(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Integration, int, error)
	LoadCredential(ctx context.Context, integrationID int64) (map[string]any, *ent.Credential, error)
	CreateIntegrationUsage(ctx context.Context, usage *ent.IntegrationUsage) error
}
