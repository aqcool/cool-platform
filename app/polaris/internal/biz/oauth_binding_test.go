package biz

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
)

type stubUnboundOAuthRepo struct{ OAuthRepo }

func (stubUnboundOAuthRepo) FindByOAuth(context.Context, string, string) (*ent.Oauth, error) {
	return nil, nil
}

type stubEmailAccountRepo struct {
	AccountRepo
	byEmail map[string]*ent.Account
}

func (r stubEmailAccountRepo) FindByEmail(_ context.Context, email string) (*ent.Account, error) {
	if acct, ok := r.byEmail[email]; ok {
		return acct, nil
	}
	return nil, ErrAccountNotFound
}

// 外部提供方返回的邮箱已属于本地账号时，必须拒绝而不是自动绑定，否则可以接管他人账号。
func TestResolveOrCreateAccountRejectsExistingEmail(t *testing.T) {
	uc := &OAuthBindingUsecase{
		oauthRepo: stubUnboundOAuthRepo{},
		accountRepo: stubEmailAccountRepo{byEmail: map[string]*ent.Account{
			"victim@example.com": {ID: 100, TenantID: 2},
		}},
	}
	_, _, err := uc.ResolveOrCreateAccount(context.Background(), 2, "github", "oid-1", "", "nick", "victim@example.com", "", "")
	if !stderrors.Is(err, ErrOAuthAccountExists) {
		t.Fatalf("expected ErrOAuthAccountExists, got %v", err)
	}
}
