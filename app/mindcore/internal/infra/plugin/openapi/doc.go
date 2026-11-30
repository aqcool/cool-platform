package openapi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// ParseDoc loads OpenAPI 3 from raw JSON or YAML text.
func ParseDoc(raw string) (*openapi3.T, map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil, fmt.Errorf("openapi document is empty")
	}
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData([]byte(raw))
	if err == nil {
		m, mErr := DocToMap(doc)
		return doc, m, mErr
	}
	var asMap map[string]any
	if jErr := json.Unmarshal([]byte(raw), &asMap); jErr == nil {
		b, _ := json.Marshal(asMap)
		doc, err = loader.LoadFromData(b)
		if err == nil {
			return doc, asMap, nil
		}
	}
	return nil, nil, err
}

// DocToMap serializes an OpenAPI document to a generic map.
func DocToMap(doc *openapi3.T) (map[string]any, error) {
	if doc == nil {
		return nil, fmt.Errorf("openapi doc is nil")
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// ManifestMapFromJSON parses an ai_plugin manifest JSON object.
func ManifestMapFromJSON(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("invalid ai_plugin manifest: %w", err)
	}
	return m, nil
}

// ManifestToJSON marshals a manifest map for persistence.
func ManifestToJSON(m map[string]any) string {
	if len(m) == 0 {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// DocToYAML renders an OpenAPI map as YAML.
func DocToYAML(m map[string]any) (string, error) {
	if len(m) == 0 {
		return "", fmt.Errorf("openapi doc is empty")
	}
	b, err := yaml.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ServerURLFromOpenAPI resolves the plugin server URL from doc or manifest.
func ServerURLFromOpenAPI(doc *openapi3.T, manifest map[string]any) string {
	if doc != nil && len(doc.Servers) > 0 && doc.Servers[0] != nil {
		return strings.TrimRight(doc.Servers[0].URL, "/")
	}
	if api, ok := manifest["api"].(map[string]any); ok {
		if u, ok := api["url"].(string); ok && u != "" {
			return strings.TrimRight(u, "/")
		}
	}
	return ""
}

// PluginNameFromManifest picks a display name from manifest or OpenAPI info.
func PluginNameFromManifest(manifest map[string]any, doc *openapi3.T, fallback string) string {
	for _, key := range []string{"name_for_human", "name_for_model", "title"} {
		if s, ok := manifest[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	if doc != nil && doc.Info != nil && doc.Info.Title != "" {
		return doc.Info.Title
	}
	return fallback
}

// PluginDescFromManifest picks a description from manifest or OpenAPI info.
func PluginDescFromManifest(manifest map[string]any, doc *openapi3.T) string {
	for _, key := range []string{"description_for_human", "description_for_model", "description"} {
		if s, ok := manifest[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	if doc != nil && doc.Info != nil {
		return doc.Info.Description
	}
	return ""
}

// BuildManifest builds an ai_plugin-compatible manifest from an OpenAPI document.
func BuildManifest(doc *openapi3.T, pluginName, pluginURL string) map[string]any {
	title := pluginName
	desc := ""
	if doc != nil && doc.Info != nil {
		if doc.Info.Title != "" {
			title = doc.Info.Title
		}
		desc = doc.Info.Description
	}
	if pluginURL == "" && doc != nil && len(doc.Servers) > 0 && doc.Servers[0] != nil {
		pluginURL = doc.Servers[0].URL
	}
	return map[string]any{
		"schema_version":        "v1",
		"name_for_human":        title,
		"name_for_model":        slugifyPluginName(title),
		"description_for_human": desc,
		"api": map[string]any{
			"type": "openapi",
			"url":  pluginURL,
		},
	}
}

func slugifyPluginName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastUnderscore := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "plugin"
	}
	return out
}

// ApplyServerURL overrides servers in doc and map when pluginURL is set.
func ApplyServerURL(doc *openapi3.T, openAPIMap map[string]any, pluginURL string) {
	pluginURL = strings.TrimSpace(pluginURL)
	if pluginURL == "" || doc == nil {
		return
	}
	doc.Servers = openapi3.Servers{{URL: strings.TrimRight(pluginURL, "/")}}
	if openAPIMap != nil {
		openAPIMap["servers"] = []any{map[string]any{"url": strings.TrimRight(pluginURL, "/")}}
	}
}
