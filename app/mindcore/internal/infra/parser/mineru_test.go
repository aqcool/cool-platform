package parser

import (
	"context"
	"strings"
	"testing"

	"github.com/aqcool/cool-platform/pkg/security"
)

func TestDownloadProcessorFileBlocksInternalAndPrivateURLs(t *testing.T) {
	t.Setenv(security.AllowPrivateOutboundEnv, "false")

	blockedURLs := []string{
		"http://127.0.0.1:8080/result.zip",
		"http://localhost:9000/result.zip",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/result.zip",
		"http://192.168.1.10/result.zip",
		"http://postgres:5432/result.zip",
		"http://metadata.google.internal/computeMetadata/v1/",
		"file:///etc/passwd",
	}

	for _, rawURL := range blockedURLs {
		_, err := downloadProcessorFile(context.Background(), rawURL, maxMinerUArchiveBytes)
		if err == nil {
			t.Errorf("expected downloadProcessorFile to block %q, but got nil error", rawURL)
			continue
		}
		if !strings.Contains(err.Error(), "validate processor download URL") {
			t.Errorf("expected URL validation error for %q, got: %v", rawURL, err)
		}
	}
}
