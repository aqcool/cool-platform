package data

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/conf"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// S3Client is an S3 protocol compatible storage client.
type S3Client struct {
	client         *s3.Client
	presignClient  *s3.Client // 用于生成预签名URL，使用public_endpoint
	bucket         string
	uploadExpire   int32
	downloadExpire int32
	log            *slog.Logger
}

// stripHost removes the scheme and host from a presigned URL, returning only the path and query.
// This allows the frontend to access files via the reverse proxy (e.g. nginx) using its own domain.
func stripHost(presignedURL string) string {
	u, err := url.Parse(presignedURL)
	if err != nil {
		return presignedURL
	}
	path := u.Path
	if u.RawQuery != "" {
		path += "?" + u.RawQuery
	}
	return path
}

// buildEndpoint ensures endpoint has protocol prefix.
func buildEndpoint(endpoint string, useSsl bool) string {
	if endpoint == "" {
		return ""
	}
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		if useSsl {
			return "https://" + endpoint
		}
		return "http://" + endpoint
	}
	return endpoint
}

// NewS3Client creates a new S3 client.
func NewS3Client(c *conf.Storage, logger *slog.Logger) (*S3Client, error) {
	l := logger.With("module", "data/s3-client")

	// Load AWS SDK configuration
	region := "us-east-1"
	if c.S3.Region != "" {
		region = c.S3.Region
	}

	awsCfg, err := awscfg.LoadDefaultConfig(context.TODO(),
		awscfg.WithRegion(region),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			c.S3.AccessKey,
			c.S3.SecretKey,
			"",
		)),
	)
	if err != nil {
		l.Error(fmt.Sprintf("failed to load AWS config: %v", err))
		return nil, err
	}

	// Create S3 client for internal operations
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if c.S3.Endpoint != "" {
			o.BaseEndpoint = aws.String(buildEndpoint(c.S3.Endpoint, c.S3.UseSsl))
		}
		if !c.S3.UseSsl {
			o.EndpointOptions.DisableHTTPS = true
		}
		// 强制使用路径样式，防止桶名被拼成子域名（MinIO/自建S3需要）
		o.UsePathStyle = true
	})

	// Create presign client for generating presigned URLs.
	// Uses public_endpoint when configured (for external/frontend access via reverse proxy),
	// otherwise falls back to the internal endpoint.
	presignEndpoint := c.S3.PublicEndpoint
	if presignEndpoint == "" {
		presignEndpoint = c.S3.Endpoint
	}
	presignSsl := c.S3.UseSsl
	if c.S3.PublicEndpoint != "" {
		presignSsl = true // 公网访问默认走 HTTPS
	}

	presignClient := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		if presignEndpoint != "" {
			o.BaseEndpoint = aws.String(buildEndpoint(presignEndpoint, presignSsl))
		}
		if !presignSsl {
			o.EndpointOptions.DisableHTTPS = true
		}
		o.UsePathStyle = true
	})

	uploadExpire := int32(3600)
	if c.Presign != nil && c.Presign.UploadExpires > 0 {
		uploadExpire = int32(c.Presign.UploadExpires)
	}

	downloadExpire := int32(3600)
	if c.Presign != nil && c.Presign.DownloadExpires > 0 {
		downloadExpire = int32(c.Presign.DownloadExpires)
	}

	s3Client := &S3Client{
		client:         client,
		presignClient:  presignClient,
		bucket:         c.Bucket.Name,
		uploadExpire:   uploadExpire,
		downloadExpire: downloadExpire,
		log:            l,
	}

	// Auto-create bucket if configured
	if c.Bucket.AutoCreate && c.Bucket.Name != "" {
		exists, err := s3Client.BucketExists(context.TODO(), c.Bucket.Name)
		if err != nil {
			l.Warn(fmt.Sprintf("failed to check bucket existence: %v", err))
		} else if !exists {
			if err := s3Client.MakeBucket(context.TODO(), c.Bucket.Name, region); err != nil {
				l.Warn(fmt.Sprintf("failed to auto-create bucket: %v", err))
			} else {
				l.Info(fmt.Sprintf("auto-created bucket: %s", c.Bucket.Name))
			}
		}
	}

	return s3Client, nil
}

// BucketExists checks if a bucket exists.
func (c *S3Client) BucketExists(ctx context.Context, bucket string) (bool, error) {
	_, err := c.client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		// Check if error is "NotFound"
		if strings.Contains(err.Error(), "NotFound") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// MakeBucket creates a new bucket.
func (c *S3Client) MakeBucket(ctx context.Context, bucket string, region string) error {
	_, err := c.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	return err
}

// PresignedPutObject generates a presigned upload URL.
func (c *S3Client) PresignedPutObject(ctx context.Context, bucket string, key string, expires time.Duration) (string, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	presignClient := s3.NewPresignClient(c.presignClient)
	result, err := presignClient.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to generate presigned put URL: %v", err))
		return "", err
	}

	return stripHost(result.URL), nil
}

