package service

import (
	"context"
	"encoding/json"
	stdhttp "net/http"
	"strconv"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"google.golang.org/protobuf/types/known/emptypb"
)

type DirectorySyncService struct {
	v1.UnimplementedDirectorySyncServiceServer
	uc *biz.DirectorySyncUsecase
}

func NewDirectorySyncService(uc *biz.DirectorySyncUsecase) *DirectorySyncService {
	return &DirectorySyncService{uc: uc}
}

func (s *DirectorySyncService) ListScimTokens(ctx context.Context, _ *emptypb.Empty) (*v1.ListScimTokensResponse, error) {
	return s.uc.ListScimTokensFromProto(ctx)
}

func (s *DirectorySyncService) CreateScimToken(ctx context.Context, req *v1.CreateScimTokenRequest) (*v1.CreateScimTokenResponse, error) {
	return s.uc.CreateScimTokenFromProto(ctx, req)
}

func (s *DirectorySyncService) RevokeScimToken(ctx context.Context, req *v1.RevokeScimTokenRequest) (*emptypb.Empty, error) {
	if err := s.uc.RevokeScimTokenFromProto(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (s *DirectorySyncService) TriggerDirectorySync(ctx context.Context, req *v1.TriggerDirectorySyncRequest) (*v1.DirectorySyncLogItem, error) {
	return s.uc.TriggerDirectorySyncFromProto(ctx, req.GetProviderId())
}

func (s *DirectorySyncService) ListDirectorySyncLogs(ctx context.Context, req *v1.ListDirectorySyncLogsRequest) (*v1.ListDirectorySyncLogsResponse, error) {
	return s.uc.ListSyncLogsFromProto(ctx, req)
}

func writeSCIMJSON(w stdhttp.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/scim+json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *DirectorySyncService) authenticateSCIM(r *stdhttp.Request) (int64, bool) {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return 0, false
	}
	raw := strings.TrimSpace(auth[7:])
	if raw == "" {
		return 0, false
	}
	tenantID, err := s.uc.ValidateScimBearer(r.Context(), raw)
	if err != nil || tenantID <= 0 {
		return 0, false
	}
	return tenantID, true
}

// ScimServiceProviderConfigHTTP 返回 RFC 7643 ServiceProviderConfig。
func (s *DirectorySyncService) ScimServiceProviderConfigHTTP(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
	writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
		"schemas":               []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
		"patch":                 map[string]any{"supported": true},
		"bulk":                  map[string]any{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
		"filter":                map[string]any{"supported": true, "maxResults": 200},
		"changePassword":        map[string]any{"supported": false},
		"sort":                  map[string]any{"supported": false},
		"etag":                  map[string]any{"supported": false},
		"authenticationSchemes": []map[string]any{{"name": "OAuth Bearer Token", "type": "oauthbearertoken", "primary": true}},
	})
}

