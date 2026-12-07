package middleware

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/transport"
)

type stubHeader http.Header

func (h stubHeader) Get(key string) string      { return http.Header(h).Get(key) }
func (h stubHeader) Set(key, value string)      { http.Header(h).Set(key, value) }
func (h stubHeader) Add(key, value string)      { http.Header(h).Add(key, value) }
func (h stubHeader) Keys() []string             { return nil }
func (h stubHeader) Values(key string) []string { return http.Header(h).Values(key) }

type stubTransporter struct {
	reqHeader stubHeader
}

func (s *stubTransporter) Kind() transport.Kind            { return transport.KindHTTP }
func (s *stubTransporter) Endpoint() string                { return "http://127.0.0.1" }
func (s *stubTransporter) Operation() string               { return "/polaris.v1.Test/Do" }
func (s *stubTransporter) RequestHeader() transport.Header { return s.reqHeader }
func (s *stubTransporter) ReplyHeader() transport.Header   { return stubHeader{} }

func TestInternalJWTMiddlewareRejectsPlaintextHeaders(t *testing.T) {
	mw := InternalJWTMiddleware("test-internal-secret-12345678")
	handler := mw(func(ctx context.Context, req interface{}) (interface{}, error) {
		return "ok", nil
	})

	h := stubHeader(http.Header{})
	h.Set(authn.HeaderUserID, "1")
	h.Set(authn.HeaderUserIsSuper, "true")
	ctx := transport.NewServerContext(context.Background(), &stubTransporter{reqHeader: h})

	if _, err := handler(ctx, nil); err == nil {
		t.Fatal("expected plaintext identity headers without internal JWT to be rejected")
	}
}

func TestInternalJWTMiddlewareAcceptsValidInternalToken(t *testing.T) {
	secret := "test-internal-secret-12345678"
	codec, err := authn.NewInternalTokenCodec(secret, time.Minute)
	if err != nil {
		t.Fatalf("NewInternalTokenCodec failed: %v", err)
	}
	token, err := codec.Sign(authn.Claims{
		SubjectType: authn.SubjectUser,
		SubjectID:   "9",
		UserID:      9,
		TenantID:    3,
	})
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	mw := InternalJWTMiddleware(secret)
	var gotClaims authn.Claims
	var gotTenantID int64
	handler := mw(func(ctx context.Context, req interface{}) (interface{}, error) {
		var ok bool
		gotClaims, ok = authn.FromContext(ctx)
		if !ok {
			t.Fatal("expected claims in context")
		}
		gotTenantID = GetTenantIDFromContext(ctx)
		return "ok", nil
	})

	h := stubHeader(http.Header{})
	h.Set(authn.HeaderInternalToken, token)
	ctx := transport.NewServerContext(context.Background(), &stubTransporter{reqHeader: h})

	if _, err := handler(ctx, nil); err != nil {
		t.Fatalf("expected valid internal token to pass, got %v", err)
	}
	if gotClaims.UserID != 9 || gotClaims.TenantID != 3 || gotTenantID != 3 {
		t.Fatalf("unexpected context identity: claims=%+v tenantID=%d", gotClaims, gotTenantID)
	}
}
