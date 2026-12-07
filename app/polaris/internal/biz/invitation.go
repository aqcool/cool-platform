package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	InvitationStatusPending  = "pending"
	InvitationStatusAccepted = "accepted"
	InvitationStatusRevoked  = "revoked"
	InvitationStatusExpired  = "expired"
)

type InvitationRepo interface {
	Create(ctx context.Context, inv *ent.TenantInvitation) (*ent.TenantInvitation, error)
	FindByTokenHash(ctx context.Context, tokenHash string) (*ent.TenantInvitation, error)
	FindByID(ctx context.Context, tenantID, id int64) (*ent.TenantInvitation, error)
	List(ctx context.Context, tenantID int64, status, email string, page, pageSize int) ([]*ent.TenantInvitation, int, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	ConsumeSlot(ctx context.Context, id int64, maxUses int) (bool, error)
}

type InvitationUsecase struct {
	repo        InvitationRepo
	tenantRepo  TenantRepo
	accountRepo AccountRepo
	groupRepo   GroupRepo
	authz       AuthorizationService
	authConf    *conf.Auth
	logger      *slog.Logger
}

func NewInvitationUsecase(
	repo InvitationRepo,
	tenantRepo TenantRepo,
	accountRepo AccountRepo,
	groupRepo GroupRepo,
	authz AuthorizationService,
	authConf *conf.Auth,
	logger *slog.Logger,
) *InvitationUsecase {
	return &InvitationUsecase{
		repo:        repo,
		tenantRepo:  tenantRepo,
		accountRepo: accountRepo,
		groupRepo:   groupRepo,
		authz:       authz,
		authConf:    authConf,
		logger:      logger,
	}
}

func hashInvitationToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}

func generateInvitationToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (uc *InvitationUsecase) buildInviteURL(rawToken string) string {
	base := "http://localhost:8002"
	if uc.authConf != nil && strings.TrimSpace(uc.authConf.ConsoleURL) != "" {
		base = strings.TrimRight(strings.TrimSpace(uc.authConf.ConsoleURL), "/")
	}
	return fmt.Sprintf("%s/auth/invite?token=%s", base, url.QueryEscape(rawToken))
}

func (uc *InvitationUsecase) CreateInvitationFromProto(ctx context.Context, req *v1.CreateInvitationRequest) (*v1.CreateInvitationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		tenantID = claims.TenantID
	}
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}

	rawToken, err := generateInvitationToken()
	if err != nil {
		return nil, err
	}

	expireHours := int(req.GetExpireHours())
	if expireHours <= 0 {
		expireHours = 72
	}
	if expireHours > 24*30 {
		expireHours = 24 * 30
	}
	maxUses := int(req.GetMaxUses())
	if maxUses < 0 {
		maxUses = 1
	}
	email := strings.ToLower(strings.TrimSpace(req.GetEmail()))
	if email != "" && maxUses == 0 {
		maxUses = 1
	}

	created, err := uc.repo.Create(ctx, &ent.TenantInvitation{
		TenantID:  tenantID,
		TokenHash: hashInvitationToken(rawToken),
		Email:     email,
		RoleIds:   req.GetRoleIds(),
		GroupIds:  req.GetGroupIds(),
		InvitedBy: claims.UserID,
		MaxUses:   maxUses,
		UsedCount: 0,
		ExpiresAt: time.Now().Add(time.Duration(expireHours) * time.Hour),
		Status:    InvitationStatusPending,
		Note:      strings.TrimSpace(req.GetNote()),
	})
	if err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "invitation.create",
		OperationType: "CREATE",
		ResourceType:  "invitation",
		TargetType:    "invitation",
		TargetID:      strconv.FormatInt(created.ID, 10),
		Representation: map[string]any{
			"email":    email,
			"max_uses": maxUses,
		},
	})

	inviterName := uc.resolveAccountName(ctx, created.InvitedBy)
	return &v1.CreateInvitationResponse{
		Invitation:  convertInvitationToProto(created, inviterName),
		InviteToken: rawToken,
		InviteUrl:   uc.buildInviteURL(rawToken),
	}, nil
}

