package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"

	"trpc.group/trpc-go/trpc-agent-go/tool"
)

// DatabaseToolSpec describes a MindCore database binding exposed to the agent
// as a controlled trpc-agent-go tool. Query is always allowed; mutations require
// a write access binding.
type DatabaseToolSpec struct {
	Name        string
	Description string
	DatabaseID  int64
	AccessMode  string
	Fields      []DatabaseFieldSpec
}

type DatabaseFieldSpec struct {
	Name        string
	Description string
	Type        string
	Required    bool
	System      bool
}

type databaseTool struct {
	spec     DatabaseToolSpec
	database external.Database
	decl     *tool.Declaration
}

var _ tool.CallableTool = (*databaseTool)(nil)

func NewDatabaseTool(spec DatabaseToolSpec, database external.Database) (tool.CallableTool, error) {
	if database == nil {
		return nil, fmt.Errorf("agent: database provider is nil for database %d", spec.DatabaseID)
	}
	if spec.DatabaseID <= 0 {
		return nil, fmt.Errorf("agent: database tool missing database id")
	}
	name := spec.Name
	if strings.TrimSpace(name) == "" {
		name = "database_query"
	}
	description := spec.Description
	if strings.TrimSpace(description) == "" {
		description = "Query or mutate bound MindCore database records. Mutations require write access."
	}
	if fieldDesc := describeDatabaseFields(spec.Fields); fieldDesc != "" {
		description += " Available fields: " + fieldDesc
	}
	return &databaseTool{
		spec:     spec,
		database: database,
		decl: &tool.Declaration{
			Name:        normalizeToolName(name, spec.DatabaseID),
			Description: description,
			InputSchema: &tool.Schema{
				Type: "object",
				Properties: map[string]*tool.Schema{
					"query":     {Type: "string", Description: "Search text used to filter database records."},
					"limit":     {Type: "integer", Description: "Maximum number of records to return."},
					"operation": {Type: "string", Description: "Database operation: query, insert, update, or delete. Defaults to query."},
					"id":        {Type: "string", Description: "Record id for insert, update, or delete."},
					"values": {
						Type:                 "object",
						Description:          "Record values for insert or update.",
						Properties:           databaseValueProperties(spec.Fields),
						AdditionalProperties: true,
					},
					"values_json": {Type: "string", Description: "Record values as a JSON object for insert or update."},
				},
			},
		},
	}, nil
}

func (t *databaseTool) Declaration() *tool.Declaration { return t.decl }

func (t *databaseTool) Call(ctx context.Context, jsonArgs []byte) (any, error) {
	args := struct {
		Operation  string         `json:"operation"`
		Query      string         `json:"query"`
		Limit      int            `json:"limit"`
		ID         string         `json:"id"`
		Values     map[string]any `json:"values"`
		ValuesJSON string         `json:"values_json"`
	}{Operation: "query", Limit: 5}
	if len(jsonArgs) > 0 {
		if err := json.Unmarshal(jsonArgs, &args); err != nil {
			return nil, fmt.Errorf("agent: decode database args: %w", err)
		}
	}
	if args.Limit <= 0 || args.Limit > 50 {
		args.Limit = 5
	}
	operation := strings.ToLower(strings.TrimSpace(args.Operation))
	if operation == "" {
		operation = "query"
	}
	filter, err := t.operationFilter(operation, args.ID, args.Query, args.Values, args.ValuesJSON)
	if err != nil {
		return nil, err
	}
	rows, err := t.database.QueryRecords(ctx, t.spec.DatabaseID, operation, filter, args.Limit)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"database_id": t.spec.DatabaseID,
		"operation":   operation,
		"query":       filter,
		"rows":        rows,
	}, nil
}

func (t *databaseTool) operationFilter(operation, id, query string, values map[string]any, valuesJSON string) (string, error) {
	switch operation {
	case "query":
		return query, nil
	case "insert", "update", "delete":
		if !allowsDatabaseWrite(t.spec.AccessMode) {
			return "", fmt.Errorf("agent: database tool %s does not allow write operation %s", t.decl.Name, operation)
		}
	default:
		return "", fmt.Errorf("agent: unsupported database operation %q", operation)
	}
	params := map[string]string{}
	if strings.TrimSpace(id) != "" {
		params["id"] = strings.TrimSpace(id)
	}
	if strings.TrimSpace(valuesJSON) != "" {
		params["values_json"] = valuesJSON
	} else if len(values) > 0 {
		normalized := make(map[string]string, len(values))
		for k, v := range values {
			key := strings.TrimSpace(k)
			if key == "" {
				continue
			}
			normalized[key] = fmt.Sprint(v)
		}
		if len(normalized) > 0 {
			raw, err := json.Marshal(normalized)
			if err != nil {
				return "", fmt.Errorf("agent: encode database values: %w", err)
			}
			params["values_json"] = string(raw)
		}
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return "", fmt.Errorf("agent: encode database mutation args: %w", err)
	}
	return string(raw), nil
}

func allowsDatabaseWrite(accessMode string) bool {
	switch strings.ToLower(strings.TrimSpace(accessMode)) {
	case "write", "read_write", "readwrite", "rw", "all", "admin":
		return true
	default:
		return false
	}
}

func databaseValueProperties(fields []DatabaseFieldSpec) map[string]*tool.Schema {
	props := map[string]*tool.Schema{}
	for _, field := range fields {
		name := strings.TrimSpace(field.Name)
		if name == "" || field.System {
			continue
		}
		props[name] = &tool.Schema{
			Type:        databaseJSONSchemaType(field.Type),
			Description: strings.TrimSpace(field.Description),
		}
	}
	if len(props) == 0 {
		return nil
	}
	return props
}

func databaseJSONSchemaType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "integer", "int":
		return "integer"
	case "number", "float", "double":
		return "number"
	case "boolean", "bool":
		return "boolean"
	default:
		return "string"
	}
}

func describeDatabaseFields(fields []DatabaseFieldSpec) string {
	var parts []string
	for _, field := range fields {
		name := strings.TrimSpace(field.Name)
		if name == "" || field.System {
			continue
		}
		part := name
		if typ := strings.TrimSpace(field.Type); typ != "" {
			part += ":" + typ
		}
		if field.Required {
			part += " required"
		}
		if desc := strings.TrimSpace(field.Description); desc != "" {
			part += " (" + desc + ")"
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "; ")
}
