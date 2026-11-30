package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
)

type connectorCatalogRepo struct{}

func NewConnectorCatalogRepo() biz.ConnectorCatalogRepo {
	return &connectorCatalogRepo{}
}

func (connectorCatalogRepo) ListPublishConnectors(ctx context.Context) ([]biz.PublishConnectorCatalogEntry, error) {
	_ = ctx
	out := make([]biz.PublishConnectorCatalogEntry, len(biz.PublishConnectorCatalog))
	copy(out, biz.PublishConnectorCatalog)
	return out, nil
}