func (uc *InvitationUsecase) ListInvitationsFromProto(ctx context.Context, req *v1.ListInvitationsRequest) (*v1.ListInvitationsResponse, error) {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	items, total, err := uc.repo.List(ctx, tenantID, strings.TrimSpace(req.GetStatus()), strings.TrimSpace(req.GetEmail()), int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}

	res := make([]*v1.TenantInvitation, 0, len(items))
	now := time.Now()
	for _, po := range items {
		inviterName := uc.resolveAccountName(ctx, po.InvitedBy)
		pb := convertInvitationToProto(po, inviterName)
		if pb.Status == InvitationStatusPending && po.ExpiresAt.Before(now) {
			pb.Status = InvitationStatusExpired
		}
		res = append(res, pb)
	}
	return &v1.ListInvitationsResponse{Items: res, Total: int32(total)}, nil
}

func (uc *InvitationUsecase) RevokeInvitationFromProto(ctx context.Context, req *v1.RevokeInvitationRequest) error {
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return errors.BadRequest("TENANT_REQUIRED", "缺少租户上下文")
	}
	po, err := uc.repo.FindByID(ctx, tenantID, req.GetId())
	if err != nil {
		return err
	}
	if po.Status == InvitationStatusRevoked {
		return nil
	}
	if err := uc.repo.UpdateStatus(ctx, po.ID, InvitationStatusRevoked); err != nil {
		return err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "invitation.revoke",
		OperationType: "UPDATE",
		ResourceType:  "invitation",
		TargetType:    "invitation",
		TargetID:      strconv.FormatInt(po.ID, 10),
	})
	return nil
}

func (uc *InvitationUsecase) GetInvitationInfoFromProto(ctx context.Context, req *v1.GetInvitationInfoRequest) (*v1.GetInvitationInfoResponse, error) {
	rawToken := strings.TrimSpace(req.GetToken())
	if rawToken == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "邀请令牌不能为空")
	}
	skipCtx := middleware.SkipTenantScope(ctx)
	po, err := uc.repo.FindByTokenHash(skipCtx, hashInvitationToken(rawToken))
	if err != nil {
		return nil, err
	}
	status := po.Status
	if status == InvitationStatusPending && po.ExpiresAt.Before(time.Now()) {
		status = InvitationStatusExpired
	}

	tenantName, tenantSlug, tenantLogo := "", "", ""
	if uc.tenantRepo != nil {
		if t, err := uc.tenantRepo.GetByID(skipCtx, po.TenantID); err == nil && t != nil {
			tenantName = t.Name
			tenantSlug = t.Slug
			tenantLogo = t.Logo
		}
	}

	requiresReg := false
	if po.Email != "" && uc.accountRepo != nil {
		if acc, err := uc.accountRepo.FindByEmail(skipCtx, po.Email); err != nil || acc == nil {
			requiresReg = true
		}
	}

	return &v1.GetInvitationInfoResponse{
		TenantName:           tenantName,
		TenantSlug:           tenantSlug,
		TenantLogo:           tenantLogo,
		Email:                po.Email,
		InvitedByName:        uc.resolveAccountName(skipCtx, po.InvitedBy),
		Status:               status,
		ExpiresAt:            timestamppb.New(po.ExpiresAt),
		RequiresRegistration: requiresReg,
	}, nil
}

