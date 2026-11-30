package openapi

import (
	"encoding/json"
	"fmt"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/getkin/kin-openapi/openapi3"
)

// ToolSpec describes one API operation extracted from OpenAPI.
type ToolSpec struct {
	Name        string
	Description string
	Path        string
	Method      v1.APIMethod
	Operation   map[string]any
}

// ToolsFromDoc lists operations from an OpenAPI 3 document.
func ToolsFromDoc(doc *openapi3.T) []ToolSpec {
	if doc == nil || doc.Paths == nil {
		return nil
	}
	var out []ToolSpec
	for path, item := range doc.Paths.Map() {
		if item == nil {
			continue
		}
		appendOp := func(method string, op *openapi3.Operation) {
			if op == nil {
				return
			}
			name := op.OperationID
			if name == "" {
				name = fmt.Sprintf("%s_%s", strings.ToLower(method), strings.Trim(path, "/"))
				name = strings.ReplaceAll(name, "/", "_")
			}
			opMap := map[string]any{}
			if b, err := json.Marshal(op); err == nil {
				_ = json.Unmarshal(b, &opMap)
			}
			out = append(out, ToolSpec{
				Name:        name,
				Description: firstNonEmpty(op.Summary, op.Description),
				Path:        path,
				Method:      HTTPMethodToAPIEnum(method),
				Operation:   opMap,
			})
		}
		appendOp("GET", item.Get)
		appendOp("POST", item.Post)
		appendOp("PUT", item.Put)
		appendOp("DELETE", item.Delete)
		appendOp("PATCH", item.Patch)
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// HTTPMethodToAPIEnum maps HTTP method to protobuf enum.
func HTTPMethodToAPIEnum(method string) v1.APIMethod {
	switch strings.ToUpper(method) {
	case "GET":
		return v1.APIMethod_API_METHOD_GET
	case "POST":
		return v1.APIMethod_API_METHOD_POST
	case "PUT":
		return v1.APIMethod_API_METHOD_PUT
	case "DELETE":
		return v1.APIMethod_API_METHOD_DELETE
	case "PATCH":
		return v1.APIMethod_API_METHOD_PATCH
	default:
		return v1.APIMethod_API_METHOD_GET
	}
}

// APIEnumToHTTP maps protobuf API method to HTTP verb.
func APIEnumToHTTP(m v1.APIMethod) string {
	switch m {
	case v1.APIMethod_API_METHOD_POST:
		return "POST"
	case v1.APIMethod_API_METHOD_PUT:
		return "PUT"
	case v1.APIMethod_API_METHOD_DELETE:
		return "DELETE"
	case v1.APIMethod_API_METHOD_PATCH:
		return "PATCH"
	default:
		return "GET"
	}
}

// APIMethodIntToHTTP maps stored tool method int32 to HTTP verb.
func APIMethodIntToHTTP(m int32) string {
	return APIEnumToHTTP(v1.APIMethod(m))
}
