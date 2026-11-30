package data

import (
	"context"
	"fmt"
	"path"
	"time"

	"github.com/aqcool/cool-platform/app/storage/internal/biz"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

var _ biz.BucketManager = (*BucketManagerImpl)(nil)

var ProviderBucketManager = wire.NewSet(NewBucketManagerImpl)

type BucketManagerImpl struct {
	bucketName string
	s3         *S3Client
	log        *log.Helper
}

func NewBucketManagerImpl(c *conf.Storage, s3Client *S3Client, logger log.Logger) biz.BucketManager {
	return &BucketManagerImpl{
		bucketName: c.Bucket.Name,
		s3:         s3Client,
		log:        log.NewHelper(log.With(logger, "module", "data/bucket-manager")),
	}
}

func (b *BucketManagerImpl) GetDefaultBucket() string {
	return b.bucketName
}

func (b *BucketManagerImpl) GenerateObjectKey(tenantID int64, bizType biz.BizType, filename string) string {
	ext := path.Ext(filename)
	return fmt.Sprintf("%d/%d/%s", tenantID, bizType, fmt.Sprintf("%d%s", time.Now().UnixNano(), ext))
}

func (b *BucketManagerImpl) GenerateUploadURL(ctx context.Context, bucket, objectKey string) (string, int64, error) {
	url, err := b.s3.PresignedPutObject(ctx, bucket, objectKey, 3600*time.Second)
	return url, 3600, err
}

func (b *BucketManagerImpl) GenerateDownloadURL(ctx context.Context, bucket, objectKey string, expiresIn int64) (string, int64, error) {
	url, err := b.s3.PresignedGetObject(ctx, bucket, objectKey, time.Duration(expiresIn)*time.Second)
	return url, expiresIn, err
}

func (b *BucketManagerImpl) DeleteObject(ctx context.Context, bucket, objectKey string) error {
	return b.s3.RemoveObject(ctx, bucket, objectKey)
}
