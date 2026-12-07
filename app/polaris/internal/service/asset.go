package service

import (
	"encoding/json"
	"io"
	stdhttp "net/http"
	"strings"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

const maxAssetUploadFormBytes = 6 << 20 // 6 MiB total multipart ceiling

// AssetService 提供 IAM 展示型图片上传与公共只读访问入口。
type AssetService struct {
	uc *biz.AssetUsecase
}

// NewAssetService 创建 AssetService。
func NewAssetService(uc *biz.AssetUsecase) *AssetService {
	return &AssetService{uc: uc}
}

// UploadAssetHTTP 处理 multipart 图片上传：POST /v1/assets/upload
func (s *AssetService) UploadAssetHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.Method != stdhttp.MethodPost {
		writeAssetJSONError(w, stdhttp.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	claims, ok := authn.FromContext(r.Context())
	if !ok || claims.TenantID <= 0 {
		writeAssetKratosError(w, authn.ErrUnauthorized)
		return
	}

	r.Body = stdhttp.MaxBytesReader(w, r.Body, maxAssetUploadFormBytes)
	if err := r.ParseMultipartForm(maxAssetUploadFormBytes); err != nil {
		writeAssetJSONError(w, stdhttp.StatusBadRequest, "INVALID_MULTIPART_REQUEST", "解析上传表单失败，请确认图片未超出大小限制")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeAssetJSONError(w, stdhttp.StatusBadRequest, "MISSING_FILE", "请选择要上传的图片文件")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxAssetUploadFormBytes+1))
	if err != nil {
		writeAssetJSONError(w, stdhttp.StatusBadRequest, "READ_FILE_FAILED", "读取上传图片失败")
		return
	}
	if len(data) > maxAssetUploadFormBytes {
		writeAssetJSONError(w, stdhttp.StatusRequestEntityTooLarge, "ASSET_TOO_LARGE", "上传图片超出最大允许体积")
		return
	}

	category := r.FormValue("category")
	oldURL := r.FormValue("old_url")
	key, assetURL, err := s.uc.UploadAsset(r.Context(), claims.TenantID, category, oldURL, data)
	if err != nil {
		writeAssetKratosError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(stdhttp.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"key": key,
		"url": assetURL,
	})
}

// ServeAssetHTTP 公共只读输出受管图片资源：GET /v1/assets/{key}
func (s *AssetService) ServeAssetHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if r.Method != stdhttp.MethodGet && r.Method != stdhttp.MethodHead {
		writeAssetJSONError(w, stdhttp.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/v1/assets/")
	body, contentType, err := s.uc.ReadAsset(r.Context(), key)
	if err != nil {
		writeAssetKratosError(w, err)
		return
	}
	defer body.Close()

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.WriteHeader(stdhttp.StatusOK)
	if r.Method == stdhttp.MethodHead {
		return
	}
	_, _ = io.Copy(w, body)
}

func writeAssetKratosError(w stdhttp.ResponseWriter, err error) {
	if ke := errors.FromError(err); ke != nil && ke.Code > 0 {
		writeAssetJSONError(w, int(ke.Code), ke.Reason, ke.Message)
		return
	}
	writeAssetJSONError(w, stdhttp.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
}

func writeAssetJSONError(w stdhttp.ResponseWriter, code int, reason, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":    code,
		"reason":  reason,
		"message": message,
	})
}
