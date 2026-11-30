package openapi

import (
	"testing"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
)

const sampleOpenAPI = `
openapi: 3.0.0
info:
  title: Demo Plugin
  version: 1.0.0
servers:
  - url: https://api.example.com
paths:
  /hello:
    get:
      operationId: hello
      summary: say hello
      responses:
        "200":
          description: ok
`

func TestParseDoc(t *testing.T) {
	doc, m, err := ParseDoc(sampleOpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	if doc == nil || len(m) == 0 {
		t.Fatal("expected parsed doc")
	}
	specs := ToolsFromDoc(doc)
	if len(specs) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(specs))
	}
	if specs[0].Name != "hello" || specs[0].Method != v1.APIMethod_API_METHOD_GET {
		t.Fatalf("unexpected spec: %+v", specs[0])
	}
}

func TestBuildManifest(t *testing.T) {
	doc, _, err := ParseDoc(sampleOpenAPI)
	if err != nil {
		t.Fatal(err)
	}
	m := BuildManifest(doc, "demo", "https://api.example.com")
	if m["name_for_human"] != "Demo Plugin" {
		t.Fatalf("unexpected manifest: %v", m)
	}
}
