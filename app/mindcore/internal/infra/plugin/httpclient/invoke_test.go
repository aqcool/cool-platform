package httpclient

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
)

func TestInvokeToolGET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "hello" {
			t.Fatalf("query=%s", r.URL.Query().Encode())
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	plugin := &ent.Plugin{ID: 1, ServerURL: srv.URL, AuthKey: "X-Api-Key", AuthToken: "secret", AuthLocation: 1}
	tool := &ent.Tool{ID: 2, PluginID: 1, SubURL: "/search", Method: 1}
	out, err := InvokeTool(context.Background(), plugin, tool, map[string]string{"q": "hello"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if out != `{"ok":true}` {
		t.Fatalf("out=%s", out)
	}
}

func TestInvokeToolPOST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method=%s", r.Method)
		}
		w.Write([]byte("created"))
	}))
	defer srv.Close()

	plugin := &ent.Plugin{ID: 1, ServerURL: srv.URL}
	tool := &ent.Tool{ID: 2, PluginID: 1, SubURL: "/items", Method: 2}
	out, err := InvokeTool(context.Background(), plugin, tool, map[string]string{"name": "x"}, "")
	if err != nil || out != "created" {
		t.Fatalf("err=%v out=%s", err, out)
	}
}
