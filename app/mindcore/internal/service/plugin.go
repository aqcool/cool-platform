package service

import (
	"context"

	pb "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	pluginbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/plugin"
	"google.golang.org/protobuf/types/known/emptypb"
)

type PluginService struct {
	pb.UnimplementedPluginServer
	uc *pluginbiz.PluginUsecase
}

func NewPluginService(uc *pluginbiz.PluginUsecase) *PluginService {
	return &PluginService{uc: uc}
}

func (s *PluginService) RegisterPluginMeta(ctx context.Context, req *pb.RegisterPluginMetaRequest) (*pb.RegisterPluginMetaResponse, error) {
	return s.uc.CreatePlugin(ctx, req)
}

func (s *PluginService) RegisterPlugin(ctx context.Context, req *pb.RegisterPluginRequest) (*pb.RegisterPluginResponse, error) {
	return s.uc.RegisterPlugin(ctx, req)
}

func (s *PluginService) GetPluginInfo(ctx context.Context, req *pb.GetPluginInfoRequest) (*pb.GetPluginInfoResponse, error) {
	return s.uc.GetPluginInfo(ctx, req)
}

func (s *PluginService) GetPlugin(ctx context.Context, req *pb.GetPluginRequest) (*pb.GetPluginResponse, error) {
	return s.uc.GetPlugin(ctx, req)
}

func (s *PluginService) UpdatePlugin(ctx context.Context, req *pb.UpdatePluginRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.UpdatePlugin(ctx, req)
}

func (s *PluginService) ListPlugins(ctx context.Context, req *pb.ListPluginsRequest) (*pb.ListPluginsResponse, error) {
	return s.uc.ListPlugins(ctx, req)
}

func (s *PluginService) DeletePlugin(ctx context.Context, req *pb.DeletePluginRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeletePlugin(ctx, req)
}

func (s *PluginService) GetDevPluginList(ctx context.Context, req *pb.GetDevPluginListRequest) (*pb.GetDevPluginListResponse, error) {
	return s.uc.GetDevPluginList(ctx, req)
}

func (s *PluginService) CreateAPI(ctx context.Context, req *pb.CreateAPIRequest) (*pb.CreateAPIResponse, error) {
	return s.uc.CreateAPI(ctx, req)
}

func (s *PluginService) BatchCreateAPI(ctx context.Context, req *pb.BatchCreateAPIRequest) (*pb.BatchCreateAPIResponse, error) {
	return s.uc.BatchCreateAPI(ctx, req)
}

func (s *PluginService) GetPluginAPIs(ctx context.Context, req *pb.GetPluginAPIsRequest) (*pb.GetPluginAPIsResponse, error) {
	return s.uc.GetPluginAPIs(ctx, req)
}

func (s *PluginService) CreateTool(ctx context.Context, req *pb.CreateToolRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.CreateTool(ctx, req)
}

func (s *PluginService) ListTools(ctx context.Context, req *pb.ListToolsRequest) (*pb.ListToolsResponse, error) {
	return s.uc.ListTools(ctx, req)
}

func (s *PluginService) GetTool(ctx context.Context, req *pb.GetToolRequest) (*pb.Tool, error) {
	return s.uc.GetTool(ctx, req)
}

func (s *PluginService) UpdateAPI(ctx context.Context, req *pb.UpdateAPIRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.UpdateAPI(ctx, req)
}

func (s *PluginService) UpdateTool(ctx context.Context, req *pb.UpdateToolRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.UpdateTool(ctx, req)
}

func (s *PluginService) DeleteAPI(ctx context.Context, req *pb.DeleteAPIRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteAPI(ctx, req)
}

func (s *PluginService) DeleteTool(ctx context.Context, req *pb.DeleteToolRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.DeleteTool(ctx, req)
}

func (s *PluginService) DebugAPI(ctx context.Context, req *pb.DebugAPIRequest) (*pb.DebugAPIResponse, error) {
	return s.uc.DebugAPI(ctx, req)
}

func (s *PluginService) GetOAuthSchema(ctx context.Context, req *pb.GetOAuthSchemaRequest) (*pb.GetOAuthSchemaResponse, error) {
	return s.uc.GetOAuthSchema(ctx, req)
}

func (s *PluginService) GetOAuthStatus(ctx context.Context, req *pb.GetOAuthStatusRequest) (*pb.GetOAuthStatusResponse, error) {
	return s.uc.GetOAuthStatus(ctx, req)
}

func (s *PluginService) RevokeAuthToken(ctx context.Context, req *pb.RevokeAuthTokenRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.RevokeAuthToken(ctx, req)
}

func (s *PluginService) SavePluginOAuthToken(ctx context.Context, req *pb.SavePluginOAuthTokenRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.SavePluginOAuthToken(ctx, req)
}

func (s *PluginService) ExchangePluginOAuthCode(ctx context.Context, req *pb.ExchangePluginOAuthCodeRequest) (*pb.GetOAuthStatusResponse, error) {
	return s.uc.ExchangePluginOAuthCode(ctx, req)
}

func (s *PluginService) OauthAuthorizationCode(ctx context.Context, req *pb.OauthAuthorizationCodeRequest) (*pb.OauthAuthorizationCodeResponse, error) {
	return s.uc.OauthAuthorizationCode(ctx, req)
}

func (s *PluginService) GetPluginOauthInfo(ctx context.Context, req *pb.GetPluginOauthInfoRequest) (*pb.GetPluginOauthInfoResponse, error) {
	return s.uc.GetPluginOauthInfo(ctx, req)
}

func (s *PluginService) ConfirmPluginOauth(ctx context.Context, req *pb.ConfirmPluginOauthRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, s.uc.ConfirmPluginOauth(ctx, req)
}

func (s *PluginService) Convert2OpenAPI(ctx context.Context, req *pb.Convert2OpenAPIRequest) (*pb.Convert2OpenAPIResponse, error) {
	return s.uc.Convert2OpenAPI(ctx, req)
}
