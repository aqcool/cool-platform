package entity

import (
	"encoding/json"
	"fmt"
	"math"
)

// PaddleFloatOrLabelMap represents PaddleOCR options that accept either one
// global number or a per-label object. Keeping the union here avoids leaking
// map[string]any into the HTTP adapter while preserving the provider wire
// format.
type PaddleFloatOrLabelMap struct {
	Scalar  *float64
	ByLabel map[string]float64
}

func NewPaddleScalar(value float64) PaddleFloatOrLabelMap {
	return PaddleFloatOrLabelMap{Scalar: &value}
}

func NewPaddleLabelMap(values map[string]float64) PaddleFloatOrLabelMap {
	cloned := make(map[string]float64, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return PaddleFloatOrLabelMap{ByLabel: cloned}
}

func (v PaddleFloatOrLabelMap) MarshalJSON() ([]byte, error) {
	switch {
	case v.Scalar != nil && v.ByLabel == nil:
		return json.Marshal(*v.Scalar)
	case v.Scalar == nil && v.ByLabel != nil:
		return json.Marshal(v.ByLabel)
	default:
		return nil, fmt.Errorf("PaddleOCR numeric option must contain either scalar or label map")
	}
}

func (v *PaddleFloatOrLabelMap) UnmarshalJSON(data []byte) error {
	var scalar float64
	if err := json.Unmarshal(data, &scalar); err == nil {
		if math.IsNaN(scalar) || math.IsInf(scalar, 0) {
			return fmt.Errorf("PaddleOCR numeric option must be finite")
		}
		*v = NewPaddleScalar(scalar)
		return nil
	}
	var byLabel map[string]float64
	if err := json.Unmarshal(data, &byLabel); err != nil || byLabel == nil {
		return fmt.Errorf("PaddleOCR numeric option must be a number or object")
	}
	for label, value := range byLabel {
		if label == "" || math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("PaddleOCR numeric option contains invalid label or value")
		}
	}
	*v = NewPaddleLabelMap(byLabel)
	return nil
}

// PaddleLayoutParsingRequest is the JSON request accepted by PaddleOCR's
// service deployment for POST /layout-parsing. Pointer fields preserve the
// documented “omitted means server default” behavior.
type PaddleLayoutParsingRequest struct {
	File                      string                 `json:"file"`
	FileType                  *int                   `json:"fileType,omitempty"`
	UseDocOrientationClassify *bool                  `json:"useDocOrientationClassify,omitempty"`
	UseDocUnwarping           *bool                  `json:"useDocUnwarping,omitempty"`
	UseTextlineOrientation    *bool                  `json:"useTextlineOrientation,omitempty"`
	UseSealRecognition        *bool                  `json:"useSealRecognition,omitempty"`
	UseTableRecognition       *bool                  `json:"useTableRecognition,omitempty"`
	UseFormulaRecognition     *bool                  `json:"useFormulaRecognition,omitempty"`
	UseChartRecognition       *bool                  `json:"useChartRecognition,omitempty"`
	UseRegionDetection        *bool                  `json:"useRegionDetection,omitempty"`
	FormatBlockContent        *bool                  `json:"formatBlockContent,omitempty"`
	LayoutThreshold           *PaddleFloatOrLabelMap `json:"layoutThreshold,omitempty"`
	LayoutNMS                 *bool                  `json:"layoutNms,omitempty"`
	LayoutUnclipRatio         *PaddleFloatOrLabelMap `json:"layoutUnclipRatio,omitempty"`
	LayoutMergeBBoxesMode     string                 `json:"layoutMergeBboxesMode,omitempty"`
	TextDetLimitSideLen       *int                   `json:"textDetLimitSideLen,omitempty"`
	TextDetLimitType          string                 `json:"textDetLimitType,omitempty"`
	TextDetThresh             *float64               `json:"textDetThresh,omitempty"`
	TextDetBoxThresh          *float64               `json:"textDetBoxThresh,omitempty"`
	TextDetUnclipRatio        *float64               `json:"textDetUnclipRatio,omitempty"`
	TextRecScoreThresh        *float64               `json:"textRecScoreThresh,omitempty"`
}

func (r PaddleLayoutParsingRequest) Validate() error {
	if r.File == "" {
		return fmt.Errorf("PaddleOCR file is required")
	}
	if r.FileType != nil && (*r.FileType < 0 || *r.FileType > 2) {
		return fmt.Errorf("PaddleOCR fileType must be 0, 1 or 2")
	}
	return nil
}

type PaddleAPIResponse[T any] struct {
	LogID     string `json:"logId"`
	ErrorCode int    `json:"errorCode"`
	ErrorMsg  string `json:"errorMsg"`
	Result    T      `json:"result"`
}

// PaddleOCRResultEnvelope and PaddleLayoutParsingEnvelope are the result
// objects returned by PaddleX serving endpoints. They intentionally mirror the
// page shape exposed by PaddleOCR's official Go SDK so both transports can be
// converted by one MindCore adapter.
type PaddleOCRResultEnvelope struct {
	OCRResults []PaddleOCRPage `json:"ocrResults"`
}

type PaddleLayoutParsingEnvelope struct {
	LayoutParsingResults []PaddleLayoutParsingPage `json:"layoutParsingResults"`
}

type PaddleOCRPage struct {
	PrunedResult          PaddleStructureResult `json:"prunedResult"`
	OCRImage              string                `json:"ocrImage,omitempty"`
	DocPreprocessingImage string                `json:"docPreprocessingImage,omitempty"`
	InputImage            string                `json:"inputImage,omitempty"`
}