// ScimUsersHTTP 处理 RFC 7644 GET/POST /scim/v2/Users。
func (s *DirectorySyncService) ScimUsersHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	tenantID, ok := s.authenticateSCIM(r)
	if !ok {
		writeSCIMJSON(w, stdhttp.StatusUnauthorized, map[string]any{
			"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:Error"},
			"status":  "401",
			"detail":  "invalid SCIM bearer token",
		})
		return
	}

	switch r.Method {
	case stdhttp.MethodGet:
		accounts, err := s.uc.ListTenantAccountsForSCIM(r.Context(), tenantID)
		if err != nil {
			writeSCIMJSON(w, stdhttp.StatusInternalServerError, map[string]any{"status": "500", "detail": err.Error()})
			return
		}
		resources := make([]map[string]any, 0, len(accounts))
		for _, acc := range accounts {
			resources = append(resources, map[string]any{
				"schemas":     []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
				"id":          strconv.FormatInt(acc.ID, 10),
				"externalId":  acc.ExternalID,
				"userName":    acc.Username,
				"displayName": acc.RealName,
				"active":      acc.Status == 1,
				"emails":      []map[string]any{{"value": acc.Email, "primary": true}},
			})
		}
		writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
			"schemas":      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
			"totalResults": len(resources),
			"startIndex":   1,
			"itemsPerPage": len(resources),
			"Resources":    resources,
		})
	case stdhttp.MethodPost:
		var body struct {
			UserName    string `json:"userName"`
			DisplayName string `json:"displayName"`
			Emails      []struct {
				Value string `json:"value"`
			} `json:"emails"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.UserName) == "" {
			writeSCIMJSON(w, stdhttp.StatusBadRequest, map[string]any{"status": "400", "detail": "userName is required"})
			return
		}
		email := ""
		if len(body.Emails) > 0 {
			email = body.Emails[0].Value
		}
		created, err := s.uc.CreateAccountFromSCIM(r.Context(), tenantID, body.UserName, body.DisplayName, email)
		if err != nil {
			writeSCIMJSON(w, stdhttp.StatusConflict, map[string]any{"status": "409", "detail": err.Error()})
			return
		}
		writeSCIMJSON(w, stdhttp.StatusCreated, map[string]any{
			"schemas":     []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			"id":          strconv.FormatInt(created.GetId(), 10),
			"userName":    created.GetUsername(),
			"displayName": created.GetRealName(),
			"active":      true,
		})
	default:
		w.WriteHeader(stdhttp.StatusMethodNotAllowed)
	}
}

// ScimUserByIDHTTP 处理 RFC 7644 GET/PATCH/PUT/DELETE /scim/v2/Users/{id}（支持离职停用与删除）。
func (s *DirectorySyncService) ScimUserByIDHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	tenantID, ok := s.authenticateSCIM(r)
	if !ok {
		writeSCIMJSON(w, stdhttp.StatusUnauthorized, map[string]any{
			"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:Error"},
			"status":  "401",
			"detail":  "invalid SCIM bearer token",
		})
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeSCIMJSON(w, stdhttp.StatusBadRequest, map[string]any{"status": "400", "detail": "missing user id"})
		return
	}
	userID, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || userID <= 0 {
		writeSCIMJSON(w, stdhttp.StatusBadRequest, map[string]any{"status": "400", "detail": "invalid user id"})
		return
	}

	switch r.Method {
	case stdhttp.MethodGet:
		acc, err := s.uc.GetAccountForSCIM(r.Context(), tenantID, userID)
		if err != nil {
			writeSCIMJSON(w, stdhttp.StatusNotFound, map[string]any{"status": "404", "detail": "user not found"})
			return
		}
		writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
			"schemas":     []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			"id":          strconv.FormatInt(acc.ID, 10),
			"externalId":  acc.ExternalID,
			"userName":    acc.Username,
			"displayName": acc.RealName,
			"active":      acc.Status == 1,
			"emails":      []map[string]any{{"value": acc.Email, "primary": true}},
		})
	case stdhttp.MethodPatch, stdhttp.MethodPut:
		var body struct {
			Active     *bool `json:"active"`
			Operations []struct {
				Op    string `json:"op"`
				Path  string `json:"path"`
				Value any    `json:"value"`
			} `json:"Operations"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeSCIMJSON(w, stdhttp.StatusBadRequest, map[string]any{"status": "400", "detail": "invalid JSON body"})
			return
		}
		active := body.Active
		for _, op := range body.Operations {
			if strings.EqualFold(op.Path, "active") {
				if b, ok := op.Value.(bool); ok {
					active = &b
				}
			} else if m, ok := op.Value.(map[string]any); ok {
				if b, ok := m["active"].(bool); ok {
					active = &b
				}
			}
		}
		if active == nil {
			acc, err := s.uc.GetAccountForSCIM(r.Context(), tenantID, userID)
			if err != nil {
				writeSCIMJSON(w, stdhttp.StatusNotFound, map[string]any{"status": "404", "detail": "user not found"})
				return
			}
			writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
				"schemas":  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
				"id":       strconv.FormatInt(acc.ID, 10),
				"userName": acc.Username,
				"active":   acc.Status == 1,
			})
			return
		}
		updated, err := s.uc.SetAccountActiveForSCIM(r.Context(), tenantID, userID, *active)
		if err != nil {
			writeSCIMJSON(w, stdhttp.StatusBadRequest, map[string]any{"status": "400", "detail": err.Error()})
			return
		}
		writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
			"schemas":  []string{"urn:ietf:params:scim:schemas:core:2.0:User"},
			"id":       strconv.FormatInt(updated.ID, 10),
			"userName": updated.Username,
			"active":   updated.Status == 1,
		})
	case stdhttp.MethodDelete:
		if err := s.uc.DeleteAccountForSCIM(r.Context(), tenantID, userID); err != nil {
			writeSCIMJSON(w, stdhttp.StatusNotFound, map[string]any{"status": "404", "detail": err.Error()})
			return
		}
		w.WriteHeader(stdhttp.StatusNoContent)
	default:
		w.WriteHeader(stdhttp.StatusMethodNotAllowed)
	}
}

// ScimGroupsHTTP 处理 RFC 7644 GET /scim/v2/Groups。
func (s *DirectorySyncService) ScimGroupsHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	tenantID, ok := s.authenticateSCIM(r)
	if !ok {
		writeSCIMJSON(w, stdhttp.StatusUnauthorized, map[string]any{
			"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:Error"},
			"status":  "401",
			"detail":  "invalid SCIM bearer token",
		})
		return
	}
	groups, err := s.uc.ListTenantGroupsForSCIM(r.Context(), tenantID)
	if err != nil {
		writeSCIMJSON(w, stdhttp.StatusInternalServerError, map[string]any{"status": "500", "detail": err.Error()})
		return
	}
	resources := make([]map[string]any, 0, len(groups))
	for _, g := range groups {
		resources = append(resources, map[string]any{
			"schemas":     []string{"urn:ietf:params:scim:schemas:core:2.0:Group"},
			"id":          strconv.FormatInt(g.ID, 10),
			"displayName": g.Name,
		})
	}
	writeSCIMJSON(w, stdhttp.StatusOK, map[string]any{
		"schemas":      []string{"urn:ietf:params:scim:api:messages:2.0:ListResponse"},
		"totalResults": len(resources),
		"startIndex":   1,
		"itemsPerPage": len(resources),
		"Resources":    resources,
	})
}
