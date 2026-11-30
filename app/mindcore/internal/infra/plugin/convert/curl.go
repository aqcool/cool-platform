package convert

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/plugin/openapi"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/mattn/go-shellwords"
)

type curlRequest struct {
	rawURL string
	method string
	header http.Header
	body   string
}

func curlToOpenAPI3(rawCURL, pluginName, pluginURL string) (*openapi3.T, map[string]any, error) {
	req, err := parseCURLCommand(rawCURL)
	if err != nil {
		return nil, nil, err
	}
	rawURL := req.rawURL
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + strings.TrimPrefix(rawURL, "//")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, err
	}
	if req.method == "" {
		if req.body != "" {
			req.method = http.MethodPost
		} else {
			req.method = http.MethodGet
		}
	}
	opID := fmt.Sprintf("curl_%d", time.Now().UnixNano()%1_000_000)
	paths := &openapi3.Paths{}
	okDesc := "OK"
	responses := &openapi3.Responses{}
	responses.Set("200", &openapi3.ResponseRef{Value: &openapi3.Response{Description: &okDesc}})
	doc := &openapi3.T{
		OpenAPI: "3.0.3",
		Info: &openapi3.Info{
			Title:       fmt.Sprintf("curl_%s", opID),
			Description: req.method + ":" + u.Path,
			Version:     "1.0.0",
		},
		Servers: openapi3.Servers{{URL: u.Scheme + "://" + u.Host}},
		Paths:   paths,
	}
	op := &openapi3.Operation{
		OperationID: opID,
		Summary:     req.method + " " + u.Path,
		Responses:   responses,
	}
	for k, vals := range req.header {
		if strings.EqualFold(k, "Content-Type") || strings.EqualFold(k, "Cookie") {
			continue
		}
		for _, v := range vals {
			op.Parameters = append(op.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: k, In: "header", Schema: openapi3.NewStringSchema().NewRef(),
				Example: v,
			}})
		}
	}
	for k, vals := range u.Query() {
		for _, v := range vals {
			op.Parameters = append(op.Parameters, &openapi3.ParameterRef{Value: &openapi3.Parameter{
				Name: k, In: "query", Schema: openapi3.NewStringSchema().NewRef(),
				Example: v,
			}})
		}
	}
	if req.body != "" {
		media := "application/json"
		if ct := req.header.Get("Content-Type"); ct != "" {
			media = strings.Split(ct, ";")[0]
		}
		op.RequestBody = &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{
			Required: true,
			Content: openapi3.Content{
				media: &openapi3.MediaType{Schema: openapi3.NewStringSchema().NewRef(), Example: req.body},
			},
		}}
	}
	pathItem := &openapi3.PathItem{}
	pathItem.SetOperation(strings.ToUpper(req.method), op)
	doc.Paths.Set(u.Path, pathItem)

	serverURL := pluginURL
	if serverURL == "" && len(doc.Servers) > 0 && doc.Servers[0] != nil {
		serverURL = doc.Servers[0].URL
	}
	manifest := openapi.BuildManifest(doc, pluginName, serverURL)
	return doc, manifest, nil
}

func parseCURLCommand(raw string) (*curlRequest, error) {
	lines, err := shellwords.Parse(strings.ReplaceAll(raw, "\n", " "))
	if err != nil {
		return nil, fmt.Errorf("invalid curl command: %w", err)
	}
	if len(lines) < 2 || !strings.EqualFold(lines[0], "curl") {
		return nil, fmt.Errorf("invalid curl command")
	}
	req := &curlRequest{header: http.Header{}}
	for i := 1; i < len(lines); i++ {
		arg := lines[i]
		switch arg {
		case "-X", "--request":
			i++
			if i >= len(lines) {
				return nil, fmt.Errorf("curl: missing method")
			}
			req.method = strings.ToUpper(lines[i])
		case "-H", "--header":
			i++
			if i >= len(lines) {
				return nil, fmt.Errorf("curl: missing header")
			}
			parts := strings.SplitN(lines[i], ":", 2)
			if len(parts) == 2 {
				req.header.Add(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
			}
		case "-d", "--data", "--data-raw", "--data-binary":
			i++
			if i >= len(lines) {
				return nil, fmt.Errorf("curl: missing body")
			}
			req.body = lines[i]
		case "-G", "--get":
			req.method = http.MethodGet
		default:
			if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
				req.rawURL = arg
			}
		}
	}
	if req.rawURL == "" {
		return nil, fmt.Errorf("curl: missing URL")
	}
	return req, nil
}