type PaddleLayoutParsingPage struct {
	PrunedResult PaddleStructureResult `json:"prunedResult"`
	Markdown     PaddleMarkdownPage    `json:"markdown"`
	OutputImages map[string]string     `json:"outputImages,omitempty"`
	InputImage   string                `json:"inputImage,omitempty"`
	Exports      map[string]any        `json:"exports,omitempty"`
}

type PaddleMarkdownPage struct {
	Text   string            `json:"text"`
	Images map[string]string `json:"images,omitempty"`
}

// PaddleOCRRequest is accepted by PaddleX's POST /ocr endpoint. The official
// API uses its asynchronous job protocol and therefore has a different outer
// request, but shares these OCR options.
type PaddleOCRRequest struct {
	File                      string   `json:"file"`
	FileType                  *int     `json:"fileType,omitempty"`
	UseDocOrientationClassify *bool    `json:"useDocOrientationClassify,omitempty"`
	UseDocUnwarping           *bool    `json:"useDocUnwarping,omitempty"`
	UseTextlineOrientation    *bool    `json:"useTextlineOrientation,omitempty"`
	TextDetLimitSideLen       *int     `json:"textDetLimitSideLen,omitempty"`
	TextDetLimitType          string   `json:"textDetLimitType,omitempty"`
	TextDetThresh             *float64 `json:"textDetThresh,omitempty"`
	TextDetBoxThresh          *float64 `json:"textDetBoxThresh,omitempty"`
	TextDetUnclipRatio        *float64 `json:"textDetUnclipRatio,omitempty"`
	TextRecScoreThresh        *float64 `json:"textRecScoreThresh,omitempty"`
}

func (r PaddleOCRRequest) Validate() error {
	if r.File == "" {
		return fmt.Errorf("PaddleOCR file is required")
	}
	if r.FileType != nil && (*r.FileType < 0 || *r.FileType > 2) {
		return fmt.Errorf("PaddleOCR fileType must be 0, 1 or 2")
	}
	return nil
}

// PaddleStructureResult is the JSON-serializable subset of PP-StructureV3's
// Result object that MindCore needs before chunking. The provider may add
// additional debug keys; unknown keys are intentionally ignored by json.
type PaddleStructureResult struct {
	InputPath      string                `json:"input_path"`
	PageIndex      *int                  `json:"page_index"`
	ParsingResList []PaddleParsingBlock  `json:"parsing_res_list"`
	OverallOCRRes  *PaddleOverallOCR     `json:"overall_ocr_res"`
	FormulaResList []PaddleFormulaResult `json:"formula_res_list"`
	TableResList   []PaddleTableResult   `json:"table_res_list"`
	SealResList    []PaddleSealResult    `json:"seal_res_list"`
	Markdown       *PaddleMarkdownResult `json:"markdown"`
}

type PaddleParsingBlock struct {
	BlockBBox    BoundingBox `json:"block_bbox"`
	BlockLabel   string      `json:"block_label"`
	BlockContent string      `json:"block_content"`
	SegStartFlag bool        `json:"seg_start_flag"`
	SegEndFlag   bool        `json:"seg_end_flag"`
	SubLabel     string      `json:"sub_label"`
	SubIndex     int         `json:"sub_index"`
	Index        int         `json:"index"`
}

type PaddleOverallOCR struct {
	DtPolys                   [][][]float64 `json:"dt_polys"`
	DtScores                  []float64     `json:"dt_scores"`
	TextlineOrientationAngles []int         `json:"textline_orientation_angles"`
	RecTexts                  []string      `json:"rec_texts"`
	RecScores                 []float64     `json:"rec_scores"`
	RecPolys                  [][][]float64 `json:"rec_polys"`
	RecBoxes                  []BoundingBox `json:"rec_boxes"`
}

type PaddleFormulaResult struct {
	RecFormula      string        `json:"rec_formula"`
	RecPolys        [][][]float64 `json:"rec_polys"`
	FormulaRegionID int           `json:"formula_region_id"`
}

type PaddleTableResult struct {
	CellBoxList  []BoundingBox   `json:"cell_box_list"`
	PredHTML     string          `json:"pred_html"`
	TableOCRPred json.RawMessage `json:"table_ocr_pred,omitempty"`
}

type PaddleSealResult struct {
	InputPath string        `json:"input_path"`
	PageIndex *int          `json:"page_index"`
	DtPolys   [][][]float64 `json:"dt_polys"`
	RecTexts  []string      `json:"rec_texts"`
	RecScores []float64     `json:"rec_scores"`
	RecPolys  [][][]float64 `json:"rec_polys"`
}

type PaddleMarkdownResult struct {
	MarkdownTexts         []string `json:"markdown_texts"`
	MarkdownImages        []string `json:"markdown_images"`
	PageContinuationFlags []bool   `json:"page_continuation_flags"`
}

func (r PaddleAPIResponse[T]) Validate() error {
	if r.ErrorCode != 0 {
		return &PaddleAPIError{Code: r.ErrorCode, Message: r.ErrorMsg, LogID: r.LogID}
	}
	return nil
}

type PaddleAPIError struct {
	Code    int
	Message string
	LogID   string
}

func (e *PaddleAPIError) Error() string {
	if e.Message == "" {
		return "PaddleOCR API error"
	}
	return "PaddleOCR API error: " + e.Message
}