// PresignedPutObjectWithContentType generates a presigned upload URL with content type restriction.
func (c *S3Client) PresignedPutObjectWithContentType(ctx context.Context, bucket string, key string, contentType string, expires time.Duration) (string, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	input := &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}

	presignClient := s3.NewPresignClient(c.presignClient)
	result, err := presignClient.PresignPutObject(ctx, input, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to generate presigned put URL: %v", err))
		return "", err
	}

	return stripHost(result.URL), nil
}

// PresignedGetObject generates a presigned download URL.
func (c *S3Client) PresignedGetObject(ctx context.Context, bucket string, key string, expires time.Duration) (string, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	presignClient := s3.NewPresignClient(c.presignClient)
	result, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to generate presigned get URL: %v", err))
		return "", err
	}

	return stripHost(result.URL), nil
}

// RemoveObject deletes an object.
func (c *S3Client) RemoveObject(ctx context.Context, bucket string, key string) error {
	if bucket == "" {
		bucket = c.bucket
	}

	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	return err
}

// CopyObject copies an object.
func (c *S3Client) CopyObject(ctx context.Context, srcBucket string, srcKey string, dstBucket string, dstKey string) error {
	if srcBucket == "" {
		srcBucket = c.bucket
	}
	if dstBucket == "" {
		dstBucket = c.bucket
	}

	_, err := c.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket:     aws.String(dstBucket),
		Key:        aws.String(dstKey),
		CopySource: aws.String(srcBucket + "/" + srcKey),
	})
	return err
}

// HeadObject checks if an object exists.
func (c *S3Client) HeadObject(ctx context.Context, bucket string, key string) (bool, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	_, err := c.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		// Check if error is "NotFound"
		if strings.Contains(err.Error(), "NotFound") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetBucket returns the default bucket name.
func (c *S3Client) GetBucket() string {
	return c.bucket
}

// GetUploadExpire returns the upload URL expiration time.
func (c *S3Client) GetUploadExpire() int32 {
	return c.uploadExpire
}

// GetDownloadExpire returns the download URL expiration time.
func (c *S3Client) GetDownloadExpire() int32 {
	return c.downloadExpire
}

// CreateMultipartUpload initiates a multipart upload.
func (c *S3Client) CreateMultipartUpload(ctx context.Context, bucket, key, contentType string) (string, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	input := &s3.CreateMultipartUploadInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	}
	if contentType != "" {
		input.ContentType = aws.String(contentType)
	}

	result, err := c.client.CreateMultipartUpload(ctx, input)
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to create multipart upload: %v", err))
		return "", err
	}

	return *result.UploadId, nil
}

// PresignedUploadPart generates a presigned URL for uploading a part.
func (c *S3Client) PresignedUploadPart(ctx context.Context, bucket, key, uploadID string, partNumber int32, expires time.Duration) (string, error) {
	if bucket == "" {
		bucket = c.bucket
	}

	presignClient := s3.NewPresignClient(c.presignClient)
	result, err := presignClient.PresignUploadPart(ctx, &s3.UploadPartInput{
		Bucket:     aws.String(bucket),
		Key:        aws.String(key),
		UploadId:   aws.String(uploadID),
		PartNumber: aws.Int32(partNumber),
	}, func(opts *s3.PresignOptions) {
		opts.Expires = expires
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to generate presigned upload part URL: %v", err))
		return "", err
	}

	return stripHost(result.URL), nil
}

// CompleteMultipartUpload completes a multipart upload.
func (c *S3Client) CompleteMultipartUpload(ctx context.Context, bucket, key, uploadID string, parts []filebiz.CompletedPart) error {
	if bucket == "" {
		bucket = c.bucket
	}

	completedParts := make([]types.CompletedPart, 0, len(parts))
	for _, p := range parts {
		completedParts = append(completedParts, types.CompletedPart{
			PartNumber: aws.Int32(p.PartNumber),
			ETag:       aws.String(p.ETag),
		})
	}

	_, err := c.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{
			Parts: completedParts,
		},
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to complete multipart upload: %v", err))
		return err
	}

	return nil
}

// AbortMultipartUpload aborts a multipart upload.
func (c *S3Client) AbortMultipartUpload(ctx context.Context, bucket, key, uploadID string) error {
	if bucket == "" {
		bucket = c.bucket
	}

	_, err := c.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
		Bucket:   aws.String(bucket),
		Key:      aws.String(key),
		UploadId: aws.String(uploadID),
	})
	if err != nil {
		c.log.Error(fmt.Sprintf("failed to abort multipart upload: %v", err))
		return err
	}

	return nil
}
