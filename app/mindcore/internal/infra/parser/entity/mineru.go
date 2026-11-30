package entity

import (
	"encoding/json"
	"fmt"
	"strings"
)

type MinerUTaskState string

const (
	MinerUTaskStatePending MinerUTaskState = "pending"
	MinerUTaskStateRunning MinerUTaskState = "running"
	MinerUTaskStateDone    MinerUTaskState = "done"
	MinerUTaskStateFailed  MinerUTaskState = "failed"
)

// MinerURequestOptions models the common multipart options used by both
// POST /tasks and POST /file_parse. File bytes are supplied by the HTTP
// adapter; this type only represents task semantics.
type MinerURequestOptions struct {
	ParseMethod        string   `json:"parse_method,omitempty"`
	Backend            string   `json:"backend,omitempty"`
	LangList           []string `json:"lang_list,omitempty"`
	StartPageID        *int     `json:"start_page_id,omitempty"`
	EndPageID          *int     `json:"end_page_id,omitempty"`
	ReturnMD           bool     `json:"return_md,omitempty"`
	ReturnModelOutput  bool     `json:"return_model_output,omitempty"`
	ReturnContentList  bool     `json:"return_content_list,omitempty"`
	ResponseFormatZip  bool     `json:"response_format_zip,omitempty"`
	ReturnOriginalFile bool     `json:"return_original_file,omitempty"`
}

func (o MinerURequestOptions) Validate() error {
	if o.StartPageID != nil && *o.StartPageID < 0 {
		return fmt.Errorf("MinerU start_page_id must be non-negative")
	}
	if o.EndPageID != nil && *o.EndPageID < 0 {
		return fmt.Errorf("MinerU end_page_id must be non-negative")
	}
	if o.StartPageID != nil && o.EndPageID != nil && *o.EndPageID < *o.StartPageID {
		return fmt.Errorf("MinerU end_page_id must not be less than start_page_id")
	}
	if method := strings.TrimSpace(o.ParseMethod); method != "" && method != "auto" && method != "txt" && method != "ocr" {
		return fmt.Errorf("unsupported MinerU parse_method %q", o.ParseMethod)
	}
	return nil
}

type MinerUTaskSubmitResponse struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data *MinerUTaskSubmitData `json:"data"`
}

type MinerUTaskSubmitData struct {
	TaskID      string `json:"task_id"`
	State       string `json:"state"`
	QueuedAhead int    `json:"queued_ahead"`
}

type MinerUTaskStatusResponse struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data *MinerUTaskStatusData `json:"data"`
}

type MinerUTaskStatusData struct {
	TaskID      string `json:"task_id"`
	State       string `json:"state"`
	QueuedAhead int    `json:"queued_ahead"`
	Progress    *int   `json:"progress"`
	Error       string `json:"err_msg"`
}

func (d MinerUTaskStatusData) Terminal() bool {
	state := MinerUTaskState(strings.ToLower(strings.TrimSpace(d.State)))
	return state == MinerUTaskStateDone || state == MinerUTaskStateFailed
}

type MinerUTaskResultResponse struct {
	Code int                   `json:"code"`
	Msg  string                `json:"msg"`
	Data *MinerUTaskResultData `json:"data"`
}

type MinerUTaskResultData struct {
	TaskID          string `json:"task_id"`
	State           string `json:"state"`
	FullZipURL      string `json:"full_zip_url"`
	MarkdownURL     string `json:"md_url"`
	ContentListURL  string `json:"content_list_url"`
	MiddleJSONURL   string `json:"middle_json_url"`
	ModelJSONURL    string `json:"model_json_url"`
	OriginalFileURL string `json:"original_file_url"`
	Error           string `json:"err_msg"`
}

// MinerUBatchUploadRequest and MinerUBatchResultResponse model MinerU's
// official batch extraction API. The upload URLs are short-lived signed URLs;
// MindCore uploads the original bytes unchanged before polling the batch.
type MinerUBatchUploadRequest struct {
	Files        []MinerUBatchUploadFile `json:"files"`
	ModelVersion string                  `json:"model_version,omitempty"`
}

type MinerUBatchUploadFile struct {
	Name string `json:"name"`
}

func (r MinerUBatchUploadRequest) Validate() error {
	if len(r.Files) != 1 || strings.TrimSpace(r.Files[0].Name) == "" {
		return fmt.Errorf("MinerU batch upload requires exactly one named file")
	}
	return nil
}

