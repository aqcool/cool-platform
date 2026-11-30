// Parser coordinates convert provider-specific page units into the coordinate
// contract persisted in a MindCore chunk locator.
package entity

import (
	"encoding/json"
	"fmt"
	"math"
)

// Scale identifies the unit used by a provider response.
type Scale string

const (
	ScalePixels      Scale = "pixels"
	ScaleUnit        Scale = "unit"
	ScalePerThousand Scale = "per_thousand"
)

// Point is a page-local point before or after normalization.
type Point struct {
	X float64
	Y float64
}

// Rect is an axis-aligned page-local rectangle.
type Rect struct {
	X0 float64
	Y0 float64
	X1 float64
	Y1 float64
}

// PageCoordinate is the canonical coordinate representation used by
// DocumentBlock.Locator. Page is one-based, the origin is top-left, and all
// points are ratios of the page width and height in [0, 1].
type PageCoordinate struct {
	Page       int
	PageWidth  float64
	PageHeight float64
	Polygon    []Point
	Bounds     Rect
}

// Normalize converts a provider polygon to the canonical page coordinate
// system. Pixel coordinates require page dimensions; unit and per-thousand
// coordinates do not, although dimensions are retained when supplied.
func Normalize(page int, pageWidth, pageHeight float64, polygon []Point, scale Scale) (PageCoordinate, error) {
	if page <= 0 {
		return PageCoordinate{}, fmt.Errorf("page must be greater than zero")
	}
	if len(polygon) < 2 {
		return PageCoordinate{}, fmt.Errorf("coordinate polygon must contain at least two points")
	}
	if scale == ScalePixels && (pageWidth <= 0 || pageHeight <= 0) {
		return PageCoordinate{}, fmt.Errorf("pixel coordinates require positive page dimensions")
	}
	if pageWidth < 0 || pageHeight < 0 || !finite(pageWidth) || !finite(pageHeight) {
		return PageCoordinate{}, fmt.Errorf("page dimensions must be finite and non-negative")
	}

	result := PageCoordinate{
		Page:       page,
		PageWidth:  pageWidth,
		PageHeight: pageHeight,
		Polygon:    make([]Point, 0, len(polygon)),
	}
	for index, point := range polygon {
		normalized, err := normalizePoint(point, pageWidth, pageHeight, scale)
		if err != nil {
			return PageCoordinate{}, fmt.Errorf("point %d: %w", index, err)
		}
		result.Polygon = append(result.Polygon, normalized)
		if index == 0 {
			result.Bounds = Rect{X0: normalized.X, Y0: normalized.Y, X1: normalized.X, Y1: normalized.Y}
			continue
		}
		result.Bounds.X0 = math.Min(result.Bounds.X0, normalized.X)
		result.Bounds.Y0 = math.Min(result.Bounds.Y0, normalized.Y)
		result.Bounds.X1 = math.Max(result.Bounds.X1, normalized.X)
		result.Bounds.Y1 = math.Max(result.Bounds.Y1, normalized.Y)
	}
	return result, nil
}

// NormalizeRect converts a provider rectangle while preserving the canonical
// polygon shape as four clockwise corners.
func NormalizeRect(page int, pageWidth, pageHeight float64, rect Rect, scale Scale) (PageCoordinate, error) {
	if rect.X1 < rect.X0 || rect.Y1 < rect.Y0 {
		return PageCoordinate{}, fmt.Errorf("coordinate rectangle has negative size")
	}
	return Normalize(page, pageWidth, pageHeight, []Point{
		{X: rect.X0, Y: rect.Y0},
		{X: rect.X1, Y: rect.Y0},
		{X: rect.X1, Y: rect.Y1},
		{X: rect.X0, Y: rect.Y1},
	}, scale)
}

// Locator returns the JSON-compatible coordinate object persisted under the
// locator's "coordinate" key. It intentionally contains no provider name.
func (c PageCoordinate) Locator() map[string]any {
	polygon := make([][]float64, 0, len(c.Polygon))
	for _, point := range c.Polygon {
		polygon = append(polygon, []float64{point.X, point.Y})
	}
	value := map[string]any{
		"coordinate_system": "page-normalized",
		"origin":            "top-left",
		"unit":              "ratio",
		"page":              c.Page,
		"polygon":           polygon,
		"bounds":            []float64{c.Bounds.X0, c.Bounds.Y0, c.Bounds.X1, c.Bounds.Y1},
	}
	if c.PageWidth > 0 && c.PageHeight > 0 {
		value["page_size"] = map[string]float64{"width": c.PageWidth, "height": c.PageHeight}
	}
	return value
}

