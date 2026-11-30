// Package entity contains parser provider wire contracts and shared value
// objects. These types deliberately model provider payloads, not the database
// or chunking model.
package entity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
)

// BoundingBox is a provider-wire rectangle representation. The providers use
// different coordinate encodings: PaddleOCR often emits a four-point polygon,
// while MinerU emits [x0,y0,x1,y1]. The cross-provider coordinate adapter must
// be used before a block is persisted; it preserves polygons and converts all
// coordinates to MindCore's page-normalized locator contract.
type BoundingBox struct {
	X0 float64 `json:"x0"`
	Y0 float64 `json:"y0"`
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
}

func (b *BoundingBox) UnmarshalJSON(data []byte) error {
	var values []float64
	if err := json.Unmarshal(data, &values); err == nil {
		return b.fromCoordinates(values)
	}
	var points [][]float64
	if err := json.Unmarshal(data, &points); err != nil {
		return fmt.Errorf("bounding box must be a flat coordinate array or polygon points: %w", err)
	}
	if len(points) < 2 {
		return fmt.Errorf("bounding box polygon must contain at least 2 points")
	}
	values = make([]float64, 0, len(points)*2)
	for _, point := range points {
		if len(point) != 2 {
			return fmt.Errorf("bounding box polygon points must contain x and y")
		}
		values = append(values, point[0], point[1])
	}
	return b.fromCoordinates(values)
}

func (b *BoundingBox) fromCoordinates(values []float64) error {
	if len(values) == 4 {
		b.X0, b.Y0, b.X1, b.Y1 = values[0], values[1], values[2], values[3]
		return b.validate()
	}
	if len(values) < 8 || len(values)%2 != 0 {
		return fmt.Errorf("bounding box must contain 4 coordinates or polygon points")
	}
	b.X0, b.Y0 = values[0], values[1]
	b.X1, b.Y1 = b.X0, b.Y0
	for index := 2; index < len(values); index += 2 {
		b.X0 = math.Min(b.X0, values[index])
		b.Y0 = math.Min(b.Y0, values[index+1])
		b.X1 = math.Max(b.X1, values[index])
		b.Y1 = math.Max(b.Y1, values[index+1])
	}
	return b.validate()
}

func (b BoundingBox) MarshalJSON() ([]byte, error) {
	if err := b.validate(); err != nil {
		return nil, err
	}
	return json.Marshal([4]float64{b.X0, b.Y0, b.X1, b.Y1})
}

func (b BoundingBox) validate() error {
	if math.IsNaN(b.X0) || math.IsNaN(b.Y0) || math.IsNaN(b.X1) || math.IsNaN(b.Y1) {
		return fmt.Errorf("bounding box contains NaN")
	}
	if b.X1 < b.X0 || b.Y1 < b.Y0 {
		return fmt.Errorf("bounding box has negative size")
	}
	return nil
}

// OptionalBool preserves the provider distinction between omitted and false.
// This matters for PaddleOCR, where an omitted option means “use server
// configuration” and false explicitly disables a pipeline stage.
type OptionalBool bool

// JSONRawObject validates that a provider's structured output is a JSON
// object. Hunyuan information extraction returns model-generated JSON text,
// so it must be validated at the adapter boundary before it is persisted.
func JSONRawObject(data []byte) (json.RawMessage, error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, fmt.Errorf("structured output is empty")
	}
	var value map[string]json.RawMessage
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("structured output is not valid JSON: %w", err)
	}
	if value == nil {
		return nil, fmt.Errorf("structured output must be a JSON object")
	}
	return json.RawMessage(data), nil
}
