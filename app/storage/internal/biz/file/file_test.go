package file

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/storage/v1"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
)

type stubFileRepo struct {
	mu          sync.Mutex
	byObjectKey map[string]*ent.File
	created     []*ent.File
	nextID      int64
}

func newStubFileRepo() *stubFileRepo {
	return &stubFileRepo{
		byObjectKey: make(map[string]*ent.File),
		nextID:      1,
	}
}

func (r *stubFileRepo) FindByID(ctx context.Context, tenantID int64, id int64) (*ent.File, error) {
	return nil, ErrFileNotFound
}

func (r *stubFileRepo) FindByObjectKey(ctx context.Context, objectKey string) (*ent.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if f, ok := r.byObjectKey[objectKey]; ok {
		return f, nil
	}
	return nil, ErrFileNotFound
}

func (r *stubFileRepo) List(ctx context.Context, tenantID int64, pageSize int32, page int32, parentID int64, fileType string, orderBy string) ([]*ent.File, int32, error) {
	return nil, 0, nil
}

func (r *stubFileRepo) Create(ctx context.Context, f *ent.File) (*ent.File, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	copied := *f
	copied.ID = r.nextID
	r.nextID++
	r.created = append(r.created, &copied)
	if copied.ObjectKey != "" {
		r.byObjectKey[copied.ObjectKey] = &copied
	}
	return &copied, nil
}

func (r *stubFileRepo) Update(ctx context.Context, f *ent.File) (*ent.File, error) {
	return f, nil
}

func (r *stubFileRepo) Delete(ctx context.Context, tenantID int64, id int64) error {
	return nil
}

func (r *stubFileRepo) BatchDelete(ctx context.Context, tenantID int64, ids []int64) error {
	return nil
}

func (r *stubFileRepo) FindBySHA256(ctx context.Context, tenantID int64, bizType int32, sha256 string) (*ent.File, error) {
	return nil, nil
}

func (r *stubFileRepo) ListByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) ([]*ent.File, error) {
	return nil, nil
}

func (r *stubFileRepo) ListByParentID(ctx context.Context, tenantID int64, parentID int64) ([]*ent.File, error) {
	return nil, nil
}

func (r *stubFileRepo) HasChildren(ctx context.Context, tenantID int64, parentID int64) (bool, error) {
	return false, nil
}

func (r *stubFileRepo) UpdateTreePath(ctx context.Context, id int64, level int32, tree string) error {
	return nil
}

func (r *stubFileRepo) DeleteByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) error {
	return nil
}

type stubS3Client struct {
	presignGetFn func(ctx context.Context, bucket, key string, expires time.Duration) (string, error)
	getCalls     atomic.Int32
}

func (s *stubS3Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	return true, nil
}
func (s *stubS3Client) MakeBucket(ctx context.Context, bucket string, region string) error {
	return nil
}
func (s *stubS3Client) PresignedPutObject(ctx context.Context, bucket, key string, expires time.Duration) (string, error) {
	return "https://s3.local/put/" + bucket + "/" + key, nil
}
func (s *stubS3Client) PresignedPutObjectWithContentType(ctx context.Context, bucket, key, contentType string, expires time.Duration) (string, error) {
	return "https://s3.local/put/" + bucket + "/" + key, nil
}
func (s *stubS3Client) PresignedGetObject(ctx context.Context, bucket, key string, expires time.Duration) (string, error) {
	s.getCalls.Add(1)
	if s.presignGetFn != nil {
		return s.presignGetFn(ctx, bucket, key, expires)
	}
	return "https://s3.local/get/" + bucket + "/" + key, nil
}
func (s *stubS3Client) RemoveObject(ctx context.Context, bucket, key string) error { return nil }
func (s *stubS3Client) CopyObject(ctx context.Context, srcBucket, srcKey, dstBucket, dstKey string) error {
	return nil
}
func (s *stubS3Client) HeadObject(ctx context.Context, bucket, key string) (bool, error) {
	return true, nil
}
func (s *stubS3Client) CreateMultipartUpload(ctx context.Context, bucket, key, contentType string) (string, error) {
	return "upload-mp-1", nil
}
func (s *stubS3Client) PresignedUploadPart(ctx context.Context, bucket, key, uploadID string, partNumber int32, expires time.Duration) (string, error) {
	return fmt.Sprintf("https://s3.local/part/%s/%s/%d", bucket, key, partNumber), nil
}
func (s *stubS3Client) CompleteMultipartUpload(ctx context.Context, bucket, key, uploadID string, parts []CompletedPart) error {
	return nil
}
func (s *stubS3Client) AbortMultipartUpload(ctx context.Context, bucket, key, uploadID string) error {
	return nil
}