// ValidateLocator validates and rebuilds the canonical coordinate stored by
// MindCore. External parsers are not allowed to persist provider-specific or
// ambiguous coordinate units under locator.coordinate.
func ValidateLocator(value map[string]any) (map[string]any, error) {
	if value == nil {
		return nil, nil
	}
	if text(value["coordinate_system"]) != "page-normalized" {
		return nil, fmt.Errorf("coordinate_system must be page-normalized")
	}
	if text(value["origin"]) != "top-left" {
		return nil, fmt.Errorf("coordinate origin must be top-left")
	}
	if text(value["unit"]) != "ratio" {
		return nil, fmt.Errorf("coordinate unit must be ratio")
	}
	page, err := positiveInt(value["page"])
	if err != nil {
		return nil, fmt.Errorf("coordinate page: %w", err)
	}
	polygon, err := polygonValue(value["polygon"])
	if err != nil {
		return nil, fmt.Errorf("coordinate polygon: %w", err)
	}
	pageWidth, pageHeight, err := pageSize(value["page_size"])
	if err != nil {
		return nil, fmt.Errorf("coordinate page_size: %w", err)
	}
	coordinate, err := Normalize(page, pageWidth, pageHeight, polygon, ScaleUnit)
	if err != nil {
		return nil, err
	}
	if rawBounds, exists := value["bounds"]; exists {
		bounds, err := numberSlice(rawBounds, 4)
		if err != nil {
			return nil, fmt.Errorf("coordinate bounds: %w", err)
		}
		expected := []float64{coordinate.Bounds.X0, coordinate.Bounds.Y0, coordinate.Bounds.X1, coordinate.Bounds.Y1}
		for index := range expected {
			if math.Abs(bounds[index]-expected[index]) > 1e-9 {
				return nil, fmt.Errorf("coordinate bounds do not match polygon")
			}
		}
	}
	return coordinate.Locator(), nil
}

// FromTurboOCR converts TurboOCR's one-based page and pixel polygon.
func FromTurboOCR(page int32, pageWidth, pageHeight int32, polygon [][]float64) (PageCoordinate, error) {
	return Normalize(pageAsInt(page), float64(pageWidth), float64(pageHeight), points(polygon), ScalePixels)
}

// FromPaddlePolygon converts PP-Structure's zero-based page and pixel polygon.
func FromPaddlePolygon(pageIndex int, pageWidth, pageHeight float64, polygon [][]float64) (PageCoordinate, error) {
	return Normalize(pageIndex+1, pageWidth, pageHeight, points(polygon), ScalePixels)
}

// FromPaddleRect converts PP-Structure's zero-based page and pixel rectangle.
func FromPaddleRect(pageIndex int, pageWidth, pageHeight float64, rect Rect) (PageCoordinate, error) {
	return NormalizeRect(pageIndex+1, pageWidth, pageHeight, rect, ScalePixels)
}

// FromMinerUContent converts content-list/content-list-v2 bboxes. MinerU
// stores these rectangles in a 0..1000 page coordinate space.
func FromMinerUContent(pageIndex int, pageWidth, pageHeight float64, bbox []int) (PageCoordinate, error) {
	return NormalizeRect(pageIndex+1, pageWidth, pageHeight, intRect(bbox), ScalePerThousand)
}

// FromMinerUModel converts model.json bboxes, which are normalized to [0, 1].
func FromMinerUModel(pageIndex int, pageWidth, pageHeight float64, bbox []float64) (PageCoordinate, error) {
	return NormalizeRect(pageIndex+1, pageWidth, pageHeight, floatRect(bbox), ScaleUnit)
}

// FromMinerUMiddle converts middle.json bboxes, which are pixel rectangles.
// Unlike content-list, this format therefore requires the page dimensions.
func FromMinerUMiddle(pageIndex int, pageWidth, pageHeight float64, bbox []float64) (PageCoordinate, error) {
	return NormalizeRect(pageIndex+1, pageWidth, pageHeight, floatRect(bbox), ScalePixels)
}

// FromHunyuan converts Hunyuan spotting coordinates. The Hunyuan response is
// model/runtime dependent, so the adapter must pass the scale declared by its
// response decoder instead of guessing from the numbers.
func FromHunyuan(page int, pageWidth, pageHeight float64, polygon [][]float64, scale Scale) (PageCoordinate, error) {
	return Normalize(page, pageWidth, pageHeight, points(polygon), scale)
}

