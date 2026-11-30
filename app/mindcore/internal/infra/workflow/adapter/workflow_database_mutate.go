package adapter

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/external"
)

func (p *workflowDatabaseProvider) applyRecordMutation(ctx context.Context, databaseID int64, operation string, params map[string]string) ([]external.DatabaseRecord, error) {
	existing, err := p.repo.LoadDraftRecords(ctx, databaseID)
	if err != nil {
		return nil, err
	}
	op := strings.ToLower(strings.TrimSpace(operation))
	switch op {
	case "insert":
		values := parseWorkflowRecordValues(params)
		id := strings.TrimSpace(params["id"])
		if id == "" {
			id = fmt.Sprintf("rec_%d", time.Now().UnixNano())
		}
		merged := biz.MergeDatabaseRecords(existing, []*biz.DatabaseRecord{{ID: id, Values: values}}, nil, nil)
		if _, err := p.repo.SaveDraftRecords(ctx, databaseID, merged); err != nil {
			return nil, err
		}
		return []external.DatabaseRecord{{ID: id, Values: values}}, nil
	case "update":
		id := strings.TrimSpace(params["id"])
		if id == "" {
			return nil, fmt.Errorf("database update requires id")
		}
		values := parseWorkflowRecordValues(params)
		byID := map[string]*biz.DatabaseRecord{}
		for _, r := range existing {
			byID[r.ID] = r
		}
		cur, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("record %q not found", id)
		}
		if values == nil {
			values = map[string]string{}
		}
		for k, v := range cur.Values {
			if _, set := values[k]; !set {
				values[k] = v
			}
		}
		values["id"] = id
		merged := biz.MergeDatabaseRecords(existing, nil, []*biz.DatabaseRecord{{ID: id, Values: values}}, nil)
		if _, err := p.repo.SaveDraftRecords(ctx, databaseID, merged); err != nil {
			return nil, err
		}
		return []external.DatabaseRecord{{ID: id, Values: values}}, nil
	case "delete":
		id := strings.TrimSpace(params["id"])
		if id == "" {
			return nil, fmt.Errorf("database delete requires id")
		}
		merged := biz.MergeDatabaseRecords(existing, nil, nil, []*biz.DatabaseRecord{{ID: id}})
		if _, err := p.repo.SaveDraftRecords(ctx, databaseID, merged); err != nil {
			return nil, err
		}
		return nil, nil
	default:
		return nil, fmt.Errorf("unsupported database operation %q", operation)
	}
}

func parseWorkflowRecordValues(params map[string]string) map[string]string {
	if raw := strings.TrimSpace(params["values_json"]); raw != "" {
		out := map[string]string{}
		if err := json.Unmarshal([]byte(raw), &out); err == nil {
			return out
		}
	}
	out := map[string]string{}
	for k, v := range params {
		if k == "id" || k == "values_json" || k == "filter" {
			continue
		}
		out[k] = v
	}
	return out
}
