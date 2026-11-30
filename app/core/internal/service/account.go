package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// AccountService is an account service.
type AccountService struct {
	v1.UnimplementedAccountServiceServer

	uc *biz.AccountUsecase
}

// NewAccountService creates a new account service.
func NewAccountService(uc *biz.AccountUsecase) *AccountService {
	return &AccountService{uc: uc}
}

// GetProfile returns the profile of the currently logged-in account.
func (s *AccountService) GetProfile(ctx context.Context, req *emptypb.Empty) (*v1.Account, error) {
	return s.uc.GetProfile(ctx, req)
}

// GetAccess returns the access information for the current account.
func (s *AccountService) GetAccess(ctx context.Context, req *emptypb.Empty) (*v1.AccountAccess, error) {
	return s.uc.GetAccess(ctx, req)
}

// CreateAccount implements account creation.
func (s *AccountService) CreateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	return s.uc.CreateAccount(ctx, req)
}

// UpdateAccount implements account update.
func (s *AccountService) UpdateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	return s.uc.UpdateAccount(ctx, req)
}

// DeleteAccount implements account deletion.
func (s *AccountService) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteAccount(ctx, req)
}

// GetAccount implements account retrieval.
func (s *AccountService) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.Account, error) {
	return s.uc.GetAccount(ctx, req)
}

// ListAccounts implements account listing with filtering, ordering, and pagination.
func (s *AccountService) ListAccounts(ctx context.Context, req *v1.ListAccountsRequest) (*v1.ListAccountsResponse, error) {
	return s.uc.ListAccounts(ctx, req)
}

// AssignRoles assigns roles to an account.
func (s *AccountService) AssignRoles(ctx context.Context, req *v1.AssignRolesRequest) (*emptypb.Empty, error) {
	return s.uc.AssignRoles(ctx, req)
}

// GetAccountRoles retrieves roles assigned to an account.
func (s *AccountService) GetAccountRoles(ctx context.Context, req *v1.GetAccountRolesRequest) (*v1.ListRolesResponse, error) {
	return s.uc.GetAccountRoles(ctx, req)
}

// === AccountInfo Adapter ===

// AccountInfoRepoAdapter 适配 biz.AccountRepo 到 service.AccountInfoRepo
type AccountInfoRepoAdapter struct {
	repo biz.AccountRepo
}

// NewAccountInfoRepoAdapter 创建适配器
func NewAccountInfoRepoAdapter(repo biz.AccountRepo) AccountInfoRepo {
	return &AccountInfoRepoAdapter{repo: repo}
}

// FindByID 实现 AccountInfoRepo 接口
func (a *AccountInfoRepoAdapter) FindByID(ctx context.Context, id int64) (*AccountInfo, error) {
	account, err := a.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &AccountInfo{
		UserID:         account.ID,
		TenantID:       account.TenantID,
		Username:       account.Username,
		RealName:       account.RealName,
		Email:          account.Email,
		EmailVerified:  account.Email != "",
		Mobile:         account.Mobile,
		MobileVerified: account.Mobile != "",
		Avatar:         account.Avatar,
		Gender:         account.Sex,
	}, nil
}
