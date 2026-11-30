package convert

import (
	"context"
	"strings"
	"testing"
)

func TestRawInputCurl(t *testing.T) {
	raw := `curl -X POST https://api.example.com/v1/items -H "Content-Type: application/json" -d '{"name":"x"}'`
	doc, m, mf, err := RawInput(context.Background(), raw, "demo", "")
	if err != nil {
		t.Fatal(err)
	}
	if doc == nil || doc.Paths == nil || doc.Paths.Len() == 0 {
		t.Fatal("expected paths in openapi doc")
	}
	if len(m) == 0 || len(mf) == 0 {
		t.Fatal("expected manifest map")
	}
	if !strings.Contains(doc.Servers[0].URL, "api.example.com") {
		t.Fatalf("unexpected server: %v", doc.Servers)
	}
}
