package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	pkgauth "github.com/aqcool/cool-platform/pkg/auth"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

// storageServiceUploader uploads via the storage microservice (initiate → PUT → confirm).
type storageServiceUploader struct {
	baseURL string
	client  *http.Client
	log     *log.Helper
}

// NewStorageServiceUploader creates an uploader that calls /v1/file/* on the storage service.
func NewStorageServiceUploader(c *conf.Storage, logger log.Logger) biz.S3Uploader {
	l := log.NewHelper(log.With(logger, "module", "data/storage_service"))
	base := strings.TrimRight(c.ServiceURL, "/")
	if base == "" {
		return &noopS3Uploader{log: l}
	}
	return &storageServiceUploader{
		baseURL: base,
		client:  &http.Client{Timeout: 120 * time.Second},
		log:     l,
	}
}

func (u *storageServiceUploader) PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	name := key
	if i := strings.LastIndex(key, "/"); i >= 0 && i < len(key)-1 {
		name = key[i+1:]
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("read upload body: %w", err)
	}
	ref, err := u.uploadBytes(ctx, name, contentType, int64(len(body)), body)
	if err != nil {
		return "", err
	}
	if ref.ObjectKey != "" {
		return ref.ObjectKey, nil
	}
	return fmt.Sprintf("%d", ref.FileID), nil
}

func (u *storageServiceUploader) uploadBytes(ctx context.Context, name, mimeType string, size int64, body []byte) (*uploadedObject, error) {
	initBody := map[string]any{
		"parent_id":  0,
		"name":       name,
		"size":       size,
		"mime_type":  mimeType,
		"biz_type":   3, // document
		"visibility": 1,
	}
	initResp, err := u.postJSON(ctx, u.baseURL+"/v1/file/initiate-upload", initBody)
	if err != nil {
		return nil, fmt.Errorf("storage initiate-upload: %w", err)
	}
	uploadURL, _ := initResp["upload_url"].(string)
	fileID := jsonInt64(initResp["file_id"])
	if fileID == 0 {
		return nil, fmt.Errorf("storage initiate-upload: missing file_id")
	}
	if uploadURL != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", mimeType)
		resp, err := u.client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("storage PUT object: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return nil, fmt.Errorf("storage PUT object: status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
		}
	}
	confirmBody := map[string]any{"id": fileID}
	confirmResp, err := u.postJSON(ctx, u.baseURL+"/v1/file/confirm-upload", confirmBody)
	if err != nil {
		return nil, fmt.Errorf("storage confirm-upload: %w", err)
	}
	return &uploadedObject{
		FileID:    fileID,
		ObjectKey: jsonString(confirmResp["object_key"]),
		Bucket:    jsonString(confirmResp["bucket"]),
	}, nil
}

type uploadedObject struct {
	FileID    int64
	ObjectKey string
	Bucket    string
}

func (u *storageServiceUploader) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("storage service download not implemented for key %q: use storage /v1/file/download-url", key)
}

func (u *storageServiceUploader) DeleteObject(ctx context.Context, key string) error {
	return fmt.Errorf("storage service delete not implemented for key %q", key)
}

func (u *storageServiceUploader) GenerateObjectKey(tenantID int64, knowledgeID int64, documentID int64, filename string) string {
	return fmt.Sprintf("%d/%d/%d/%s", tenantID, knowledgeID, documentID, filename)
}

func (u *storageServiceUploader) postJSON(ctx context.Context, url string, body map[string]any) (map[string]any, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	u.applyAuthHeaders(ctx, req)
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("storage service unavailable at %s: %w", u.baseURL, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return out, nil
}

func (u *storageServiceUploader) applyAuthHeaders(ctx context.Context, req *http.Request) {
	if tr, ok := transport.FromServerContext(ctx); ok {
		if ht, ok := tr.(khttp.Transporter); ok {
			for _, key := range []string{"Authorization", "X-Tenant-Slug", "X-User-ID", "X-Tenant-ID", "X-User-Access"} {
				if v := ht.RequestHeader().Get(key); v != "" {
					req.Header.Set(key, v)
				}
			}
		}
	}
	if auth, ok := pkgauth.FromContext(ctx); ok && auth != nil {
		req.Header.Set("X-User-ID", fmt.Sprintf("%d", auth.UserID))
		req.Header.Set("X-Tenant-ID", fmt.Sprintf("%d", auth.TenantID))
		if auth.Access != "" {
			req.Header.Set("X-User-Access", string(auth.Access))
		}
	}
	if tid := middleware.GetTenantIDFromContext(ctx); tid > 0 {
		req.Header.Set("X-Tenant-ID", fmt.Sprintf("%d", tid))
	}
}

func jsonInt64(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	case int64:
		return n
	default:
		return 0
	}
}

func jsonString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
