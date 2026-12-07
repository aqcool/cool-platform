package biz

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-kratos/kratos/v3/errors"
)

const (
	AssetCategoryAvatar   = "avatar"
	AssetCategoryLogo     = "logo"
	AssetCategoryBranding = "branding"

	maxAvatarBytes   = 2 << 20 // 2 MiB
	maxBrandingBytes = 5 << 20 // 5 MiB
)

var (
	ErrAssetNotFound = errors.NotFound("ASSET_NOT_FOUND", "图片资源不存在")
)

var allowedAssetMIMEs = map[string]string{
	"image/png":                ".png",
	"image/jpeg":               ".jpg",
	"image/webp":               ".webp",
	"image/gif":                ".gif",
	"image/x-icon":             ".ico",
	"image/vnd.microsoft.icon": ".ico",
}

var extToContentType = map[string]string{
	"png":  "image/png",
	"jpg":  "image/jpeg",
	"jpeg": "image/jpeg",
	"webp": "image/webp",
	"gif":  "image/gif",
	"ico":  "image/x-icon",
}

// AssetStore 抽象租户级图片对象存储（按租户路由至 S3 或本地目录，无数据库文件表）。
type AssetStore interface {
	Put(ctx context.Context, tenantID int64, key, contentType string, data []byte) error
	Get(ctx context.Context, tenantID int64, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, tenantID int64, key string) error
}

// AssetUsecase 管理 IAM 展示型小图上传、替换清理与公共读取。
type AssetUsecase struct {
	store AssetStore
	log   *slog.Logger
}

// NewAssetUsecase 创建图片资产用例。
func NewAssetUsecase(store AssetStore, logger *slog.Logger) *AssetUsecase {
	var log *slog.Logger
	if logger != nil {
		log = logger.With("module", "biz/asset")
	}
	return &AssetUsecase{
		store: store,
		log:   log,
	}
}

// UploadAsset 上传并校验 IAM 展示型图片，成功写入后尽力清理同租户旧图。
func (uc *AssetUsecase) UploadAsset(ctx context.Context, tenantID int64, category, oldURL string, data []byte) (string, string, error) {
	if tenantID <= 0 {
		return "", "", errors.Forbidden("TENANT_REQUIRED", "缺少有效的租户上下文")
	}
	cat := strings.ToLower(strings.TrimSpace(category))
	if cat == "" {
		cat = AssetCategoryAvatar
	}
	maxSize, ok := maxSizeForCategory(cat)
	if !ok {
		return "", "", errors.BadRequest("INVALID_ASSET_CATEGORY", "仅支持 avatar、logo、branding 图片分类")
	}
	if len(data) == 0 {
		return "", "", errors.BadRequest("EMPTY_ASSET_FILE", "上传图片不能为空")
	}
	if len(data) > maxSize {
		return "", "", errors.BadRequest("ASSET_TOO_LARGE", fmt.Sprintf("图片大小不能超过 %d MB", maxSize>>20))
	}

	mimeType, ext, err := detectAllowedImageType(data)
	if err != nil {
		return "", "", err
	}

	var rnd [16]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", "", errors.InternalServer("ASSET_KEY_FAILED", "生成文件标识失败")
	}
	key := fmt.Sprintf("tenants/%d/%s/%s%s", tenantID, cat, hex.EncodeToString(rnd[:]), ext)

	if err := uc.store.Put(ctx, tenantID, key, mimeType, data); err != nil {
		return "", "", errors.InternalServer("ASSET_STORE_FAILED", "保存图片失败")
	}

	// 新图落盘后再尽力删除旧图，仅允许删除当前租户前缀下的受管图片，失败不阻断主流程。
	if oldKey, valid := parseManagedAssetKeyForTenant(oldURL, tenantID); valid && oldKey != key {
		if delErr := uc.store.Delete(ctx, tenantID, oldKey); delErr != nil && uc.log != nil {
			uc.log.Warn("cleanup replaced asset failed", slog.Int64("tenant_id", tenantID), slog.String("old_key", oldKey), slog.Any("error", delErr))
		}
	}

	return key, "/core/v1/assets/" + key, nil
}

