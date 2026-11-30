package biz

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

var (
	ErrResourceNotFound = errors.NotFound("RESOURCE", "资源不存在")

	ErrInvalidInput = errors.BadRequest("INVALID_INPUT", "输入无效")
)

func ResourceIdentity(ctx context.Context) (int64, int64, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return 0, 0, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	creatorID := claims.UserID
	if tenantID <= 0 {
		return 0, 0, authz.ErrForbidden
	}
	return tenantID, creatorID, nil
}

func validateResourceJSON(raw, field string) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var value any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return errors.BadRequest("RESOURCE_INVALID", field+" 必须是有效的 JSON")
	}
	return nil
}

func ParseResourceList(req interface {
	GetFilter() string
	GetOrderBy() string
}) (filtering.Filter, ordering.OrderBy, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("description", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return filtering.Filter{}, ordering.OrderBy{}, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return filtering.Filter{}, ordering.OrderBy{}, err
	}
	orderByText := strings.TrimSpace(req.GetOrderBy())
	if strings.HasPrefix(orderByText, "-") {
		orderByText = strings.TrimPrefix(orderByText, "-") + " desc"
	}
	var orderBy ordering.OrderBy
	if err := orderBy.UnmarshalString(orderByText); err != nil {
		return filtering.Filter{}, ordering.OrderBy{}, err
	}
	if err := orderBy.ValidateForPaths("name", "description", "status", "created_at"); err != nil {
		return filtering.Filter{}, ordering.OrderBy{}, err
	}
	return filter, orderBy, nil
}

// MustJSON marshals v into a JSON string, falling back to "{}" on marshal error.
func MustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// AgentRunOutputMetadata extracts trace_id, span_id and token usage JSON from a serialized run output payload.
func AgentRunOutputMetadata(raw string) (traceID, spanID, tokenUsageJSON string) {
	var output map[string]any
	if json.Unmarshal([]byte(raw), &output) != nil {
		return "", "", ""
	}
	traceID, _ = output["trace_id"].(string)
	spanID, _ = output["span_id"].(string)
	for _, key := range []string{"token_usage", "usage"} {
		if value, ok := output[key]; ok {
			if encoded, err := json.Marshal(value); err == nil {
				tokenUsageJSON = string(encoded)
			}
			break
		}
	}
	return traceID, spanID, tokenUsageJSON
}

// ExtractAgentAnswer extracts the primary answer text from a serialized agent or workflow output JSON object.
func ExtractAgentAnswer(raw string) string {
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return ""
	}
	for _, key := range []string{"answer", "output", "content", "text", "result"} {
		if s, ok := obj[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	for _, v := range obj {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}
