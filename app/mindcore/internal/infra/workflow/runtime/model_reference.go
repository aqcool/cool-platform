package workflowruntime

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ModelReference identifies one tenant-scoped model capability. The model
// name is a readable snapshot; integration and capability IDs are authoritative.
type ModelReference struct {
	IntegrationID int64  `json:"integration_id"`
	CapabilityID  int64  `json:"capability_id"`
	Model         string `json:"model"`
}

func ParseModelReference(raw string) (ModelReference, error) {
	decoder := json.NewDecoder(strings.NewReader(strings.TrimSpace(raw)))
	decoder.UseNumber()
	var payload map[string]any
	if err := decoder.Decode(&payload); err != nil {
		return ModelReference{}, fmt.Errorf("invalid model reference: %w", err)
	}
	if err := ensureModelReferenceEOF(decoder); err != nil {
		return ModelReference{}, err
	}
	for field := range payload {
		switch field {
		case "integration_id", "capability_id", "model":
		default:
			return ModelReference{}, fmt.Errorf("invalid model reference field %q", field)
		}
	}
	reference := ModelReference{
		IntegrationID: modelReferenceID(payload["integration_id"]),
		CapabilityID:  modelReferenceID(payload["capability_id"]),
	}
	reference.Model, _ = payload["model"].(string)
	reference.Model = strings.TrimSpace(reference.Model)
	if reference.IntegrationID <= 0 || reference.CapabilityID <= 0 || reference.Model == "" {
		return ModelReference{}, fmt.Errorf("model reference requires integration_id, capability_id and model")
	}
	return reference, nil
}

func ensureModelReferenceEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("invalid model reference: multiple JSON values")
		}
		return fmt.Errorf("invalid model reference: %w", err)
	}
	return nil
}

func modelReferenceID(value any) int64 {
	switch current := value.(type) {
	case json.Number:
		result, _ := current.Int64()
		return result
	case string:
		result, _ := strconv.ParseInt(strings.TrimSpace(current), 10, 64)
		return result
	default:
		return 0
	}
}
