package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/go-kratos/kratos/v2/log"
)

// webauthnVerifierAdapter adapts data repos to biz.WebAuthNVerifier interface
type webauthnVerifierAdapter struct {
	credRepo *WebAuthNCredentialRepo
	logger   *log.Helper
}

// NewWebAuthNVerifierAdapter creates a new adapter
func NewWebAuthNVerifierAdapter(credRepo *WebAuthNCredentialRepo, logger log.Logger) biz.WebAuthNVerifier {
	return &webauthnVerifierAdapter{
		credRepo: credRepo,
		logger:   log.NewHelper(logger),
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
// WebAuthN 认证由 WebAuthNUsecase 通过独立端点处理，此处为接口兼容
func (a *webauthnVerifierAdapter) FinishAuthentication(ctx context.Context, userID int64, credentialID string, clientDataJSON string, authenticatorData string, signature string, userHandle string) error {
	return nil
}
