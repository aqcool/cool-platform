package convert

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// RawInput detects curl / postman / swagger2 / openapi3 / URL and returns OpenAPI3 doc + maps.
func RawInput(ctx context.Context, raw, pluginName, pluginURL string) (*openapi3.T, map[string]any, map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil, nil, fmt.Errorf("import data is empty")
	}

	if isHTTPURL(raw) && !strings.Contains(raw, "\n") {
		fetched, err := fetchURLText(ctx, raw)
		if err != nil {
			return nil, nil, nil, err
		}
		raw = fetched
	}

	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "curl ") || strings.HasPrefix(lower, "curl\n") {
		doc, mf, err := curlToOpenAPI3(raw, pluginName, pluginURL)
		if err != nil {
			return nil, nil, nil, err
		}
		m, err := openapi.DocToMap(doc)
		if err != nil {
			return nil, nil, nil, err
		}
		openapi.ApplyServerURL(doc, m, pluginURL)
		return doc, m, mf, nil
	}

	if strings.Contains(raw, "_postman_id") {
		doc, mf, err := postmanToOpenAPI3(raw, pluginName)
		if err != nil {
			return nil, nil, nil, err
		}
		m, err := openapi.DocToMap(doc)
		if err != nil {
			return nil, nil, nil, err
		}
		openapi.ApplyServerURL(doc, m, pluginURL)
		return doc, m, mf, nil
	}

	var probe struct {
		OpenAPI string `json:"openapi"`
		Swagger string `json:"swagger"`
	}
	_ = json.Unmarshal([]byte(raw), &probe)
	if probe.OpenAPI == "" && probe.Swagger == "" {
		_ = yaml.Unmarshal([]byte(raw), &probe)
	}
	if strings.HasPrefix(probe.Swagger, "2") {
		var doc2 openapi2.T
		if err := json.Unmarshal([]byte(raw), &doc2); err != nil {
			if yErr := yaml.Unmarshal([]byte(raw), &doc2); yErr != nil {
				return nil, nil, nil, fmt.Errorf("invalid swagger 2 document")
			}
		}
		doc3, err := openapi2conv.ToV3(&doc2)
		if err != nil {
			return nil, nil, nil, err
		}
		m, err := openapi.DocToMap(doc3)
		if err != nil {
			return nil, nil, nil, err
		}
		manifest := openapi.BuildManifest(doc3, pluginName, pluginURL)
		openapi.ApplyServerURL(doc3, m, pluginURL)
		return doc3, m, manifest, nil
	}

	doc, openAPIMap, err := openapi.ParseDoc(raw)
	if err != nil {
		return nil, nil, nil, err
	}
	openapi.ApplyServerURL(doc, openAPIMap, pluginURL)
	manifest := openapi.BuildManifest(doc, pluginName, pluginURL)
	return doc, openAPIMap, manifest, nil
}

// NormalizeImport converts arbitrary import input to OpenAPI YAML + ai_plugin manifest JSON.
func NormalizeImport(raw, pluginName, pluginURL string) (openapiYAML string, manifestJSON string, err error) {
	doc, _, manifest, err := RawInput(context.Background(), raw, pluginName, pluginURL)
	if err != nil {
		return "", "", err
	}
	m, err := openapi.DocToMap(doc)
	if err != nil {
		return "", "", err
	}
	yamlOut, err := openapi.DocToYAML(m)
	if err != nil {
		return "", "", err
	}
	return yamlOut, openapi.ManifestToJSON(manifest), nil
}

func isHTTPURL(s string) bool {
	s = strings.TrimSpace(s)
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

func fetchURLText(ctx context.Context, rawURL string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	allowPrivate := security.DefaultAllowPrivateOutbound()
	if err := security.ValidateOutboundURL(reqCtx, rawURL, allowPrivate); err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	client := security.NewOutboundHTTPClientWithOptions(security.OutboundOptions{
		AllowPrivate: allowPrivate,
		Timeout:      20 * time.Second,
	})
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("fetch %s: HTTP %d", rawURL, resp.StatusCode)
	}
	body, err := security.ReadBodyWithLimit(resp.Body, security.DefaultMaxOutboundBodyBytes)
	if err != nil {
		return "", err
	}
	return string(body), nil
}