func normalizePoint(point Point, pageWidth, pageHeight float64, scale Scale) (Point, error) {
	if !finite(point.X) || !finite(point.Y) {
		return Point{}, fmt.Errorf("coordinates must be finite")
	}
	switch scale {
	case ScalePixels:
		point.X /= pageWidth
		point.Y /= pageHeight
	case ScaleUnit:
	case ScalePerThousand:
		point.X /= 1000
		point.Y /= 1000
	default:
		return Point{}, fmt.Errorf("unsupported coordinate scale %q", scale)
	}
	if point.X < -1e-9 || point.X > 1+1e-9 || point.Y < -1e-9 || point.Y > 1+1e-9 {
		return Point{}, fmt.Errorf("coordinates must be inside the page")
	}
	return Point{X: clamp(point.X), Y: clamp(point.Y)}, nil
}

func points(values [][]float64) []Point {
	result := make([]Point, 0, len(values))
	for _, value := range values {
		if len(value) != 2 {
			result = append(result, Point{X: math.NaN(), Y: math.NaN()})
			continue
		}
		result = append(result, Point{X: value[0], Y: value[1]})
	}
	return result
}

func intRect(values []int) Rect {
	if len(values) != 4 {
		return Rect{X0: math.NaN(), Y0: math.NaN(), X1: math.NaN(), Y1: math.NaN()}
	}
	return Rect{X0: float64(values[0]), Y0: float64(values[1]), X1: float64(values[2]), Y1: float64(values[3])}
}

func floatRect(values []float64) Rect {
	if len(values) != 4 {
		return Rect{X0: math.NaN(), Y0: math.NaN(), X1: math.NaN(), Y1: math.NaN()}
	}
	return Rect{X0: values[0], Y0: values[1], X1: values[2], Y1: values[3]}
}

func pageAsInt(page int32) int {
	return int(page)
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func clamp(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func text(value any) string {
	text, _ := value.(string)
	return text
}

func positiveInt(value any) (int, error) {
	number, err := number(value)
	if err != nil || number != math.Trunc(number) || number <= 0 || number > float64(math.MaxInt) {
		return 0, fmt.Errorf("must be a positive integer")
	}
	return int(number), nil
}

func polygonValue(value any) ([]Point, error) {
	items, ok := value.([]any)
	if !ok {
		if typed, typedOK := value.([][]float64); typedOK {
			return points(typed), nil
		}
		return nil, fmt.Errorf("must be an array")
	}
	result := make([]Point, 0, len(items))
	for index, item := range items {
		pair, err := numberSlice(item, 2)
		if err != nil {
			return nil, fmt.Errorf("point %d: %w", index, err)
		}
		result = append(result, Point{X: pair[0], Y: pair[1]})
	}
	return result, nil
}

func pageSize(value any) (float64, float64, error) {
	if value == nil {
		return 0, 0, nil
	}
	items, ok := value.(map[string]any)
	if !ok {
		if typed, typedOK := value.(map[string]float64); typedOK {
			items = map[string]any{"width": typed["width"], "height": typed["height"]}
		} else {
			return 0, 0, fmt.Errorf("must be an object")
		}
	}
	width, err := number(items["width"])
	if err != nil || width <= 0 {
		return 0, 0, fmt.Errorf("width must be positive")
	}
	height, err := number(items["height"])
	if err != nil || height <= 0 {
		return 0, 0, fmt.Errorf("height must be positive")
	}
	return width, height, nil
}

func numberSlice(value any, expected int) ([]float64, error) {
	if typed, ok := value.([]float64); ok {
		if len(typed) != expected {
			return nil, fmt.Errorf("must contain %d numbers", expected)
		}
		return append([]float64(nil), typed...), nil
	}
	items, ok := value.([]any)
	if !ok || len(items) != expected {
		return nil, fmt.Errorf("must contain %d numbers", expected)
	}
	result := make([]float64, 0, expected)
	for _, item := range items {
		value, err := number(item)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func number(value any) (float64, error) {
	var result float64
	switch typed := value.(type) {
	case json.Number:
		parsed, err := typed.Float64()
		if err != nil {
			return 0, err
		}
		result = parsed
	case float64:
		result = typed
	case float32:
		result = float64(typed)
	case int:
		result = float64(typed)
	case int32:
		result = float64(typed)
	case int64:
		result = float64(typed)
	default:
		return 0, fmt.Errorf("must be numeric")
	}
	if !finite(result) {
		return 0, fmt.Errorf("must be finite")
	}
	return result, nil
}
