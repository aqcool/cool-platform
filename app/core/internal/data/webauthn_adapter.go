package data

import (
	"context"
	"log/slog"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v3/errors"
)

// webauthnVerifierAdapter adapts data repos to biz.WebAuthNVerifier interface
type webauthnVerifierAdapter struct {
	credRepo *WebAuthNCredentialRepo
	logger   *slog.Logger
}

// NewWebAuthNVerifierAdapter creates a new adapter
func NewWebAuthNVerifierAdapter(credRepo *WebAuthNCredentialRepo, logger *slog.Logger) biz.WebAuthNVerifier {
	return &webauthnVerifierAdapter{
		credRepo: credRepo,
		logger:   logger,
	}
}

// ListCredentials implements biz.WebAuthNVerifier
func (a *webauthnVerifierAdapter) ListCredentials(ctx context.Context, userID int64) ([]*ent.WebauthnCredential, error) {
	return a.credRepo.ListByUserID(ctx, userID)
}

// StartAuthentication implements biz.WebAuthNVerifier
// WebAuthN 认证由 WebAuthNUsecase 通过独立端点处理，此处为接口兼容
func (a *webauthnVerifierAdapter) StartAuthentication(ctx context.Context, userID int64, userVerification string) (string, []string, error) {
	return "", nil, nil
}

// FinishAuthentication implements biz.WebAuthNVerifier
// 安全收口：未实现 WebAuthN 签名校验前禁止静默放行。
func (a *webauthnVerifierAdapter) FinishAuthentication(ctx context.Context, userID int64, credentialID string, clientDataJSON string, authenticatorData string, signature string, userHandle string) error {
	return errors.New(501, "WEBAUTHN_NOT_IMPLEMENTED", "WebAuthN 签名校验尚未实现")
}