type stubS3Manager struct {
	client S3Client
	bucket string
}

func (m *stubS3Manager) GetClient(ctx context.Context, tenantID int64) (S3Client, error) {
	return m.client, nil
}
func (m *stubS3Manager) GetDefaultBucket(tenantID int64) string { return m.bucket }
func (m *stubS3Manager) GetPlatformClient() S3Client            { return m.client }
func (m *stubS3Manager) GetPlatformBucket() string              { return m.bucket }
func (m *stubS3Manager) InvalidateClient(tenantID int64)        {}

func newTestUsecase(repo *stubFileRepo, s3Client *stubS3Client) *FileUsecase {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewFileUsecase(repo, &stubS3Manager{
		client: s3Client,
		bucket: "default-bucket",
	}, logger)
}

func TestGetDownloadUrl_TenantIsolation(t *testing.T) {
	repo := newStubFileRepo()
	repo.byObjectKey["2/0/secret.pdf"] = &ent.File{
		ID:        100,
		TenantID:  2,
		Bucket:    "tenant2-bucket",
		ObjectKey: "2/0/secret.pdf",
	}
	repo.byObjectKey["1/0/owned.pdf"] = &ent.File{
		ID:        101,
		TenantID:  1,
		Bucket:    "tenant1-bucket",
		ObjectKey: "1/0/owned.pdf",
	}

	s3Client := &stubS3Client{}
	uc := newTestUsecase(repo, s3Client)

	tenant1Ctx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "10",
		UserID:      10,
		TenantID:    1,
		IsSuper:     false,
	})

	// 1. 跨租户（DB 有记录，归属租户 2）必须拒绝
	if _, err := uc.GetDownloadUrlWithAuth(tenant1Ctx, &v1.GetDownloadUrlRequest{ObjectKey: "2/0/secret.pdf"}); !errors.Is(err, ErrTenantIsolation) {
		t.Fatalf("expected ErrTenantIsolation for cross-tenant DB record, got %v", err)
	}

	// 2. 跨租户（DB 无记录，前缀属于其他租户或共享前缀数字 10/）必须拒绝
	for _, key := range []string{"2/0/untracked.pdf", "10/0/collision.pdf", "other/file.pdf"} {
		if _, err := uc.GetDownloadUrlWithAuth(tenant1Ctx, &v1.GetDownloadUrlRequest{ObjectKey: key}); !errors.Is(err, ErrTenantIsolation) {
			t.Fatalf("expected ErrTenantIsolation for key %q, got %v", key, err)
		}
	}

	// 3. 路径穿越字符必须拒绝
	for _, key := range []string{"1/../2/secret.pdf", "1/0/..\\2\\secret.pdf", "/1/0/owned.pdf"} {
		if _, err := uc.GetDownloadUrlWithAuth(tenant1Ctx, &v1.GetDownloadUrlRequest{ObjectKey: key}); !errors.Is(err, ErrTenantIsolation) {
			t.Fatalf("expected ErrTenantIsolation for traversal key %q, got %v", key, err)
		}
	}

	if got := s3Client.getCalls.Load(); got != 0 {
		t.Fatalf("expected 0 S3 presign calls for rejected requests, got %d", got)
	}

	// 4. 同租户 DB 记录放行并使用记录中的 bucket
	info, err := uc.GetDownloadUrlWithAuth(tenant1Ctx, &v1.GetDownloadUrlRequest{ObjectKey: "1/0/owned.pdf"})
	if err != nil {
		t.Fatalf("expected owned file to succeed, got %v", err)
	}
	if !strings.Contains(info.DownloadUrl, "tenant1-bucket/1/0/owned.pdf") {
		t.Fatalf("unexpected download url: %s", info.DownloadUrl)
	}

	// 5. 同租户合法前缀（DB 无记录）放行
	info, err = uc.GetDownloadUrlWithAuth(tenant1Ctx, &v1.GetDownloadUrlRequest{ObjectKey: "1/0/legacy-untracked.pdf"})
	if err != nil {
		t.Fatalf("expected same-tenant prefix to succeed, got %v", err)
	}
	if !strings.Contains(info.DownloadUrl, "default-bucket/1/0/legacy-untracked.pdf") {
		t.Fatalf("unexpected download url: %s", info.DownloadUrl)
	}

	// 6. BatchGetDownloadUrlsWithAuth 夹带跨租户 key 必须拒绝
	if _, err := uc.BatchGetDownloadUrlsWithAuth(tenant1Ctx, &v1.BatchGetDownloadUrlsRequest{
		ObjectKeys: []string{"1/0/owned.pdf", "2/0/secret.pdf"},
	}); !errors.Is(err, ErrTenantIsolation) {
		t.Fatalf("expected ErrTenantIsolation for cross-tenant batch request, got %v", err)
	}

	// 7. 超管允许跨租户访问合法 key，但仍拒绝路径穿越 key
	superCtx := authn.NewContext(context.Background(), authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "1",
		UserID:      1,
		TenantID:    1,
		IsSuper:     true,
	})
	if _, err := uc.GetDownloadUrlWithAuth(superCtx, &v1.GetDownloadUrlRequest{ObjectKey: "2/0/secret.pdf"}); err != nil {
		t.Fatalf("expected superadmin cross-tenant download to succeed, got %v", err)
	}
	if _, err := uc.GetDownloadUrlWithAuth(superCtx, &v1.GetDownloadUrlRequest{ObjectKey: "2/../1/secret.pdf"}); !errors.Is(err, ErrTenantIsolation) {
		t.Fatalf("expected superadmin traversal key to be rejected, got %v", err)
	}
}

