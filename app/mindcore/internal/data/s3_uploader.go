package data

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// s3Uploader implements biz.S3Uploader using configured S3-compatible storage.
type s3Uploader struct {
	client *s3.Client
	bucket string
	log    *slog.Logger
}

// NewS3Uploader creates an uploader. Prefers storage microservice when service_url is set.
func NewS3Uploader(c *conf.Storage, logger *slog.Logger) knowledgebiz.S3Uploader {
	l := logger.With("module", "data/s3_uploader")
	if c != nil && c.ServiceURL != "" {
		l.Info(fmt.Sprintf("using storage microservice at %s for knowledge uploads", c.ServiceURL))
		return NewStorageServiceUploader(c, logger)
	}
	if c == nil || c.S3 == nil || c.S3.Endpoint == "" {
		l.Warn("storage S3 not configured; knowledge uploads will fail until storage is set")
		return &noopS3Uploader{log: l}
	}
	if c.Bucket == nil || c.Bucket.Name == "" {
		l.Warn("storage bucket not configured; knowledge uploads will fail")
		return &noopS3Uploader{log: l}
	}

	region := "us-east-1"
	if c.S3.Region != "" {
		region = c.S3.Region
	}
	awsCfg, err := awscfg.LoadDefaultConfig(context.Background(),
		awscfg.WithRegion(region),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			c.S3.AccessKey,
			c.S3.SecretKey,
			"",
		)),
	)
	if err != nil {
		l.Error(fmt.Sprintf("failed to load S3 config: %v", err))
		return &noopS3Uploader{log: l}
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		endpoint := c.S3.Endpoint
		if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
			if c.S3.UseSsl {
				endpoint = "https://" + endpoint
			} else {
				endpoint = "http://" + endpoint
			}
		}
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
		if !c.S3.UseSsl {
			o.EndpointOptions.DisableHTTPS = true
		}
	})

	return &s3Uploader{
		client: client,
		bucket: c.Bucket.Name,
		log:    l,
	}
}

func (u *s3Uploader) PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	if u.client == nil {
		return "", fmt.Errorf("storage not configured")
	}
	_, err := u.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(u.bucket),
		Key:         aws.String(key),
		Body:        reader,
		ContentType: aws.String(contentType),
	})
	return key, err
}

func (u *s3Uploader) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	if u.client == nil {
		return nil, fmt.Errorf("storage not configured")
	}
	out, err := u.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, err
	}
	return out.Body, nil
}

func (u *s3Uploader) DeleteObject(ctx context.Context, key string) error {
	if u.client == nil {
		return fmt.Errorf("storage not configured")
	}
	_, err := u.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(u.bucket),
		Key:    aws.String(key),
	})
	return err
}

func (u *s3Uploader) GenerateObjectKey(tenantID int64, knowledgeID int64, itemID int64, filename string) string {
	return fmt.Sprintf("%d/%d/%d/%s", tenantID, knowledgeID, itemID, filename)
}

// noopS3Uploader fails loudly when storage is not configured.
type noopS3Uploader struct {
	log *slog.Logger
}

func (u *noopS3Uploader) PutObject(ctx context.Context, key string, reader io.Reader, contentType string) (string, error) {
	return "", fmt.Errorf("object storage is not configured: set storage.service_url or storage.s3.endpoint and storage.bucket.name in mindcore config")
}

func (u *noopS3Uploader) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	return nil, fmt.Errorf("object storage is not configured")
}

func (u *noopS3Uploader) DeleteObject(ctx context.Context, key string) error {
	return fmt.Errorf("object storage is not configured")
}

func (u *noopS3Uploader) GenerateObjectKey(tenantID int64, knowledgeID int64, itemID int64, filename string) string {
	return fmt.Sprintf("%d/%d/%d/%s", tenantID, knowledgeID, itemID, filename)
}