func (uc *InvitationUsecase) AcceptInvitationFromProto(ctx context.Context, req *v1.AcceptInvitationRequest) (*v1.AcceptInvitationResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	rawToken := strings.TrimSpace(req.GetToken())
	if rawToken == "" {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "邀请令牌不能为空")
	}

	skipCtx := middleware.SkipTenantScope(ctx)
	po, err := uc.repo.FindByTokenHash(skipCtx, hashInvitationToken(rawToken))
	if err != nil {
		return nil, err
	}
	if po.Status == InvitationStatusRevoked {
		return nil, errors.BadRequest("INVITATION_REVOKED", "该邀请已被撤销")
	}
	if po.ExpiresAt.Before(time.Now()) || po.Status == InvitationStatusExpired {
		return nil, errors.BadRequest("INVITATION_EXPIRED", "该邀请已过期")
	}
	if po.MaxUses > 0 && po.UsedCount >= po.MaxUses {
		return nil, errors.BadRequest("INVITATION_EXHAUSTED", "该邀请已达到最大使用次数")
	}

	account, err := uc.accountRepo.FindByID(skipCtx, claims.UserID)
	if err != nil || account == nil {
		return nil, errors.NotFound("ACCOUNT_NOT_FOUND", "当前账号不存在")
	}
	if po.Email != "" && !strings.EqualFold(strings.TrimSpace(account.Email), po.Email) {
		return nil, errors.Forbidden("INVITATION_EMAIL_MISMATCH", "该邀请仅限指定邮箱账号接受")
	}

	// 原子扣减邀请名额，彻底防止并发超发
	consumed, err := uc.repo.ConsumeSlot(skipCtx, po.ID, po.MaxUses)
	if err != nil {
		return nil, err
	}
	if !consumed {
		return nil, errors.BadRequest("INVITATION_EXHAUSTED", "该邀请已过期、被撤销或达到最大使用次数")
	}

	// 将用户加入目标租户并授予预设角色与用户组
	targetTenantCtx := middleware.WithTenantID(skipCtx, po.TenantID)
	if uc.authz != nil {
		if err := uc.authz.SyncTenantMember(targetTenantCtx, po.TenantID, claims.UserID, account.IsSuper); err != nil {
			return nil, err
		}
		for _, roleID := range po.RoleIds {
			if roleID > 0 {
				if err := uc.authz.AssignRole(targetTenantCtx, claims.UserID, roleID); err != nil && uc.logger != nil {
					uc.logger.Warn("接受邀请分配角色失败", "user_id", claims.UserID, "role_id", roleID, "error", err)
				}
			}
		}
	}
	if uc.groupRepo != nil {
		for _, groupID := range po.GroupIds {
			if groupID > 0 {
				added, _ := uc.groupRepo.AddMembers(skipCtx, po.TenantID, groupID, []int64{claims.UserID})
				if len(added) > 0 && uc.authz != nil {
					_ = uc.authz.AddGroupMembers(targetTenantCtx, po.TenantID, groupID, added)
				}
			}
		}
	}

	tenantName, tenantSlug := "", ""
	if uc.tenantRepo != nil {
		if t, err := uc.tenantRepo.GetByID(skipCtx, po.TenantID); err == nil && t != nil {
			tenantName = t.Name
			tenantSlug = t.Slug
		}
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "invitation.accept",
		OperationType: "UPDATE",
		ResourceType:  "invitation",
		TargetType:    "invitation",
		TargetID:      strconv.FormatInt(po.ID, 10),
		Representation: map[string]any{
			"tenant_id": po.TenantID,
			"user_id":   claims.UserID,
		},
	})

	return &v1.AcceptInvitationResponse{
		TenantId:   po.TenantID,
		TenantName: tenantName,
		TenantSlug: tenantSlug,
	}, nil
}

func (uc *InvitationUsecase) resolveAccountName(ctx context.Context, accountID int64) string {
	if uc.accountRepo == nil || accountID <= 0 {
		return ""
	}
	acc, err := uc.accountRepo.FindByID(middleware.SkipTenantScope(ctx), accountID)
	if err != nil || acc == nil {
		return ""
	}
	if acc.RealName != "" {
		return acc.RealName
	}
	return acc.Username
}

func convertInvitationToProto(po *ent.TenantInvitation, inviterName string) *v1.TenantInvitation {
	return &v1.TenantInvitation{
		Id:            po.ID,
		TenantId:      po.TenantID,
		Email:         po.Email,
		RoleIds:       po.RoleIds,
		GroupIds:      po.GroupIds,
		InvitedBy:     po.InvitedBy,
		InvitedByName: inviterName,
		MaxUses:       int32(po.MaxUses),
		UsedCount:     int32(po.UsedCount),
		Status:        po.Status,
		Note:          po.Note,
		ExpiresAt:     timestamppb.New(po.ExpiresAt),
		CreatedAt:     timestamppb.New(po.CreatedAt),
	}
}
