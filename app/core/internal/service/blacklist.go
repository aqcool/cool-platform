package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

// BlacklistService is a blacklist service.
type BlacklistService struct {
	v1.UnimplementedBlacklistServiceServer
	uc *biz.BlacklistUsecase
}

// NewBlacklistService creates a new blacklist service.
func NewBlacklistService(uc *biz.BlacklistUsecase) *BlacklistService {
	return &BlacklistService{uc: uc}
}

// ListBlacklists returns a list of blacklist entries.
func (s *BlacklistService) ListBlacklists(ctx context.Context, req *v1.ListBlacklistsRequest) (*v1.ListBlacklistsResponse, error) {
	return s.uc.ListBlacklistsWithAuth(ctx, req)
}

// GetBlacklist retrieves a blacklist entry by ID.
func (s *BlacklistService) GetBlacklist(ctx context.Context, req *v1.GetBlacklistRequest) (*v1.Blacklist, error) {
	return s.uc.GetBlacklistWithAuth(ctx, req)
}

// CheckIP checks if an IP is in the blacklist.
func (s *BlacklistService) CheckIP(ctx context.Context, req *v1.CheckIPRequest) (*v1.CheckIPResponse, error) {
	return s.uc.CheckIPWithAuth(ctx, req)
}

// CreateBlacklist creates a new blacklist entry.
func (s *BlacklistService) CreateBlacklist(ctx context.Context, req *v1.Blacklist) (*v1.Blacklist, error) {
	return s.uc.CreateBlacklistWithAuth(ctx, req)
}

// UpdateBlacklist updates an existing blacklist entry.
func (s *BlacklistService) UpdateBlacklist(ctx context.Context, req *v1.Blacklist) (*v1.Blacklist, error) {
	return s.uc.UpdateBlacklistWithAuth(ctx, req)
}

// DeleteBlacklist deletes a blacklist entry by ID.
func (s *BlacklistService) DeleteBlacklist(ctx context.Context, req *v1.DeleteBlacklistRequest) (*emptypb.Empty, error) {
	return s.uc.DeleteBlacklistWithAuth(ctx, req)
}
