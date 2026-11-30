package data

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	pkgauthn "github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

// storageServiceUploader uploads via the storage microservice (initiate → PUT → confirm).
type storageServiceUploader struct {
	baseURL string
	client  *http.Client
	log     *slog.Logger
}

// NewStorageServiceUploader creates an uploader that calls /v1/file/* on the storage service.
func NewStorageServiceUploader(c *conf.Storage, logger *slog.Logger) knowledgebiz.S3Uploader {
	l := logger.With("module", "data/storage_service")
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
		"biz_type":   3,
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
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("storage object key is required")
	}
	query := url.Values{}
	query.Set("object_key", key)
	query.Set("expires_in", "600")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.baseURL+"/v1/file/download-url?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	if err := u.applyAuthHeaders(ctx, req); err != nil {
		return nil, err
	}
	resp, err := u.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request storage download URL: %w", err)
	}
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if readErr != nil {
		return nil, fmt.Errorf("read storage download URL response: %w", readErr)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("request storage download URL: status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		DownloadURL string `json:"downloadUrl"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode storage download URL response: %w", err)
	}
	if strings.TrimSpace(out.DownloadURL) == "" {
		return nil, fmt.Errorf("storage download URL response is empty")
	}
	downloadReq, err := http.NewRequestWithContext(ctx, http.MethodGet, out.DownloadURL, nil)
	if err != nil {
		return nil, err
	}
	downloadResp, err := u.client.Do(downloadReq)
	if err != nil {
		return nil, fmt.Errorf("download storage object: %w", err)
	}
	if downloadResp.StatusCode < 200 || downloadResp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(downloadResp.Body, 512))
		_ = downloadResp.Body.Close()
		return nil, fmt.Errorf("download storage object: status %d: %s", downloadResp.StatusCode, strings.TrimSpace(string(body)))
	}
	return downloadResp.Body, nil
}

func (u *storageServiceUploader) DeleteObject(ctx context.Context, key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return fmt.Errorf("storage object key is required")
	}
	fileID, err := strconv.ParseInt(key, 10, 64)
	if err != nil || fileID <= 0 {
		fileID, err = u.resolveFileIDByObjectKey(ctx, key)
		if err != nil {
			return fmt.Errorf("resolve storage file id for key %q: %w", key, err)
		}
		if fileID == 0 {
			u.log.Warn("storage object not found during delete, skipping", "object_key", key)
			return nil
		}
	}
	if _, err := u.postJSON(ctx, u.baseURL+"/v1/file/delete", map[string]any{"id": fileID}); err != nil {
		return fmt.Errorf("storage delete file %d (key %q): %w", fileID, key, err)
	}
	return nil
}

func (u *storageServiceUploader) resolveFileIDByObjectKey(ctx context.Context, objectKey string) (int64, error) {
	const pageSize = 200
	for page := 1; page <= 50; page++ {
		query := url.Values{}
		query.Set("parent_id", "0")
		query.Set("type", "file")
		query.Set("page", strconv.Itoa(page))
		query.Set("page_size", strconv.Itoa(pageSize))
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.baseURL+"/v1/file/list?"+query.Encode(), nil)
		if err != nil {
			return 0, err
		}
		if err := u.applyAuthHeaders(ctx, req); err != nil {
			return 0, err
		}
		resp, err := u.client.Do(req)
		if err != nil {
			return 0, fmt.Errorf("list storage files: %w", err)
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			return 0, fmt.Errorf("read storage list response: %w", readErr)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return 0, fmt.Errorf("list storage files: status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
		}
		var out struct {
			Items []map[string]any `json:"items"`
			Total int64            `json:"total"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return 0, fmt.Errorf("decode storage list response: %w", err)
		}
		for _, item := range out.Items {
			key := jsonString(item["object_key"])
			if key == "" {
				key = jsonString(item["objectKey"])
			}
			if key == objectKey {
				if id := jsonInt64(item["id"]); id > 0 {
					return id, nil
				}
			}
		}
		if len(out.Items) < pageSize || int64(page*pageSize) >= out.Total {
			break
		}
	}
	return 0, nil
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
	if err := u.applyAuthHeaders(ctx, req); err != nil {
		return nil, err
	}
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

func (u *storageServiceUploader) applyAuthHeaders(ctx context.Context, req *http.Request) error {
	if tr, ok := transport.FromServerContext(ctx); ok {
		if ht, ok := tr.(khttp.Transporter); ok {
			if slug := ht.RequestHeader().Get("X-Tenant-Slug"); slug != "" {
				req.Header.Set("X-Tenant-Slug", slug)
			}
		}
	}
	codec := pkgauthn.DefaultInternalTokenCodec()
	var (
		token string
		err   error
	)
	if claims, ok := pkgauthn.FromContext(ctx); ok {
		if tenantID := middleware.GetTenantIDFromContext(ctx); tenantID > 0 {
			claims.TenantID = tenantID
		}
		token, err = codec.Sign(claims)
	} else {
		token, err = codec.SignService("mindcore", middleware.GetTenantIDFromContext(ctx))
	}
	if err != nil {
		return fmt.Errorf("sign storage internal token: %w", err)
	}
	req.Header.Set(pkgauthn.HeaderInternalToken, token)
	return nil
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
	case int:
		return int64(n)
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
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
