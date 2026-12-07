package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AccountService struct {
	v1.UnimplementedAccountServiceServer
	uc *biz.AccountUsecase
}

func NewAccountService(uc *biz.AccountUsecase) *AccountService {
	return &AccountService{uc: uc}
}

func (s *AccountService) GetProfile(ctx context.Context, req *emptypb.Empty) (*v1.Account, error) {
	return s.uc.GetProfile(ctx, req)
}

func (s *AccountService) UpdateProfile(ctx context.Context, req *v1.UpdateProfileRequest) (*v1.Account, error) {
	return s.uc.UpdateProfile(ctx, req)
}

func (s *AccountService) SendContactCode(ctx context.Context, req *v1.SendContactCodeRequest) (*v1.SendContactCodeResponse, error) {
	return s.uc.SendContactCode(ctx, req)
}

func (s *AccountService) VerifyContact(ctx context.Context, req *v1.VerifyContactRequest) (*v1.Account, error) {
	return s.uc.VerifyContact(ctx, req)
}

func (s *AccountService) GetAccess(ctx context.Context, req *emptypb.Empty) (*v1.AccountAccess, error) {
	return s.uc.GetAccess(ctx, req)
}

func (s *AccountService) ChangePassword(ctx context.Context, req *v1.ChangePasswordRequest) (*emptypb.Empty, error) {
	return s.uc.ChangePasswordFromProto(ctx, req)
}

func (s *AccountService) GetPasswordPolicyStatus(ctx context.Context, req *emptypb.Empty) (*v1.PasswordPolicyStatus, error) {
	return s.uc.GetPasswordPolicyStatus(ctx, req)
}

func (s *AccountService) ListContacts(ctx context.Context, req *v1.ListContactsRequest) (*v1.ListContactsResponse, error) {
	return s.uc.ListContacts(ctx, req)
}

func (s *AccountService) CreateAccount(ctx context.Context, req *v1.CreateAccountRequest) (*v1.Account, error) {
	return s.uc.CreateAccount(ctx, req)
}

func (s *AccountService) UpdateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	return s.uc.UpdateAccount(ctx, req)
}

func (s *AccountService) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteAccount(ctx, req)
}

func (s *AccountService) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.Account, error) {
	return s.uc.GetAccount(ctx, req)
}

func (s *AccountService) ListAccounts(ctx context.Context, req *v1.ListAccountsRequest) (*v1.ListAccountsResponse, error) {
	return s.uc.ListAccounts(ctx, req)
}

func (s *AccountService) AssignRoles(ctx context.Context, req *v1.AssignRolesRequest) (*emptypb.Empty, error) {
	return s.uc.AssignRoles(ctx, req)
}

func (s *AccountService) GetAccountRoles(ctx context.Context, req *v1.GetAccountRolesRequest) (*v1.ListRolesResponse, error) {
	return s.uc.GetAccountRoles(ctx, req)
}

func (s *AccountService) UnlockAccount(ctx context.Context, req *v1.UnlockAccountByAdminRequest) (*emptypb.Empty, error) {
	return s.uc.UnlockAccount(ctx, req)
}

func (s *AccountService) ResetAccountPassword(ctx context.Context, req *v1.ResetAccountPasswordRequest) (*emptypb.Empty, error) {
	return s.uc.ResetAccountPassword(ctx, req)
}

func (s *AccountService) ResendAccountInvite(ctx context.Context, req *v1.ResendAccountInviteRequest) (*emptypb.Empty, error) {
	return s.uc.ResendAccountInvite(ctx, req)
}

func (s *AccountService) ResetAccountMFA(ctx context.Context, req *v1.ResetAccountMFARequest) (*emptypb.Empty, error) {
	return s.uc.ResetAccountMFA(ctx, req)
}

func (s *AccountService) BatchImportAccounts(ctx context.Context, req *v1.BatchImportAccountsRequest) (*v1.BatchImportAccountsResponse, error) {
	return s.uc.BatchImportAccounts(ctx, req)
}

func (s *AccountService) ExportAccounts(ctx context.Context, req *v1.ExportAccountsRequest) (*v1.ExportAccountsResponse, error) {
	return s.uc.ExportAccounts(ctx, req)
}

func (s *AccountService) RequestAccountDeletion(ctx context.Context, req *v1.RequestAccountDeletionRequest) (*v1.RequestAccountDeletionResponse, error) {
	return s.uc.RequestAccountDeletion(ctx, req)
}

func (s *AccountService) CancelAccountDeletion(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.uc.CancelAccountDeletion(ctx); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *AccountService) ExportMyData(ctx context.Context, _ *emptypb.Empty) (*v1.ExportMyDataResponse, error) {
	return s.uc.ExportMyData(ctx)
}
