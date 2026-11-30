package knowledge

import (
	"context"
	"errors"
	"io"
)

var ErrDocumentFormatUnsupported = errors.New("document format is not supported")

// DocumentParser converts a source document into MindCore's canonical block
// contract. Knowledge ingestion remains responsible for parent/child chunking,
// object-storage artifacts and external indexes.
type DocumentParser interface {
	ParseDocument(context.Context, DocumentParseRequest) (*DocumentParseResult, error)
}

type DocumentParseRequest struct {
	Filename string
	MimeType string
	Size     int64
	Source   io.Reader
}

type DocumentParseResult struct {
	Parser          string
	Format          string
	Markdown        string
	Blocks          []DocumentBlock
	Assets          []DocumentAsset
	Metadata        map[string]any
	PagesNeedingOCR []DocumentOCRPage
	Warnings        []string
}

type DocumentBlock struct {
	Kind    string
	Content string
	// Locator keeps provider-neutral page/order information. If a source
	// block has coordinates, adapters store the canonical page-normalized
	// object under locator["coordinate"].
	Locator      map[string]any
	Metadata     map[string]any
	AssetIndexes []int
}

type DocumentAsset struct {
	Index     int
	Name      string
	MediaType string
	Origin    string
	Content   []byte
}

type DocumentOCRPage struct {
	Page    int
	Reasons []string
}
