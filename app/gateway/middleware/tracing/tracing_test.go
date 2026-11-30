package tracing

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aqcool/cool-platform/app/gateway/config"
	"github.com/aqcool/cool-platform/app/gateway/middleware"
)

func TestTracer(t *testing.T) {
	tracingConfig := &config.TracingConfig{
		HTTPEndpoint: "127.0.0.1:4318",
	}
	options, err := json.Marshal(tracingConfig)
	if err != nil {
		t.Fatal(err)
	}

	next := middleware.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			Body: io.NopCloser(bytes.NewBufferString("Hello Kratos")),
		}, nil
	})

	m, err := Middleware(&config.Middleware{
		Options: json.RawMessage(options),
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/api/v1/hello", bytes.NewBufferString("test"))
	_, err = m(next).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
}
