package service

import (
	"context"
	stdhttp "net/http"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/pkg/authn"
	"google.golang.org/protobuf/types/known/emptypb"
)

type SamlService struct {
	v1.UnimplementedSamlServiceServer
	uc *biz.SamlUsecase
}

func NewSamlService(uc *biz.SamlUsecase) *SamlService {
	return &SamlService{uc: uc}
}

func (s *SamlService) ListSamlApps(ctx context.Context, _ *emptypb.Empty) (*v1.ListSamlAppsResponse, error) {
	return s.uc.ListAppsFromProto(ctx)
}

func (s *SamlService) CreateSamlApp(ctx context.Context, req *v1.CreateSamlAppRequest) (*v1.SamlApplication, error) {
	return s.uc.CreateAppFromProto(ctx, req)
}

func (s *SamlService) UpdateSamlApp(ctx context.Context, req *v1.UpdateSamlAppRequest) (*v1.SamlApplication, error) {
	return s.uc.UpdateAppFromProto(ctx, req)
}

func (s *SamlService) DeleteSamlApp(ctx context.Context, req *v1.DeleteSamlAppRequest) (*emptypb.Empty, error) {
	if err := s.uc.DeleteAppFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *SamlService) GetSamlIdpMetadata(ctx context.Context, _ *emptypb.Empty) (*v1.SamlIdpMetadataResponse, error) {
	return s.uc.GetIdpMetadataFromProto(ctx)
}

// MetadataHTTP 输出标准 application/samlmetadata+xml 文档。
func (s *SamlService) MetadataHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	resp, err := s.uc.GetIdpMetadataFromProto(r.Context())
	if err != nil {
		stdhttp.Error(w, err.Error(), stdhttp.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/samlmetadata+xml; charset=utf-8")
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = w.Write([]byte(resp.GetMetadataXml()))
}

// SSOHTTP 处理 IdP-Initiated / SP-Initiated SAML 2.0 SSO 请求并输出 HTTP-POST 断言表单。
func (s *SamlService) SSOHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	claims, ok := authn.FromContext(r.Context())
	if !ok || claims.UserID <= 0 {
		stdhttp.Error(w, "请先登录 Polaris 控制台再发起 SAML SSO", stdhttp.StatusUnauthorized)
		return
	}
	entityID := strings.TrimSpace(r.URL.Query().Get("entity_id"))
	relayState := r.URL.Query().Get("RelayState")
	if entityID == "" {
		stdhttp.Error(w, "缺少 entity_id 参数", stdhttp.StatusBadRequest)
		return
	}
	htmlBody, err := s.uc.BuildSamlPostFormHTML(r.Context(), entityID, claims.UserID, relayState)
	if err != nil {
		stdhttp.Error(w, err.Error(), stdhttp.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = w.Write([]byte(htmlBody))
}

// SpMetadataHTTP 输出指定外部 SAML IdP 的 SP Metadata XML。
func (s *SamlService) SpMetadataHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	provider := "default"
	if len(parts) >= 3 {
		provider = parts[2]
	}
	xmlDoc := s.uc.BuildSpMetadataXML(provider)
	w.Header().Set("Content-Type", "application/samlmetadata+xml; charset=utf-8")
	w.WriteHeader(stdhttp.StatusOK)
	_, _ = w.Write([]byte(xmlDoc))
}
