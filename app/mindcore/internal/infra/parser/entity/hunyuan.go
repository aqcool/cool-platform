package entity

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
)

// HunyuanOCRMode maps the prompt contracts documented by Tencent's
// HunyuanOCR repository. The model is exposed through an OpenAI-compatible
// llama-server/vLLM endpoint, so the wire envelope is chat-completions.
type HunyuanOCRMode string

const (
	HunyuanOCRModeSpotting           HunyuanOCRMode = "spotting"
	HunyuanOCRModeDocumentParsing    HunyuanOCRMode = "document_parsing"
	HunyuanOCRModeGeneralParsing     HunyuanOCRMode = "general_parsing"
	HunyuanOCRModeInformationExtract HunyuanOCRMode = "information_extraction"
	HunyuanOCRModeTranslation        HunyuanOCRMode = "translation"
)

type HunyuanChatRequest struct {
	Model          string                 `json:"model"`
	Messages       []HunyuanMessage       `json:"messages"`
	Temperature    *float64               `json:"temperature,omitempty"`
	MaxTokens      *int                   `json:"max_tokens,omitempty"`
	Stream         bool                   `json:"stream,omitempty"`
	ResponseFormat *HunyuanResponseFormat `json:"response_format,omitempty"`
}

func (r HunyuanChatRequest) Validate() error {
	if strings.TrimSpace(r.Model) == "" {
		return fmt.Errorf("HunyuanOCR model is required")
	}
	if len(r.Messages) == 0 {
		return fmt.Errorf("HunyuanOCR messages are required")
	}
	for index, message := range r.Messages {
		if strings.TrimSpace(message.Role) == "" {
			return fmt.Errorf("HunyuanOCR message %d role is required", index)
		}
		if len(message.Content) == 0 {
			return fmt.Errorf("HunyuanOCR message %d content is required", index)
		}
	}
	if r.ResponseFormat != nil && r.ResponseFormat.Type != "json_object" {
		return fmt.Errorf("unsupported HunyuanOCR response format %q", r.ResponseFormat.Type)
	}
	return nil
}

type HunyuanMessage struct {
	Role    string         `json:"role"`
	Content HunyuanContent `json:"content"`
}

// HunyuanContent supports both sides of the OpenAI-compatible contract:
// requests use an array of text/image parts, while chat-completion responses
// normally return a plain string.
type HunyuanContent []HunyuanContentPart

func (c *HunyuanContent) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*c = HunyuanContent{{Type: "text", Text: text}}
		return nil
	}
	var parts []HunyuanContentPart
	if err := json.Unmarshal(data, &parts); err != nil {
		return fmt.Errorf("HunyuanOCR message content is neither text nor parts: %w", err)
	}
	*c = parts
	return nil
}

type HunyuanContentPart struct {
	Type     string           `json:"type"`
	Text     string           `json:"text,omitempty"`
	ImageURL *HunyuanImageURL `json:"image_url,omitempty"`
}

type HunyuanImageURL struct {
	URL string `json:"url"`
}

type HunyuanResponseFormat struct {
	Type string `json:"type"`
}

type HunyuanChatResponse struct {
	ID      string           `json:"id"`
	Model   string           `json:"model"`
	Choices []HunyuanChoice  `json:"choices"`
	Usage   HunyuanUsage     `json:"usage"`
	Error   *HunyuanAPIError `json:"error,omitempty"`
}

type HunyuanChoice struct {
	Index        int            `json:"index"`
	Message      HunyuanMessage `json:"message"`
	FinishReason string         `json:"finish_reason"`
}

type HunyuanUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type HunyuanAPIError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    any    `json:"code"`
}

type HunyuanModelsResponse struct {
	Object string             `json:"object"`
	Data   []HunyuanModelInfo `json:"data"`
	Error  *HunyuanAPIError   `json:"error,omitempty"`
}

// HunyuanSpottingItem is the spotting_json contract published by
// Tencent-Hunyuan/HunyuanOCR. Box uses [xmin,ymin,xmax,ymax] in the model's
// 0..1000 coordinate space.
type HunyuanSpottingItem struct {
	Box  []float64 `json:"box"`
	Text string    `json:"text"`
}

type HunyuanModelInfo struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

