package parser

import (
	"context"
	"io"
	"strings"
)

// Registry manages document parsers keyed by MIME type.
type Registry struct {
	parsers map[string]DocumentParser
}

// DocumentParser parses document content into paragraphs.
type DocumentParser interface {
	Parse(ctx context.Context, r io.Reader) ([]string, error)
}

// NewRegistry creates a registry with built-in text parsers.
func NewRegistry() *Registry {
	r := &Registry{parsers: make(map[string]DocumentParser)}
	text := textParser{}
	for _, mime := range []string{
		"text/plain",
		"text/markdown",
		"text/html",
		"application/json",
		"application/octet-stream",
	} {
		r.parsers[mime] = text
	}
	return r
}

// Get returns a parser for the given MIME type.
func (r *Registry) Get(mimeType string) (DocumentParser, bool) {
	if p, ok := r.parsers[mimeType]; ok {
		return p, true
	}
	// Fallback: treat unknown types as plain text.
	if strings.HasPrefix(mimeType, "text/") {
		return r.parsers["text/plain"], true
	}
	return nil, false
}

type textParser struct{}

func (textParser) Parse(ctx context.Context, r io.Reader) ([]string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(b))
	if text == "" {
		return nil, nil
	}
	parts := strings.Split(text, "\n\n")
	if len(parts) == 1 {
		lines := strings.Split(text, "\n")
		parts = make([]string, 0, len(lines))
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				parts = append(parts, line)
			}
		}
	}
	return parts, nil
}
