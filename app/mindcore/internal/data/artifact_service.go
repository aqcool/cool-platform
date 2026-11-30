package data

import (
	"bytes"
	"context"
	"encoding/base64"
	stderrors "errors"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"log/slog"

	"trpc.group/trpc-go/trpc-agent-go/artifact"
	artifactinmemory "trpc.group/trpc-go/trpc-agent-go/artifact/inmemory"
)

// NewArtifactService creates the trpc-agent-go artifact backend used by Agent
// CodeExecutor, Skill, and workspace tools. It reuses MindCore's storage.s3
// config and falls back to in-memory storage for local development/tests.
func NewArtifactService(c *conf.Storage, data *Data, logger *slog.Logger) artifact.Service {
	l := logger.With("module", "data/artifact_service")
	if c == nil || c.S3 == nil || strings.TrimSpace(c.S3.Endpoint) == "" || c.Bucket == nil || strings.TrimSpace(c.Bucket.Name) == "" {
		l.Warn("artifact service using in-memory backend; configure storage.s3 and storage.bucket for persistent artifacts")
		return &indexedArtifactService{Service: artifactinmemory.NewService(), data: data}
	}
	endpoint := strings.TrimSpace(c.S3.Endpoint)
	if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
		if c.S3.UseSsl {
			endpoint = "https://" + endpoint
		} else {
			endpoint = "http://" + endpoint
		}
	}
	region := strings.TrimSpace(c.S3.Region)
	if region == "" {
		region = "us-east-1"
	}
	awsCfg, err := awscfg.LoadDefaultConfig(context.Background(),
		awscfg.WithRegion(region),
		awscfg.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(c.S3.AccessKey, c.S3.SecretKey, "")),
	)
	if err != nil {
		l.Warn(fmt.Sprintf("artifact service using in-memory backend: %v", err))
		return &indexedArtifactService{Service: artifactinmemory.NewService(), data: data}
	}
	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
		if !c.S3.UseSsl {
			o.EndpointOptions.DisableHTTPS = true
		}
	})
	svc := &s3ArtifactService{
		client: client,
		bucket: c.Bucket.Name,
		log:    l,
	}
	l.Info("artifact service initialized with S3-compatible storage", "endpoint", endpoint, "bucket", c.Bucket.Name)
	return &indexedArtifactService{Service: svc, data: data}
}

type s3ArtifactService struct {
	client *s3.Client
	bucket string
	log    *slog.Logger
}

var _ artifact.Service = (*s3ArtifactService)(nil)

func (s *s3ArtifactService) SaveArtifact(ctx context.Context, info artifact.SessionInfo, filename string, art *artifact.Artifact) (int, error) {
	if err := validateArtifactInput(info, filename); err != nil {
		return 0, err
	}
	if art == nil {
		return 0, fmt.Errorf("artifact is nil")
	}
	versions, err := s.ListVersions(ctx, info, filename)
	if err != nil {
		return 0, err
	}
	version := 0
	if len(versions) > 0 {
		version = versions[len(versions)-1] + 1
	}
	contentType := strings.TrimSpace(art.MimeType)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(artifactObjectKey(info, filename, version)),
		Body:        bytes.NewReader(art.Data),
		ContentType: aws.String(contentType),
		// S3 metadata 走 HTTP header；中文名称需编码，避免对象存储改写为 RFC2047 后无法恢复身份。
		Metadata: map[string]string{"identity_encoding": "base64url", "session_id": base64.RawURLEncoding.EncodeToString([]byte(info.SessionID)), "name": base64.RawURLEncoding.EncodeToString([]byte(filename))},
	})
	return version, err
}

func (s *s3ArtifactService) LoadArtifact(ctx context.Context, info artifact.SessionInfo, filename string, version *int) (*artifact.Artifact, error) {
	if err := validateArtifactInput(info, filename); err != nil {
		return nil, err
	}
	target := 0
	if version != nil {
		target = *version
	} else {
		versions, err := s.ListVersions(ctx, info, filename)
		if err != nil {
			return nil, err
		}
		if len(versions) == 0 {
			return nil, nil
		}
		target = versions[len(versions)-1]
	}
	obj, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(artifactObjectKey(info, filename, target)),
	})
	if err != nil {
		var missing *types.NoSuchKey
		var notFound *types.NotFound
		if stderrors.As(err, &missing) || stderrors.As(err, &notFound) {
			return nil, nil
		}
		return nil, err
	}
	defer obj.Body.Close()
	data, err := security.ReadBodyWithLimit(obj.Body, maxArtifactDownloadBytes)
	if err != nil {
		return nil, err
	}
	mimeType := "application/octet-stream"
	if obj.ContentType != nil && strings.TrimSpace(*obj.ContentType) != "" {
		mimeType = *obj.ContentType
	}
	return &artifact.Artifact{Data: data, MimeType: mimeType, Name: filename}, nil
}