// NewHunyuanOCRRequest creates a complete OpenAI-compatible request. It keeps
// prompt construction in one place so every execution path uses the same
// mode semantics and image encoding.
func NewHunyuanOCRRequest(model string, mode HunyuanOCRMode, mimeType string, image []byte, fields []string, targetLanguage string) (HunyuanChatRequest, error) {
	model = strings.TrimSpace(model)
	if model == "" {
		return HunyuanChatRequest{}, fmt.Errorf("HunyuanOCR model is required")
	}
	if len(image) == 0 {
		return HunyuanChatRequest{}, fmt.Errorf("HunyuanOCR image is empty")
	}
	prompt, responseFormat, err := hunyuanPrompt(mode, fields, targetLanguage)
	if err != nil {
		return HunyuanChatRequest{}, err
	}
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" {
		mimeType = "image/png"
	}
	request := HunyuanChatRequest{
		Model: model,
		Messages: []HunyuanMessage{{
			Role: "user",
			Content: HunyuanContent{
				{Type: "text", Text: prompt},
				{Type: "image_url", ImageURL: &HunyuanImageURL{URL: "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(image)}},
			},
		}},
		ResponseFormat: responseFormat,
	}
	if err := request.Validate(); err != nil {
		return HunyuanChatRequest{}, err
	}
	return request, nil
}

func hunyuanPrompt(mode HunyuanOCRMode, fields []string, targetLanguage string) (string, *HunyuanResponseFormat, error) {
	switch mode {
	case HunyuanOCRModeSpotting:
		return "检测并识别图中所有的文字行，请按从上到下、从左到右的阅读顺序进行识别。 输出格式为 JSON 数组，每个元素必须包含：\"box\": [xmin, ymin, xmax, ymax]（坐标需归一化到 [0, 1000] 范围内）；\"text\": \"识别出的文字内容\"。 注意：请直接输出 JSON 数组，不要包含任何多余的描述性文字。", nil, nil
	case HunyuanOCRModeDocumentParsing:
		return "提取文档正文并按阅读顺序输出 Markdown；表格使用 HTML，公式使用 LaTeX，忽略页眉页脚。", nil, nil
	case HunyuanOCRModeGeneralParsing:
		return "提取图中的全部文字。", nil, nil
	case HunyuanOCRModeInformationExtract:
		if len(fields) == 0 {
			return "", nil, fmt.Errorf("information extraction requires at least one field")
		}
		encoded, err := json.Marshal(fields)
		if err != nil {
			return "", nil, err
		}
		return "提取图片中的字段并严格返回 JSON 对象，字段列表为: " + string(encoded), &HunyuanResponseFormat{Type: "json_object"}, nil
	case HunyuanOCRModeTranslation:
		targetLanguage = strings.TrimSpace(targetLanguage)
		if targetLanguage == "" {
			return "", nil, fmt.Errorf("translation requires target language")
		}
		return "先提取文字，再将内容翻译为" + targetLanguage + "；文档忽略页眉页脚，表格使用 HTML，公式使用 LaTeX。", nil, nil
	default:
		return "", nil, fmt.Errorf("unsupported HunyuanOCR mode %q", mode)
	}
}

func (r HunyuanChatResponse) Text() (string, error) {
	if r.Error != nil && strings.TrimSpace(r.Error.Message) != "" {
		return "", fmt.Errorf("HunyuanOCR API error: %s", strings.TrimSpace(r.Error.Message))
	}
	if len(r.Choices) == 0 {
		return "", fmt.Errorf("HunyuanOCR response contains no choices")
	}
	var parts []string
	for _, part := range r.Choices[0].Message.Content {
		if text := strings.TrimSpace(part.Text); text != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return "", fmt.Errorf("HunyuanOCR response contains no text")
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), nil
}

func (r HunyuanChatResponse) StructuredObject() (json.RawMessage, error) {
	text, err := r.Text()
	if err != nil {
		return nil, err
	}
	return JSONRawObject(bytes.TrimSpace([]byte(text)))
}

// Spotting strictly decodes the official spotting_json shape. It deliberately
// rejects prose and partial JSON so malformed coordinates cannot reach chunks.
func (r HunyuanChatResponse) Spotting() ([]HunyuanSpottingItem, error) {
	text, err := r.Text()
	if err != nil {
		return nil, err
	}
	return ParseHunyuanSpotting(text)
}

func ParseHunyuanSpotting(value string) ([]HunyuanSpottingItem, error) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "```") {
		lines := strings.Split(value, "\n")
		if len(lines) < 3 || !strings.HasPrefix(strings.TrimSpace(lines[len(lines)-1]), "```") {
			return nil, fmt.Errorf("HunyuanOCR spotting response has an unterminated code fence")
		}
		value = strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	}
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.DisallowUnknownFields()
	var items []HunyuanSpottingItem
	if err := decoder.Decode(&items); err != nil {
		return nil, fmt.Errorf("decode HunyuanOCR spotting_json: %w", err)
	}
	if err := ensureJSONEOF(decoder); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("HunyuanOCR spotting_json contains no text items")
	}
	for index := range items {
		item := &items[index]
		if len(item.Box) != 4 {
			return nil, fmt.Errorf("HunyuanOCR spotting_json item %d box must contain four coordinates", index)
		}
		for _, coordinate := range item.Box {
			if math.IsNaN(coordinate) || math.IsInf(coordinate, 0) || coordinate < 0 || coordinate > 1000 {
				return nil, fmt.Errorf("HunyuanOCR spotting_json item %d coordinate is outside 0..1000", index)
			}
		}
		if item.Box[2] < item.Box[0] || item.Box[3] < item.Box[1] {
			return nil, fmt.Errorf("HunyuanOCR spotting_json item %d box has negative size", index)
		}
		item.Text = strings.TrimSpace(item.Text)
		if item.Text == "" {
			return nil, fmt.Errorf("HunyuanOCR spotting_json item %d text is empty", index)
		}
	}
	return items, nil
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err == io.EOF {
		return nil
	} else if err != nil {
		return fmt.Errorf("decode HunyuanOCR spotting_json trailing data: %w", err)
	}
	return fmt.Errorf("HunyuanOCR spotting_json contains trailing data")
}
