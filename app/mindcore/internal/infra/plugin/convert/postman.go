package convert

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/getkin/kin-openapi/openapi3"
)

func postmanToOpenAPI3(raw, pluginName string) (*openapi3.T, map[string]any, error) {
	var coll struct {
		Info struct {
			Name string `json:"name"`
		} `json:"info"`
		Item []postmanItem `json:"item"`
	}
	if err := json.Unmarshal([]byte(raw), &coll); err != nil {
		return nil, nil, fmt.Errorf("invalid postman collection: %w", err)
	}
	if len(coll.Item) == 0 {
		return nil, nil, fmt.Errorf("postman collection has no items")
	}
	title := coll.Info.Name
	if title == "" {
		title = pluginName
	}
	paths := &openapi3.Paths{}
	doc := &openapi3.T{
		OpenAPI: "3.0.3",
		Info:    &openapi3.Info{Title: title, Version: "1.0.0"},
		Paths:   paths,
	}
	var baseURL string
	idx := 0
	for _, it := range flattenPostmanItems(coll.Item) {
		if it.Request == nil || it.Request.URL == nil {
			continue
		}
		rawURL := it.Request.URL.Raw
		if rawURL == "" && len(it.Request.URL.Host) > 0 {
			scheme := "https"
			if len(it.Request.URL.Protocol) > 0 {
				scheme = it.Request.URL.Protocol[0]
			}
			rawURL = scheme + "://" + strings.Join(it.Request.URL.Host, ".")
			if len(it.Request.URL.Path) > 0 {
				rawURL += "/" + strings.Join(it.Request.URL.Path, "/")
			}
		}
		if rawURL == "" {
			continue
		}
		if !strings.HasPrefix(rawURL, "http") {
			rawURL = "https://" + rawURL
		}
		u, err := url.Parse(rawURL)
		if err != nil {
			continue
		}
		if baseURL == "" {
			baseURL = u.Scheme + "://" + u.Host
			doc.Servers = openapi3.Servers{{URL: baseURL}}
		}
		method := strings.ToUpper(it.Request.Method)
		if method == "" {
			method = http.MethodGet
		}
		idx++
		okDesc := "OK"
		responses := &openapi3.Responses{}
		responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Description: &okDesc}})
		op := &openapi3.Operation{
			OperationID: fmt.Sprintf("postman_%d", idx),
			Summary:     it.Name,
			Responses:   responses,
		}
		pathItem := doc.Paths.Value(u.Path)
		if pathItem == nil {
			pathItem = &openapi3.PathItem{}
		}
		pathItem.SetOperation(method, op)
		doc.Paths.Set(u.Path, pathItem)
	}
	if len(doc.Paths.Map()) == 0 {
		return nil, nil, fmt.Errorf("no valid requests in postman collection")
	}
	return doc, openapi.BuildManifest(doc, pluginName, baseURL), nil
}

type postmanItem struct {
	Name    string        `json:"name"`
	Item    []postmanItem `json:"item"`
	Request *struct {
		Method string `json:"method"`
		URL    *struct {
			Raw      string   `json:"raw"`
			Protocol []string `json:"protocol"`
			Host     []string `json:"host"`
			Path     []string `json:"path"`
		} `json:"url"`
	} `json:"request"`
}

func flattenPostmanItems(items []postmanItem) []postmanItem {
	var out []postmanItem
	for _, it := range items {
		if len(it.Item) > 0 {
			out = append(out, flattenPostmanItems(it.Item)...)
			continue
		}
		out = append(out, it)
	}
	return out
}