// ReadAsset 按对象 Key 校验路径并读取图片流。
func (uc *AssetUsecase) ReadAsset(ctx context.Context, rawKey string) (io.ReadCloser, string, error) {
	tenantID, cleanKey, contentType, err := validateAssetKey(rawKey)
	if err != nil {
		return nil, "", err
	}
	rc, err := uc.store.Get(ctx, tenantID, cleanKey)
	if err != nil {
		return nil, "", err
	}
	return rc, contentType, nil
}

func maxSizeForCategory(category string) (int, bool) {
	switch category {
	case AssetCategoryAvatar:
		return maxAvatarBytes, true
	case AssetCategoryLogo, AssetCategoryBranding:
		return maxBrandingBytes, true
	default:
		return 0, false
	}
}

func detectAllowedImageType(data []byte) (mimeType, ext string, err error) {
	// 显式识别 ICO 文件头（00 00 01 00），避免 http.DetectContentType 误判为 application/octet-stream。
	if len(data) >= 4 && data[0] == 0x00 && data[1] == 0x00 && data[2] == 0x01 && data[3] == 0x00 {
		return "image/x-icon", ".ico", nil
	}
	detected := http.DetectContentType(data)
	// Strip optional parameters like "; charset=utf-8"
	if idx := strings.IndexByte(detected, ';'); idx >= 0 {
		detected = strings.TrimSpace(detected[:idx])
	}
	ext, ok := allowedAssetMIMEs[detected]
	if !ok {
		return "", "", errors.BadRequest("UNSUPPORTED_ASSET_TYPE", "仅支持 PNG、JPEG、WEBP、GIF、ICO 格式的图片文件")
	}
	return detected, ext, nil
}

func parseManagedAssetKeyForTenant(rawURL string, tenantID int64) (string, bool) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || tenantID <= 0 {
		return "", false
	}
	pathPart := trimmed
	if strings.Contains(trimmed, "://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return "", false
		}
		pathPart = parsed.Path
	} else if idx := strings.IndexAny(trimmed, "?#"); idx >= 0 {
		pathPart = trimmed[:idx]
	}

	idx := strings.Index(pathPart, "tenants/")
	if idx < 0 {
		return "", false
	}
	candidate := pathPart[idx:]
	parsedTenantID, cleanKey, _, err := validateAssetKey(candidate)
	if err != nil || parsedTenantID != tenantID {
		return "", false
	}
	return cleanKey, true
}

func validateAssetKey(rawKey string) (int64, string, string, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(rawKey), "/")
	if clean == "" || strings.Contains(clean, "..") || strings.Contains(clean, "\\") {
		return 0, "", "", ErrAssetNotFound
	}
	parts := strings.Split(clean, "/")
	if len(parts) != 4 || parts[0] != "tenants" {
		return 0, "", "", ErrAssetNotFound
	}
	var tenantID int64
	if _, err := fmt.Sscanf(parts[1], "%d", &tenantID); err != nil || tenantID <= 0 || fmt.Sprintf("%d", tenantID) != parts[1] {
		return 0, "", "", ErrAssetNotFound
	}
	if _, ok := maxSizeForCategory(parts[2]); !ok {
		return 0, "", "", ErrAssetNotFound
	}
	filename := parts[3]
	dotIdx := strings.LastIndexByte(filename, '.')
	if dotIdx <= 0 || dotIdx == len(filename)-1 {
		return 0, "", "", ErrAssetNotFound
	}
	stem := filename[:dotIdx]
	ext := strings.ToLower(filename[dotIdx+1:])
	if len(stem) < 16 || len(stem) > 64 {
		return 0, "", "", ErrAssetNotFound
	}
	for _, r := range stem {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return 0, "", "", ErrAssetNotFound
		}
	}
	contentType, ok := extToContentType[ext]
	if !ok {
		return 0, "", "", ErrAssetNotFound
	}
	return tenantID, clean, contentType, nil
}
