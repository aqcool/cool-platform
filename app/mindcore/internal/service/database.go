package service

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-kratos/kratos/v2/log"
)

type DatabaseService struct {
	v1.UnimplementedDatabaseServiceServer
	uc  *biz.DatabaseUsecase
	log *log.Helper
}

func NewDatabaseService(uc *biz.DatabaseUsecase, logger log.Logger) *DatabaseService {
	return &DatabaseService{uc: uc, log: log.NewHelper(logger)}
}

func (s *DatabaseService) CreateDatabase(ctx context.Context, req *v1.CreateDatabaseRequest) (*v1.Database, error) {
	return s.uc.CreateDatabase(ctx, req)
}

func (s *DatabaseService) UpdateDatabase(ctx context.Context, req *v1.UpdateDatabaseRequest) (*v1.Database, error) {
	return s.uc.UpdateDatabase(ctx, req)
}

func (s *DatabaseService) DeleteDatabase(ctx context.Context, req *v1.DeleteDatabaseRequest) (*v1.Database, error) {
	return s.uc.DeleteDatabase(ctx, req)
}

func (s *DatabaseService) GetDatabase(ctx context.Context, req *v1.GetDatabaseRequest) (*v1.Database, error) {
	return s.uc.GetDatabase(ctx, req)
}

func (s *DatabaseService) ListDatabases(ctx context.Context, req *v1.ListDatabasesRequest) (*v1.ListDatabasesResponse, error) {
	return s.uc.ListDatabases(ctx, req)
}

func (s *DatabaseService) TestDatabaseConnection(ctx context.Context, req *v1.TestDatabaseConnectionRequest) (*v1.TestConnectionResponse, error) {
	return s.uc.TestDatabaseConnectionForService(ctx, req)
}

func (s *DatabaseService) TestDatabaseConfig(ctx context.Context, req *v1.TestDatabaseConfigRequest) (*v1.TestConnectionResponse, error) {
	return s.uc.TestDatabaseConfig(ctx, req)
}

func (s *DatabaseService) ListDatabaseRecords(ctx context.Context, req *v1.ListDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	return s.uc.ListDatabaseRecords(ctx, req)
}

func (s *DatabaseService) UpdateDatabaseRecords(ctx context.Context, req *v1.UpdateDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	return s.uc.UpdateDatabaseRecords(ctx, req)
}

func (s *DatabaseService) ResetDatabaseRecords(ctx context.Context, req *v1.ResetDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	return s.uc.ResetDatabaseRecords(ctx, req)
}

func (s *DatabaseService) ListDatabasesByAgent(ctx context.Context, req *v1.ListDatabasesByAgentRequest) (*v1.ListDatabasesByAgentResponse, error) {
	return s.uc.ListDatabasesByAgent(ctx, req)
}