func TestUploadSanitizesTraversalFileName(t *testing.T) {
	repo := newStubFileRepo()
	s3Client := &stubS3Client{}
	uc := newTestUsecase(repo, s3Client)

	cases := []string{
		"../../etc/passwd",
		`..\..\windows\secret.txt`,
		"dir/sub/..evil..name.pdf",
		"..",
		"../../",
	}

	for _, name := range cases {
		if _, err := uc.InitiateUpload(context.Background(), 7, 42, &InitiateUploadRequest{
			ParentID: 0,
			Name:     name,
			Size:     128,
			MimeType: "application/octet-stream",
		}); err != nil {
			t.Fatalf("InitiateUpload(%q) failed: %v", name, err)
		}

		if _, err := uc.InitiateMultipartUpload(context.Background(), 7, 42, &InitiateUploadRequest{
			ParentID: 0,
			Name:     name,
			Size:     128,
			MimeType: "application/octet-stream",
		}); err != nil {
			t.Fatalf("InitiateMultipartUpload(%q) failed: %v", name, err)
		}
	}

	if len(repo.created) != len(cases)*2 {
		t.Fatalf("expected %d created records, got %d", len(cases)*2, len(repo.created))
	}

	for _, f := range repo.created {
		if !strings.HasPrefix(f.ObjectKey, "7/0/") {
			t.Fatalf("objectKey %q must start with 7/0/", f.ObjectKey)
		}
		if strings.Contains(f.ObjectKey, "..") || strings.Contains(f.ObjectKey, "\\") {
			t.Fatalf("objectKey %q contains unsafe traversal characters", f.ObjectKey)
		}
		// 仅允许 <tenantID>/<parentID>/<filename> 三段，不能通过额外 "/" 跳出目录
		if parts := strings.Split(f.ObjectKey, "/"); len(parts) != 3 {
			t.Fatalf("objectKey %q must have exactly 3 segments, got %d", f.ObjectKey, len(parts))
		}
	}
}

func TestBatchGetDownloadUrls_BoundedConcurrencyAndPanicRecovery(t *testing.T) {
	repo := newStubFileRepo()
	var current atomic.Int32
	var maxObserved atomic.Int32

	s3Client := &stubS3Client{
		presignGetFn: func(ctx context.Context, bucket, key string, expires time.Duration) (string, error) {
			active := current.Add(1)
			for {
				prev := maxObserved.Load()
				if active <= prev || maxObserved.CompareAndSwap(prev, active) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			current.Add(-1)
			return "https://s3.local/get/" + bucket + "/" + key, nil
		},
	}
	uc := newTestUsecase(repo, s3Client)

	keys := make([]string, 25)
	for i := range keys {
		keys[i] = fmt.Sprintf("1/0/file-%d.txt", i)
	}

	urls, err := uc.BatchGetDownloadUrls(context.Background(), 1, keys, 600)
	if err != nil {
		t.Fatalf("BatchGetDownloadUrls failed: %v", err)
	}
	if len(urls) != len(keys) {
		t.Fatalf("expected %d urls, got %d", len(keys), len(urls))
	}
	if observed := maxObserved.Load(); observed > maxBatchDownloadConcurrency {
		t.Fatalf("max concurrency %d exceeded limit %d", observed, maxBatchDownloadConcurrency)
	}

	// 验证子 goroutine panic 时能够 recover 返回 error 而非崩溃进程
	panicClient := &stubS3Client{
		presignGetFn: func(ctx context.Context, bucket, key string, expires time.Duration) (string, error) {
			panic("simulated s3 panic")
		},
	}
	panicUC := newTestUsecase(repo, panicClient)
	if _, err := panicUC.BatchGetDownloadUrls(context.Background(), 1, []string{"1/0/a.txt"}, 600); err == nil {
		t.Fatalf("expected error after panic recovery, got nil")
	}
}
