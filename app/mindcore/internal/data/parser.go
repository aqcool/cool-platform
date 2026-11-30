package data

import (
	"context"
	"io"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/parser"
)

// parserAdapter adapts infra/parser.Registry to biz.DocumentParser.
type parserAdapter struct {
	registry *parser.Registry
}

// NewParserAdapter creates a new parser adapter.
func NewParserAdapter() *parserAdapter {
	return &parserAdapter{registry: parser.NewRegistry()}
}

func (p *parserAdapter) Parse(ctx context.Context, mimeType string, content io.Reader) ([]string, error) {
	dp, ok := p.registry.Get(mimeType)
	if !ok {
		return nil, biz.ErrUnsupportedMimeType
	}
	return dp.Parse(ctx, content)
}
