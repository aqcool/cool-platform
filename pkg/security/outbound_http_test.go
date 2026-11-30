package security

import (
	"context"
	"strings"
	"testing"
)

func TestValidateOutboundURL(t *testing.T) {
	ctx := context.Background()

	// 默认公网模式：禁止所有内网、回环、云元数据、CGNAT 与平台内部服务名
	blockedDefault := []string{
		"http://127.0.0.1:8300/v1/tenant",
		"http://localhost:8300/v1/tenant",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.5/api",
		"http://192.168.1.10/api",
		"http://100.64.0.1/internal",
		"http://core:8300/v1/tenant",
		"http://qdrant:6333/collections",
	}
	for _, raw := range blockedDefault {
		if err := ValidateOutboundURL(ctx, raw, false); err == nil {
			t.Errorf("expected %q to be blocked when allowPrivate=false", raw)
		}
	}

	// 政企内网模式（allowPrivate=true）：放行客户私网 IP，但仍绝对拦截本机、云元数据与平台内部服务名
	if err := ValidateOutboundURL(ctx, "http://192.168.10.50:8080/oa/api", true); err != nil {
		t.Errorf("expected enterprise intranet IP to be allowed when allowPrivate=true, got %v", err)
	}
	stillBlocked := []string{
		"http://127.0.0.1:8300/v1/tenant",
		"http://localhost:8300/v1/tenant",
		"http://169.254.169.254/latest/meta-data/",
		"http://core:8300/v1/tenant",
		"http://qdrant:6333/collections",
	}
	for _, raw := range stillBlocked {
		if err := ValidateOutboundURL(ctx, raw, true); err == nil {
			t.Errorf("expected %q to remain blocked even when allowPrivate=true", raw)
		}
	}
}

func TestReadBodyWithLimit(t *testing.T) {
	data, err := ReadBodyWithLimit(strings.NewReader("hello"), 10)
	if err != nil || string(data) != "hello" {
		t.Fatalf("unexpected result: data=%q err=%v", string(data), err)
	}
	if _, err := ReadBodyWithLimit(strings.NewReader("01234567890"), 10); err == nil {
		t.Fatal("expected error when body exceeds limit")
	}
}