func (s *s3ArtifactService) ListArtifactKeys(ctx context.Context, info artifact.SessionInfo) ([]string, error) {
	if err := validateArtifactSession(info); err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, prefix := range artifactListPrefixes(info) {
		keys, err := s.listObjects(ctx, prefix)
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			name := artifactNameFromObjectKey(key, prefix)
			if name != "" {
				seen[name] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func (s *s3ArtifactService) DeleteArtifact(ctx context.Context, info artifact.SessionInfo, filename string) error {
	if err := validateArtifactInput(info, filename); err != nil {
		return err
	}
	versions, err := s.ListVersions(ctx, info, filename)
	if err != nil {
		return err
	}
	for _, version := range versions {
		if _, err = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(s.bucket),
			Key:    aws.String(artifactObjectKey(info, filename, version)),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *s3ArtifactService) ListVersions(ctx context.Context, info artifact.SessionInfo, filename string) ([]int, error) {
	if err := validateArtifactInput(info, filename); err != nil {
		return nil, err
	}
	prefix := artifactObjectPrefix(info, filename)
	keys, err := s.listObjects(ctx, prefix)
	if err != nil {
		return nil, err
	}
	versions := make([]int, 0, len(keys))
	for _, key := range keys {
		raw := strings.TrimPrefix(key, prefix)
		raw = strings.Trim(raw, "/")
		version, err := strconv.Atoi(raw)
		if err == nil && version >= 0 {
			versions = append(versions, version)
		}
	}
	sort.Ints(versions)
	return versions, nil
}

func (s *s3ArtifactService) listObjects(ctx context.Context, prefix string) ([]string, error) {
	var out []string
	var token *string
	for {
		resp, err := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
			Bucket:            aws.String(s.bucket),
			Prefix:            aws.String(prefix),
			ContinuationToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, obj := range resp.Contents {
			if obj.Key != nil {
				out = append(out, *obj.Key)
			}
		}
		if resp.IsTruncated == nil || !*resp.IsTruncated {
			break
		}
		token = resp.NextContinuationToken
	}
	return out, nil
}

const maxArtifactDownloadBytes int64 = 50 << 20 // 50MB

func validateArtifactSession(info artifact.SessionInfo) error {
	if strings.TrimSpace(info.AppName) == "" || strings.TrimSpace(info.UserID) == "" || strings.TrimSpace(info.SessionID) == "" {
		return fmt.Errorf("artifact session requires app_name, user_id and session_id")
	}
	if err := validateArtifactPathSegment("app_name", info.AppName); err != nil {
		return err
	}
	if err := validateArtifactPathSegment("user_id", info.UserID); err != nil {
		return err
	}
	if err := validateArtifactPathSegment("session_id", info.SessionID); err != nil {
		return err
	}
	return nil
}

// validateArtifactPathSegment 禁止在 S3 对象键的租户/用户/会话段中注入路径穿越、编码绕过或控制字符。
func validateArtifactPathSegment(field, value string) error {
	if strings.TrimSpace(value) == "" || strings.TrimSpace(value) != value {
		return fmt.Errorf("invalid artifact %s %q", field, value)
	}
	if value == "." || strings.Contains(value, "..") || strings.ContainsAny(value, `/\%`) {
		return fmt.Errorf("invalid artifact %s %q", field, value)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return fmt.Errorf("invalid artifact %s %q", field, value)
		}
	}
	return nil
}

func validateArtifactInput(info artifact.SessionInfo, filename string) error {
	if err := validateArtifactSession(info); err != nil {
		return err
	}
	if strings.TrimSpace(filename) == "" || strings.Contains(filename, "..") || strings.HasPrefix(filename, "/") || strings.ContainsAny(filename, `\%`) {
		return fmt.Errorf("invalid artifact filename %q", filename)
	}
	for _, r := range filename {
		if unicode.IsControl(r) {
			return fmt.Errorf("invalid artifact filename %q", filename)
		}
	}
	return nil
}

func artifactObjectKey(info artifact.SessionInfo, filename string, version int) string {
	return path.Join(artifactObjectPrefix(info, filename), strconv.Itoa(version))
}

func artifactObjectPrefix(info artifact.SessionInfo, filename string) string {
	userScoped := strings.HasPrefix(filename, "user:")
	if strings.HasPrefix(filename, "/") {
		filename = strings.TrimPrefix(filename, "/")
	}
	if userScoped {
		return path.Join("artifact", info.AppName, info.UserID, "user", filename) + "/"
	}
	return path.Join("artifact", info.AppName, info.UserID, info.SessionID, filename) + "/"
}

func artifactListPrefixes(info artifact.SessionInfo) []string {
	return []string{
		path.Join("artifact", info.AppName, info.UserID, info.SessionID) + "/",
		path.Join("artifact", info.AppName, info.UserID, "user") + "/",
	}
}

func artifactNameFromObjectKey(key, prefix string) string {
	rel := strings.TrimPrefix(key, prefix)
	parts := strings.Split(rel, "/")
	if len(parts) < 2 {
		return ""
	}
	if _, err := strconv.Atoi(parts[len(parts)-1]); err != nil {
		return ""
	}
	return strings.Join(parts[:len(parts)-1], "/")
}