type MinerUBatchUploadResponse struct {
	Code    int                    `json:"code"`
	Msg     string                 `json:"msg"`
	TraceID string                 `json:"trace_id"`
	Data    *MinerUBatchUploadData `json:"data"`
}

type MinerUBatchUploadData struct {
	BatchID  string   `json:"batch_id"`
	FileURLs []string `json:"file_urls"`
}

func (r MinerUBatchUploadResponse) Validate() error {
	if r.Code != 0 {
		return fmt.Errorf("MinerU batch upload failed: %s", r.Msg)
	}
	if r.Data == nil || strings.TrimSpace(r.Data.BatchID) == "" || len(r.Data.FileURLs) != 1 || strings.TrimSpace(r.Data.FileURLs[0]) == "" {
		return fmt.Errorf("MinerU batch upload returned an incomplete upload contract")
	}
	return nil
}

type MinerUBatchResultResponse struct {
	Code    int                    `json:"code"`
	Msg     string                 `json:"msg"`
	TraceID string                 `json:"trace_id"`
	Data    *MinerUBatchResultData `json:"data"`
}

type MinerUBatchResultData struct {
	BatchID       string                     `json:"batch_id"`
	ExtractResult []MinerUBatchExtractResult `json:"extract_result"`
}

type MinerUBatchExtractResult struct {
	FileName   string `json:"file_name"`
	State      string `json:"state"`
	FullZipURL string `json:"full_zip_url"`
	Error      string `json:"err_msg"`
}

func (r MinerUBatchResultResponse) Validate() error {
	if r.Code != 0 {
		return fmt.Errorf("MinerU batch result failed: %s", r.Msg)
	}
	if r.Data == nil || strings.TrimSpace(r.Data.BatchID) == "" || len(r.Data.ExtractResult) != 1 {
		return fmt.Errorf("MinerU batch result returned an incomplete result contract")
	}
	return nil
}

// MinerUContentListV2 is the page-oriented structured result introduced by
// MinerU 3.0. Content is intentionally RawMessage because its schema is a
// discriminated union: title, table, equation, image and code each have
// different content fields. The outer block and discriminator remain typed.
type MinerUContentListV2 [][]MinerUContentBlockV2

type MinerUContentBlockV2 struct {
	Type    string          `json:"type"`
	SubType string          `json:"sub_type,omitempty"`
	Content json.RawMessage `json:"content"`
	BBox    []int           `json:"bbox,omitempty"`
	Anchor  string          `json:"anchor,omitempty"`
}

type MinerUContentListBlock struct {
	Type          string   `json:"type"`
	Text          string   `json:"text,omitempty"`
	TextLevel     int      `json:"text_level,omitempty"`
	PageIndex     int      `json:"page_idx"`
	BBox          []int    `json:"bbox,omitempty"`
	ImagePath     string   `json:"img_path,omitempty"`
	ImageCaption  []string `json:"image_caption,omitempty"`
	ImageFootnote []string `json:"image_footnote,omitempty"`
	TableCaption  []string `json:"table_caption,omitempty"`
	TableFootnote []string `json:"table_footnote,omitempty"`
	TableBody     string   `json:"table_body,omitempty"`
	TextFormat    string   `json:"text_format,omitempty"`
	SubType       string   `json:"sub_type,omitempty"`
}

type MinerUModelBlock struct {
	Type        string    `json:"type"`
	BBox        []float64 `json:"bbox"`
	Angle       int       `json:"angle"`
	Score       *float64  `json:"score"`
	BlockTags   []string  `json:"block_tags"`
	Content     string    `json:"content"`
	Format      string    `json:"format"`
	ContentTags []string  `json:"content_tags"`
}

func (r MinerUTaskSubmitResponse) Validate() error {
	if r.Code != 0 {
		return fmt.Errorf("MinerU task submission failed: %s", r.Msg)
	}
	if r.Data == nil || r.Data.TaskID == "" {
		return fmt.Errorf("MinerU task submission returned no task_id")
	}
	return nil
}

func (r MinerUTaskStatusResponse) Validate() error {
	if r.Code != 0 {
		return fmt.Errorf("MinerU task status failed: %s", r.Msg)
	}
	if r.Data == nil || r.Data.TaskID == "" {
		return fmt.Errorf("MinerU task status returned no task_id")
	}
	return nil
}

func (r MinerUTaskResultResponse) Validate() error {
	if r.Code != 0 {
		return fmt.Errorf("MinerU task result failed: %s", r.Msg)
	}
	if r.Data == nil || r.Data.TaskID == "" {
		return fmt.Errorf("MinerU task result returned no task_id")
	}
	return nil
}
