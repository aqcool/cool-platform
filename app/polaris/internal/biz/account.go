package biz

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/event"
	"github.com/aqcool/cool-platform/app/polaris/internal/infra/utility/utils"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AccountRepo is a Account repo.
type AccountRepo interface {
	FindByID(context.Context, int64) (*ent.Account, error)
	FindByIDs(context.Context, []int64) ([]*ent.Account, error)
	FindByName(context.Context, string) (*ent.Account, error)
	FindByEmail(context.Context, string) (*ent.Account, error)
	FindByMobile(context.Context, string) (*ent.Account, error)
	ListAccounts(context.Context, ...ListOption) ([]*ent.Account, int, error)
	CreateAccount(context.Context, *ent.Account) (*ent.Account, error)
	UpdateAccount(context.Context, *ent.Account) (*ent.Account, error)
	UpdatePassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time) error
	AdminResetPassword(ctx context.Context, userID int64, passwordHash string, passwordHistory []string, passwordChangedAt time.Time, mustChangePassword bool) error
	ActivatePendingAccount(ctx context.Context, userID int64, tenantID int64, passwordHash string, passwordChangedAt time.Time) error
	UpdateLockedUntil(ctx context.Context, userID int64, lockedUntil *time.Time) error
	UpdateDeletionScheduledAt(ctx context.Context, userID int64, scheduledAt *time.Time) error
	MarkEmailVerified(ctx context.Context, accountID int64, verified bool) error
	MarkPhoneVerified(ctx context.Context, accountID int64, verified bool) error
	DeleteAccount(context.Context, int64) error
}

// AccountUsecase is a Account usecase.
type AccountUsecase struct {
	account       AccountRepo
	role          RoleRepo
	group         GroupRepo
	permission    PermissionRepo
	authz         AuthorizationService
	configuration ConfigurationRepo
	twoFactor     TwoFactorRepo
	webauthn      WebAuthNRepo
	messageSender MessageSender
	flowStore     LoginFlowStore
	revocations   TokenRevocationRepo
	sessionRepo   LoginSessionRepo
	authConf      *conf.Auth
}

// NewAccountUsecase new a Account usecase.
func NewAccountUsecase(repo AccountRepo, roleRepo RoleRepo, groupRepo GroupRepo, permissionRepo PermissionRepo, authzService AuthorizationService, configurationRepo ConfigurationRepo, twoFactorRepo TwoFactorRepo, webauthnRepo WebAuthNRepo, messageSender MessageSender, flowStore LoginFlowStore, revocations TokenRevocationRepo, sessionRepo LoginSessionRepo, authConf *conf.Auth) *AccountUsecase {
	return &AccountUsecase{
		account:       repo,
		role:          roleRepo,
		group:         groupRepo,
		permission:    permissionRepo,
		authz:         authzService,
		configuration: configurationRepo,
		twoFactor:     twoFactorRepo,
		webauthn:      webauthnRepo,
		messageSender: messageSender,
		flowStore:     flowStore,
		revocations:   revocations,
		sessionRepo:   sessionRepo,
		authConf:      authConf,
	}
}

const (
	AccountStatusActive   = 1
	AccountStatusDisabled = 2
	AccountStatusPending  = 3

	inviteTokenTTL = 24 * time.Hour

	PasswordExpireActionEnforce = "enforce"
	PasswordExpireActionRemind  = "remind"

	defaultPasswordMinLength    = 8
	defaultPasswordHistoryCount = 5
	defaultPasswordMaxAgeDays   = 90
	defaultPasswordReminderDays = 14
)

type InviteTokenPayload struct {
	AccountID int64  `json:"account_id"`
	TenantID  int64  `json:"tenant_id"`
	Email     string `json:"email"`
	Username  string `json:"username"`
	RealName  string `json:"real_name"`
	ExpiresAt int64  `json:"expires_at"`
}

type SelfRegisterInput struct {
	Identity      string
	IdentityType  string
	Password      string
	Username      string
	RealName      string
	RoleIDs       []int64
	GroupIDs      []int64
	EmailVerified bool
	PhoneVerified bool
}

type passwordPolicy struct {
	MinLength      int
	RequireSpecial bool
	HistoryCount   int
	MaxAgeDays     int
	ReminderDays   int
	ExpireAction   string
}

func defaultPasswordPolicy() passwordPolicy {
	return passwordPolicy{
		MinLength:    defaultPasswordMinLength,
		HistoryCount: defaultPasswordHistoryCount,
		MaxAgeDays:   defaultPasswordMaxAgeDays,
		ReminderDays: defaultPasswordReminderDays,
		ExpireAction: PasswordExpireActionEnforce,
	}
}

func effectiveConfigurationValue(config *ent.Configuration) string {
	if config.ConfigValue != "" {
		return config.ConfigValue
	}
	return config.DefaultValue
}

func (uc *AccountUsecase) passwordPolicy(ctx context.Context, tenantID int64) (passwordPolicy, error) {
	policy := defaultPasswordPolicy()
	if uc.configuration == nil {
		return policy, nil
	}

	configs, err := uc.configuration.FindByGroup(ctx, tenantID, ConfigurationGroupSecurity)
	if err != nil {
		return passwordPolicy{}, err
	}
	values := make(map[string]string, len(configs))
	for _, config := range configs {
		values[config.Key] = effectiveConfigurationValue(config)
	}

	policy.MinLength = passwordPolicyInt(values[ConfigSecurityPasswordMinLength], defaultPasswordMinLength, 6, 128)
	policy.HistoryCount = passwordPolicyInt(values[ConfigSecurityPasswordHistoryCount], defaultPasswordHistoryCount, 0, 24)
	policy.MaxAgeDays = passwordPolicyInt(values[ConfigSecurityPasswordMaxAgeDays], defaultPasswordMaxAgeDays, 0, 3650)
	policy.ReminderDays = passwordPolicyInt(values[ConfigSecurityPasswordReminderDays], defaultPasswordReminderDays, 0, 365)
	if policy.MaxAgeDays > 0 && policy.ReminderDays > policy.MaxAgeDays {
		policy.ReminderDays = policy.MaxAgeDays
	}
	if value, ok := values[ConfigSecurityPasswordRequireSpecial]; ok {
		if parsed, parseErr := strconv.ParseBool(value); parseErr == nil {
			policy.RequireSpecial = parsed
		}
	}
	if strings.EqualFold(strings.TrimSpace(values[ConfigSecurityPasswordExpireAction]), PasswordExpireActionRemind) {
		policy.ExpireAction = PasswordExpireActionRemind
	}
	return policy, nil
}

// ShouldForcePasswordChangeOnExpiry 判断账号密码是否已超过租户有效期且策略配置为登录时强制改密。
func (uc *AccountUsecase) ShouldForcePasswordChangeOnExpiry(ctx context.Context, acct *ent.Account) bool {
	if acct == nil {
		return false
	}
	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil || policy.MaxAgeDays <= 0 || policy.ExpireAction != PasswordExpireActionEnforce {
		return false
	}
	changedAt := acct.CreatedAt
	if acct.PasswordChangedAt != nil {
		changedAt = *acct.PasswordChangedAt
	}
	return !time.Now().Before(changedAt.AddDate(0, 0, policy.MaxAgeDays))
}

func passwordPolicyInt(value string, fallback, minValue, maxValue int) int {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < minValue || parsed > maxValue {
		return fallback
	}
	return parsed
}

// HashPassword 使用 bcrypt 对密码进行哈希加密
func (uc *AccountUsecase) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// VerifyPassword 验证密码是否匹配
func (uc *AccountUsecase) VerifyPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// convertAccount converts ent.Account to v1.Account proto type
func convertAccount(po *ent.Account) *v1.Account {
	acc := &v1.Account{
		Id:                 po.ID,
		TenantId:           po.TenantID,
		RealName:           po.RealName,
		Username:           po.Username,
		Avatar:             po.Avatar,
		Email:              po.Email,
		EmailVerified:      po.EmailVerified,
		Mobile:             po.Mobile,
		PhoneVerified:      po.PhoneVerified,
		Remark:             po.Remark,
		Status:             int32(po.Status),
		Name:               po.Name,
		IsSuper:            po.IsSuper,
		MustChangePassword: po.MustChangePassword,
		CreatedAt:          timestamppb.New(po.CreatedAt),
		UpdatedAt:          timestamppb.New(po.UpdatedAt),
	}
	if po.LastActiveAt != nil {
		acc.LastActiveAt = timestamppb.New(*po.LastActiveAt)
	}
	if po.LockedUntil != nil {
		acc.LockedUntil = timestamppb.New(*po.LockedUntil)
	}
	return acc
}

func uniqueInt64s(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}
	return result
}

func (uc *AccountUsecase) attachAccountBindings(ctx context.Context, acc *v1.Account) *v1.Account {
	if acc == nil || acc.Id == 0 {
		return acc
	}
	if roleIDs, err := uc.authz.GetUserRoles(ctx, acc.Id); err == nil {
		acc.RoleIds = roleIDs
	} else {
		slog.Warn(fmt.Sprintf("Failed to attach account roles: %v", err))
	}
	if uc.group != nil {
		if groupIDs, err := uc.group.GetAccountGroupIDs(ctx, acc.Id); err == nil {
			acc.GroupIds = groupIDs
		} else {
			slog.Warn(fmt.Sprintf("Failed to attach account groups: %v", err))
		}
		if primaryGroupID, err := uc.group.GetAccountPrimaryGroupID(ctx, acc.Id); err == nil {
			acc.PrimaryGroupId = primaryGroupID
		} else {
			slog.Warn(fmt.Sprintf("Failed to attach account primary group: %v", err))
		}
	}
	if uc.twoFactor != nil {
		if enabled, err := uc.twoFactor.Is2FAEnabled(ctx, acc.Id); err == nil {
			acc.TotpEnabled = enabled
		}
	}
	return acc
}

func (uc *AccountUsecase) validateRoleIDs(ctx context.Context, roleIDs []int64) ([]int64, error) {
	roleIDs = uniqueInt64s(roleIDs)
	if len(roleIDs) == 0 {
		return roleIDs, nil
	}
	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	if len(roles) != len(roleIDs) {
		return nil, errors.NotFound("ROLE", "部分角色不存在")
	}
	return roleIDs, nil
}

func (uc *AccountUsecase) validateGroupIDs(ctx context.Context, groupIDs []int64) ([]int64, error) {
	groupIDs = uniqueInt64s(groupIDs)
	if len(groupIDs) == 0 || uc.group == nil {
		return groupIDs, nil
	}
	groups, err := uc.group.FindByIDs(ctx, groupIDs)
	if err != nil {
		return nil, err
	}
	if len(groups) != len(groupIDs) {
		return nil, errors.NotFound("GROUP", "部分用户组不存在")
	}
	return groupIDs, nil
}

func (uc *AccountUsecase) validatePrimaryGroupID(ctx context.Context, primaryGroupID int64) error {
	if primaryGroupID <= 0 || uc.group == nil {
		return nil
	}
	_, err := uc.group.FindByID(ctx, primaryGroupID)
	return err
}

// syncAccountRoles 以差量方式同步账号角色；checkCaller 为 true 时校验管理员不能授予超出自身权限的角色（自助注册分配默认角色时为 false）。
func (uc *AccountUsecase) syncAccountRoles(ctx context.Context, accountID int64, roleIDs []int64, checkCaller bool) error {
	roleIDs, err := uc.validateRoleIDs(ctx, roleIDs)
	if err != nil {
		return err
	}

	existing, err := uc.authz.GetUserRoles(ctx, accountID)
	if err != nil {
		return err
	}

	existSet := make(map[int64]bool)
	for _, id := range existing {
		existSet[id] = true
	}
	newSet := make(map[int64]bool)
	for _, id := range roleIDs {
		newSet[id] = true
	}
	if checkCaller {
		var added []int64
		for _, id := range roleIDs {
			if !existSet[id] {
				added = append(added, id)
			}
		}
		if err := ensureCallerCanGrantRoles(ctx, uc.role, uc.permission, uc.authz, added); err != nil {
			return err
		}
	}

	roleList, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return err
	}
	roleMap := make(map[int64]*ent.Role, len(roleList))
	for _, r := range roleList {
		roleMap[r.ID] = r
	}

	for _, id := range roleIDs {
		if !existSet[id] {
			var validFrom, validUntil *time.Time
			if r, ok := roleMap[id]; ok {
				validFrom = r.ValidFrom
				validUntil = r.ValidUntil
			}
			if err := uc.authz.AssignRoleWithValidity(ctx, accountID, id, validFrom, validUntil); err != nil {
				return err
			}
		}
	}

	for _, id := range existing {
		if !newSet[id] {
			if err := uc.authz.RevokeRole(ctx, accountID, id); err != nil {
				return err
			}
		}
	}

	return nil
}

func (uc *AccountUsecase) syncAccountGroups(ctx context.Context, tenantID, accountID int64, groupIDs []int64, primaryGroupID int64) error {
	if uc.group == nil {
		return nil
	}
	if primaryGroupID > 0 {
		groupIDs = append(groupIDs, primaryGroupID)
	}
	groupIDs, err := uc.validateGroupIDs(ctx, groupIDs)
	if err != nil {
		return err
	}
	added, removed, err := uc.group.SyncAccountGroups(ctx, tenantID, accountID, groupIDs, primaryGroupID)
	if err != nil {
		return err
	}
	if uc.authz != nil {
		if len(added) > 0 {
			groups, findErr := uc.group.FindByIDs(ctx, added)
			if findErr != nil {
				return findErr
			}
			for _, g := range groups {
				if g.Status == GroupStatusEnabled {
					if err := uc.authz.AddGroupMembers(ctx, tenantID, g.ID, []int64{accountID}); err != nil {
						return err
					}
				}
			}
		}
		for _, gid := range removed {
			if err := uc.authz.RemoveGroupMembers(ctx, tenantID, gid, []int64{accountID}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (uc *AccountUsecase) rollbackCreatedAccount(ctx context.Context, accountID int64) {
	if err := uc.authz.DeleteUserPolicies(ctx, accountID); err != nil {
		slog.Error(fmt.Sprintf("Failed to rollback account policies: %v", err))
	}
	if err := uc.account.DeleteAccount(ctx, accountID); err != nil {
		slog.Error(fmt.Sprintf("Failed to rollback account creation: %v", err))
	}
}

// CreateAccount creates a new Account user with complete business logic.
// It supports either direct initial password (optionally forcing change on first login)
// or sending a 24-hour email invitation link for pending activation.
func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *v1.CreateAccountRequest) (*v1.Account, error) {
	// 超级管理员是系统保留身份，账号管理权限不能用于创建绕过授权的账号。
	if req.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_READONLY", "超级管理员只能通过初始化或受控运维创建")
	}
	tenantID := middleware.GetTenantIDFromContext(ctx)
	if tenantID <= 0 {
		return nil, middleware.ErrTenantNotFound
	}
	if err := uc.validatePrimaryGroupID(ctx, req.PrimaryGroupId); err != nil {
		return nil, err
	}
	policy, err := uc.passwordPolicy(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var (
		hashedPassword    string
		passwordChangedAt *time.Time
		email             = strings.TrimSpace(req.Email)
		status            = int(req.Status)
		mustChangePwd     = req.MustChangePassword
	)

	if req.SendInvite {
		if uc.messageSender == nil || uc.flowStore == nil {
			return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "邮件服务未配置，无法发送邀请激活链接")
		}
		_, normalizedEmail, _, emailErr := normalizeContactTarget("email", email)
		if emailErr != nil {
			return nil, errors.BadRequest("INVITE_EMAIL_REQUIRED", "发送邀请激活必须填写有效的邮箱地址")
		}
		email = normalizedEmail
		if existing, findErr := uc.account.FindByEmail(ctx, email); findErr == nil && existing != nil {
			return nil, errors.Conflict("EMAIL_ALREADY_USED", "该邮箱已被其他账号使用")
		}
		// 受邀账号在用户激活设置密码前使用不可预测的随机占位密码，防止任何密码碰撞登录。
		placeholderBytes := make([]byte, 32)
		if _, randErr := rand.Read(placeholderBytes); randErr != nil {
			return nil, errors.InternalServer("ACCOUNT", "初始化占位凭据失败")
		}
		hashedPassword, err = uc.HashPassword(base64.RawURLEncoding.EncodeToString(placeholderBytes))
		if err != nil {
			return nil, errors.InternalServer("ACCOUNT", "密码加密失败")
		}
		status = AccountStatusPending
		mustChangePwd = false
	} else {
		if req.Password == "" {
			return nil, errors.BadRequest("PASSWORD_REQUIRED", "密码不能为空")
		}
		if err := validatePasswordComplexity(req.Password, policy); err != nil {
			return nil, err
		}
		hashedPassword, err = uc.HashPassword(req.Password)
		if err != nil {
			return nil, errors.InternalServer("ACCOUNT", "密码加密失败")
		}
		now := time.Now()
		passwordChangedAt = &now
		if status == 0 {
			status = AccountStatusActive
		}
		if status != AccountStatusActive && status != AccountStatusDisabled {
			return nil, errors.BadRequest("INVALID_STATUS", "无效的账号状态")
		}
	}

	roleIDs, err := uc.validateRoleIDs(ctx, req.RoleIds)
	if err != nil {
		return nil, err
	}
	groupIDs, err := uc.validateGroupIDs(ctx, req.GroupIds)
	if err != nil {
		return nil, err
	}

	accountCreate := &ent.Account{
		TenantID:           tenantID,
		RealName:           req.RealName,
		Username:           req.Username,
		PasswordHash:       hashedPassword,
		PasswordChangedAt:  passwordChangedAt,
		MustChangePassword: mustChangePwd,
		Avatar:             req.Avatar,
		Email:              email,
		EmailVerified:      false,
		Mobile:             strings.TrimSpace(req.Mobile),
		PhoneVerified:      false,
		Remark:             req.Remark,
		Status:             status,
		Name:               req.Name,
	}

	// 4. 创建账户
	created, err := uc.account.CreateAccount(ctx, accountCreate)
	if err != nil {
		if isAccountUsernameConstraintError(err) {
			return nil, ErrAccountUsernameExists
		}
		return nil, err
	}

	if err := uc.authz.SyncTenantMember(ctx, created.TenantID, created.ID, created.IsSuper); err != nil {
		uc.rollbackCreatedAccount(ctx, created.ID)
		return nil, err
	}

	if req.RoleIds != nil {
		if err := uc.syncAccountRoles(ctx, created.ID, roleIDs, true); err != nil {
			uc.rollbackCreatedAccount(ctx, created.ID)
			return nil, err
		}
	}
	if req.GroupIds != nil || req.PrimaryGroupId > 0 {
		if err := uc.syncAccountGroups(ctx, created.TenantID, created.ID, groupIDs, req.PrimaryGroupId); err != nil {
			uc.rollbackCreatedAccount(ctx, created.ID)
			return nil, err
		}
	}

	if req.SendInvite {
		if err := uc.issueAndSendInvite(ctx, created); err != nil {
			uc.rollbackCreatedAccount(ctx, created.ID)
			return nil, err
		}
	}

	targets := make([]AuditTarget, 0, len(roleIDs)+len(groupIDs))
	for _, gid := range groupIDs {
		targets = append(targets, auditTarget("group", gid, ""))
	}
	for _, rid := range roleIDs {
		targets = append(targets, auditTarget("role", rid, ""))
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      created.TenantID,
		EventType:     "user.created",
		OperationType: AdminOperationCreate,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(created.ID),
		TargetName:    created.Username,
		Targets:       targets,
		Summary:       fmt.Sprintf("创建账号 %s", created.Username),
		Representation: map[string]any{
			"username":             created.Username,
			"real_name":            created.RealName,
			"primary_group_id":     req.PrimaryGroupId,
			"role_ids":             roleIDs,
			"group_ids":            groupIDs,
			"status":               created.Status,
			"must_change_password": created.MustChangePassword,
			"send_invite":          req.SendInvite,
			"email":                maskAuditContact(created.Email),
			"mobile":               maskAuditContact(created.Mobile),
		},
	})

	// 6. 转换为 proto 类型返回
	return uc.attachAccountBindings(ctx, convertAccount(created)), nil
}

// GetProfile returns the profile of the currently logged-in account.
func (uc *AccountUsecase) GetProfile(ctx context.Context, req *emptypb.Empty) (*v1.Account, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	account, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	profile := uc.attachAccountBindings(ctx, convertAccount(account))
	profile.IsSuper = actor.IsSuper && account.IsSuper
	if uc.twoFactor != nil {
		if enabled, err := uc.twoFactor.Is2FAEnabled(ctx, account.ID); err == nil {
			profile.TotpEnabled = enabled
		}
	}
	return profile, nil
}

const (
	contactCodeTTL        = 10 * time.Minute
	contactCodeCooldown   = 60 * time.Second
	contactCodeMaxHourly  = 5
	contactCodeMaxAttempt = 5
)

var contactMobileRegex = regexp.MustCompile(`^\+?[1-9]\d{6,14}$`)

type contactVerifyState struct {
	UserID   int64  `json:"user_id"`
	TenantID int64  `json:"tenant_id"`
	Channel  string `json:"channel"`
	Target   string `json:"target"`
	Code     string `json:"code"`
	SentAt   int64  `json:"sent_at"`
	Attempts int    `json:"attempts"`
}

func normalizeContactTarget(channel, rawTarget string) (string, string, string, error) {
	ch := strings.ToLower(strings.TrimSpace(channel))
	target := strings.TrimSpace(rawTarget)
	switch ch {
	case "email":
		target = strings.ToLower(target)
		if target == "" || strings.ContainsAny(target, " <>\t\r\n") {
			return "", "", "", errors.BadRequest("INVALID_EMAIL", "请输入有效的邮箱地址")
		}
		addr, err := mail.ParseAddress(target)
		if err != nil || addr.Address != target {
			return "", "", "", errors.BadRequest("INVALID_EMAIL", "请输入有效的邮箱地址")
		}
		return ch, target, utils.Email(target), nil
	case "sms":
		if !contactMobileRegex.MatchString(target) {
			return "", "", "", errors.BadRequest("INVALID_MOBILE", "请输入有效的手机号")
		}
		return ch, target, utils.Mobile(target), nil
	default:
		return "", "", "", errors.BadRequest("INVALID_CONTACT_CHANNEL", "不支持的验证渠道")
	}
}

func contactVerifyStoreKey(tenantID, userID int64, channel, target string) string {
	return fmt.Sprintf("%d:%d:%s:%s", tenantID, userID, channel, target)
}

func (uc *AccountUsecase) checkContactConflict(ctx context.Context, selfID int64, channel, target string) error {
	switch channel {
	case "email":
		other, err := uc.account.FindByEmail(ctx, target)
		if err == nil && other != nil && other.ID != selfID {
			return errors.Conflict("EMAIL_ALREADY_USED", "该邮箱已被其他账号使用")
		}
	case "sms":
		other, err := uc.account.FindByMobile(ctx, target)
		if err == nil && other != nil && other.ID != selfID {
			return errors.Conflict("MOBILE_ALREADY_USED", "该手机号已被其他账号使用")
		}
	}
	return nil
}

// UpdateProfile updates the current user's own basic profile fields (real_name, avatar, remark).
func (uc *AccountUsecase) UpdateProfile(ctx context.Context, req *v1.UpdateProfileRequest) (*v1.Account, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok || actor.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	existing, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	realName := existing.RealName
	if req.RealName != nil {
		trimmed := strings.TrimSpace(*req.RealName)
		if trimmed == "" {
			return nil, errors.BadRequest("INVALID_REAL_NAME", "姓名不能为空")
		}
		if utf8.RuneCountInString(trimmed) > 50 {
			return nil, errors.BadRequest("INVALID_REAL_NAME", "姓名长度不能超过 50 个字符")
		}
		realName = trimmed
	}

	avatar := existing.Avatar
	if req.Avatar != nil {
		trimmed := strings.TrimSpace(*req.Avatar)
		if len(trimmed) > 512 {
			return nil, errors.BadRequest("INVALID_AVATAR", "头像地址过长")
		}
		avatar = trimmed
	}

	remark := existing.Remark
	if req.Remark != nil {
		trimmed := strings.TrimSpace(*req.Remark)
		if utf8.RuneCountInString(trimmed) > 200 {
			return nil, errors.BadRequest("INVALID_REMARK", "个人简介不能超过 200 个字符")
		}
		remark = trimmed
	}

	if _, err := uc.account.UpdateAccount(ctx, &ent.Account{
		ID:                 existing.ID,
		TenantID:           existing.TenantID,
		RealName:           realName,
		Username:           existing.Username,
		Avatar:             avatar,
		Email:              existing.Email,
		EmailVerified:      existing.EmailVerified,
		Mobile:             existing.Mobile,
		PhoneVerified:      existing.PhoneVerified,
		MustChangePassword: existing.MustChangePassword,
		Remark:             remark,
		Status:             existing.Status,
		Name:               existing.Name,
		IsSuper:            existing.IsSuper,
	}); err != nil {
		return nil, err
	}

	return uc.GetProfile(ctx, &emptypb.Empty{})
}

// SendContactCode sends a 6-digit verification code to the target email or mobile number.
func (uc *AccountUsecase) SendContactCode(ctx context.Context, req *v1.SendContactCodeRequest) (*v1.SendContactCodeResponse, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok || actor.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	if uc.messageSender == nil {
		return nil, errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "消息服务未配置，无法发送验证码")
	}
	if uc.flowStore == nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "验证码存储服务不可用")
	}

	channel, target, masked, err := normalizeContactTarget(req.GetChannel(), req.GetTarget())
	if err != nil {
		return nil, err
	}

	existing, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	tenantID := existing.TenantID
	if tenantID <= 0 {
		tenantID = actor.TenantID
	}
	if tenantID <= 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "缺少有效的租户上下文")
	}

	if err := uc.checkContactConflict(ctx, existing.ID, channel, target); err != nil {
		return nil, err
	}
	if (channel == "email" && strings.EqualFold(existing.Email, target) && existing.EmailVerified) ||
		(channel == "sms" && existing.Mobile == target && existing.PhoneVerified) {
		return nil, errors.BadRequest("CONTACT_ALREADY_VERIFIED", "当前联系方式已验证，无需重复验证")
	}

	storeKey := contactVerifyStoreKey(tenantID, existing.ID, channel, target)
	if raw, found, getErr := uc.flowStore.GetContactVerifyCode(ctx, storeKey); getErr == nil && found {
		var prev contactVerifyState
		if json.Unmarshal(raw, &prev) == nil && prev.SentAt > 0 {
			since := time.Since(time.Unix(prev.SentAt, 0))
			if since < contactCodeCooldown {
				remaining := int((contactCodeCooldown - since).Seconds()) + 1
				return nil, errors.BadRequest("CODE_COOLDOWN", fmt.Sprintf("请等待 %d 秒后重试", remaining))
			}
		}
	}

	quotaType := "contact_" + channel
	if hourlyCount, _ := uc.flowStore.GetCodeHourlyCount(ctx, existing.ID, quotaType); hourlyCount >= contactCodeMaxHourly {
		return nil, errors.BadRequest("RATE_LIMITED", "发送次数过多，请稍后再试")
	}

	code, err := generateNumericCode(6)
	if err != nil {
		return nil, errors.InternalServer("GENERATE_CODE_FAILED", "生成验证码失败")
	}

	if channel == "email" {
		subject := "验证您的邮箱地址"
		htmlContent := fmt.Sprintf(`<div style="padding:16px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;"><p>您正在绑定或验证邮箱地址，验证码为：</p><p style="font-size:24px;font-weight:700;letter-spacing:4px;">%s</p><p style="color:#666;font-size:12px;">验证码 10 分钟内有效，如非本人操作请忽略。</p></div>`, code)
		if sendErr := uc.messageSender.SendEmailHTML(ctx, tenantID, target, subject, htmlContent); sendErr != nil {
			return nil, sendErr
		}
	} else {
		content := fmt.Sprintf("您正在绑定或验证手机号，验证码为 %s，10分钟内有效，请勿泄露。", code)
		if sendErr := uc.messageSender.SendSMS(ctx, tenantID, target, content); sendErr != nil {
			return nil, sendErr
		}
	}

	payload, err := json.Marshal(contactVerifyState{
		UserID:   existing.ID,
		TenantID: tenantID,
		Channel:  channel,
		Target:   target,
		Code:     code,
		SentAt:   time.Now().Unix(),
		Attempts: 0,
	})
	if err != nil {
		return nil, errors.InternalServer("CODE_STATE_ENCODE_FAILED", "验证码状态编码失败")
	}
	if err := uc.flowStore.SaveContactVerifyCode(ctx, storeKey, payload, contactCodeTTL); err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码保存失败")
	}
	_ = uc.flowStore.IncrCodeHourlyCount(ctx, existing.ID, quotaType, time.Hour)

	return &v1.SendContactCodeResponse{
		ExpiresIn:    int64(contactCodeTTL.Seconds()),
		MaskedTarget: masked,
	}, nil
}

// VerifyContact verifies a 6-digit code and binds/verifies the user's email or mobile.
func (uc *AccountUsecase) VerifyContact(ctx context.Context, req *v1.VerifyContactRequest) (*v1.Account, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok || actor.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	if uc.flowStore == nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_UNAVAILABLE", "验证码存储服务不可用")
	}

	channel, target, _, err := normalizeContactTarget(req.GetChannel(), req.GetTarget())
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(req.GetCode())
	if len(code) != 6 {
		return nil, errors.BadRequest("INVALID_CODE", "请输入 6 位数字验证码")
	}

	existing, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	tenantID := existing.TenantID
	if tenantID <= 0 {
		tenantID = actor.TenantID
	}

	storeKey := contactVerifyStoreKey(tenantID, existing.ID, channel, target)
	raw, found, err := uc.flowStore.GetContactVerifyCode(ctx, storeKey)
	if err != nil {
		return nil, errors.InternalServer("LOGIN_FLOW_CACHE_ERROR", "验证码校验失败")
	}
	if !found {
		return nil, errors.BadRequest("OTP_EXPIRED", "验证码不存在或已过期，请重新获取")
	}

	var state contactVerifyState
	if err := json.Unmarshal(raw, &state); err != nil {
		_ = uc.flowStore.DeleteContactVerifyCode(ctx, storeKey)
		return nil, errors.BadRequest("OTP_EXPIRED", "验证码已失效，请重新获取")
	}
	if state.Attempts >= contactCodeMaxAttempt {
		_ = uc.flowStore.DeleteContactVerifyCode(ctx, storeKey)
		return nil, errors.BadRequest("OTP_LOCKED", "验证码错误次数过多，请重新获取")
	}

	if subtle.ConstantTimeCompare([]byte(state.Code), []byte(code)) != 1 {
		state.Attempts++
		remaining := contactCodeMaxAttempt - state.Attempts
		if remaining <= 0 {
			_ = uc.flowStore.DeleteContactVerifyCode(ctx, storeKey)
			return nil, errors.BadRequest("OTP_LOCKED", "验证码错误次数过多，请重新获取")
		}
		if updatedPayload, marshalErr := json.Marshal(state); marshalErr == nil {
			ttl := time.Until(time.Unix(state.SentAt, 0).Add(contactCodeTTL))
			if ttl < time.Minute {
				ttl = time.Minute
			}
			_ = uc.flowStore.SaveContactVerifyCode(ctx, storeKey, updatedPayload, ttl)
		}
		return nil, errors.BadRequest("INVALID_CODE", fmt.Sprintf("验证码错误，还剩 %d 次机会", remaining))
	}

	if err := uc.checkContactConflict(ctx, existing.ID, channel, target); err != nil {
		return nil, err
	}

	updateEntity := &ent.Account{
		ID:                 existing.ID,
		TenantID:           existing.TenantID,
		RealName:           existing.RealName,
		Username:           existing.Username,
		Avatar:             existing.Avatar,
		Email:              existing.Email,
		EmailVerified:      existing.EmailVerified,
		Mobile:             existing.Mobile,
		PhoneVerified:      existing.PhoneVerified,
		MustChangePassword: existing.MustChangePassword,
		Remark:             existing.Remark,
		Status:             existing.Status,
		Name:               existing.Name,
		IsSuper:            existing.IsSuper,
	}
	if channel == "email" {
		updateEntity.Email = target
		updateEntity.EmailVerified = true
	} else {
		updateEntity.Mobile = target
		updateEntity.PhoneVerified = true
	}

	if _, err := uc.account.UpdateAccount(ctx, updateEntity); err != nil {
		return nil, err
	}
	_ = uc.flowStore.DeleteContactVerifyCode(ctx, storeKey)

	RecordUserSecurityEvent(ctx, event.EventContactsUpdated, existing.ID, existing.TenantID, existing.Username, map[string]any{
		"fields":   []string{channel},
		"verified": true,
		"target":   maskAuditContact(target),
	})

	return uc.GetProfile(ctx, &emptypb.Empty{})
}

// UnlockAccount clears an account's lockout state within the current tenant scope.
func (uc *AccountUsecase) UnlockAccount(ctx context.Context, req *v1.UnlockAccountByAdminRequest) (*emptypb.Empty, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.GetId() <= 0 {
		return nil, errors.BadRequest("INVALID_ACCOUNT_ID", "无效的账号 ID")
	}
	account, err := uc.account.FindByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	if err := uc.account.UpdateLockedUntil(ctx, account.ID, nil); err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      account.TenantID,
		EventType:     "user.unlocked",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(account.ID),
		TargetName:    account.Username,
		Summary:       fmt.Sprintf("解锁账号 %s", account.Username),
	})
	return &emptypb.Empty{}, nil
}

// GetAccount retrieves an account by ID.
func (uc *AccountUsecase) GetAccount(ctx context.Context, req *v1.GetAccountRequest) (*v1.Account, error) {
	account, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return uc.attachAccountBindings(ctx, convertAccount(account)), nil
}

// UpdateAccount updates an existing account.
func (uc *AccountUsecase) UpdateAccount(ctx context.Context, req *v1.Account) (*v1.Account, error) {
	existing, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.IsSuper != existing.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_READONLY", "超级管理员身份不能通过账号接口修改")
	}
	if req.TenantId != existing.TenantID {
		return nil, errors.Forbidden("ACCOUNT_TENANT_READONLY", "账号不能通过更新接口变更租户")
	}
	if existing.IsSuper {
		// 资料页复用更新接口；仅允许本人维护，避免其他账号通过改绑邮箱等方式接管内置账号。
		claims, _ := authn.FromContext(ctx)
		if claims.SubjectType != authn.SubjectUser || claims.UserID != existing.ID {
			return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员的资料只能由本人修改")
		}
		if req.Status != 1 {
			return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员不能禁用")
		}
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.SubjectType == authn.SubjectUser && claims.UserID == existing.ID && int(req.Status) != AccountStatusActive {
		return nil, errors.Forbidden("ACCOUNT_SELF_DISABLE_FORBIDDEN", "不能禁用当前登录账号自身")
	}

	if err := uc.validatePrimaryGroupID(ctx, req.PrimaryGroupId); err != nil {
		return nil, err
	}
	var roleIDs []int64
	if req.RoleIds != nil {
		roleIDs, err = uc.validateRoleIDs(ctx, req.RoleIds)
		if err != nil {
			return nil, err
		}
	}
	var groupIDs []int64
	if req.GroupIds != nil {
		groupIDs, err = uc.validateGroupIDs(ctx, req.GroupIds)
		if err != nil {
			return nil, err
		}
	} else if uc.group != nil && req.PrimaryGroupId > 0 {
		existingGroupIDs, gErr := uc.group.GetAccountGroupIDs(ctx, existing.ID)
		if gErr != nil {
			return nil, gErr
		}
		groupIDs = existingGroupIDs
	}

	if existing.Status == AccountStatusPending && req.Status == AccountStatusActive {
		return nil, errors.BadRequest("PENDING_ACCOUNT_CANNOT_ACTIVATE_DIRECTLY", "未激活账号需通过激活邮件完成首次密码设置后激活")
	}

	emailVerified := existing.EmailVerified && req.Email != "" && req.Email == existing.Email
	phoneVerified := existing.PhoneVerified && req.Mobile != "" && req.Mobile == existing.Mobile

	accountUpdate := &ent.Account{
		ID:       req.Id,
		TenantID: existing.TenantID,
		RealName: req.RealName,
		Username: req.Username,
		// PasswordHash 不在此处设置，密码修改需通过专门接口
		Avatar:             req.Avatar,
		Email:              req.Email,
		EmailVerified:      emailVerified,
		Mobile:             req.Mobile,
		PhoneVerified:      phoneVerified,
		MustChangePassword: existing.MustChangePassword,
		Remark:             req.Remark,
		Status:             int(req.Status),
		Name:               req.Name,
		IsSuper:            existing.IsSuper,
	}

	updated, err := uc.account.UpdateAccount(ctx, accountUpdate)
	if err != nil {
		if isAccountUsernameConstraintError(err) {
			return nil, ErrAccountUsernameExists
		}
		return nil, err
	}
	if existing.Status != updated.Status && updated.Status != AccountStatusActive {
		uc.revokeAllUserSessions(ctx, updated.ID)
	}
	if req.RoleIds != nil {
		if err := uc.syncAccountRoles(ctx, updated.ID, roleIDs, true); err != nil {
			return nil, err
		}
	}
	if req.GroupIds != nil || req.PrimaryGroupId > 0 {
		if err := uc.syncAccountGroups(ctx, updated.TenantID, updated.ID, groupIDs, req.PrimaryGroupId); err != nil {
			return nil, err
		}
	}
	if existing.Email != updated.Email || existing.Mobile != updated.Mobile {
		var changedFields []string
		if existing.Email != updated.Email {
			changedFields = append(changedFields, "email")
		}
		if existing.Mobile != updated.Mobile {
			changedFields = append(changedFields, "mobile")
		}
		RecordUserSecurityEvent(ctx, event.EventContactsUpdated, updated.ID, updated.TenantID, updated.Username, map[string]any{
			"fields": changedFields,
			"email":  maskAuditContact(updated.Email),
			"mobile": maskAuditContact(updated.Mobile),
		})
	}
	eventType := "user.updated"
	if existing.Status != updated.Status {
		eventType = "user.status.changed"
	}
	targets := make([]AuditTarget, 0, len(roleIDs)+len(groupIDs))
	for _, gid := range groupIDs {
		targets = append(targets, auditTarget("group", gid, ""))
	}
	for _, rid := range roleIDs {
		targets = append(targets, auditTarget("role", rid, ""))
	}
	rep := map[string]any{
		"username":         updated.Username,
		"status_before":    existing.Status,
		"status_after":     updated.Status,
		"primary_group_id": req.PrimaryGroupId,
		"email":            maskAuditContact(updated.Email),
		"mobile":           maskAuditContact(updated.Mobile),
	}
	if req.RoleIds != nil {
		rep["role_ids"] = roleIDs
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:       updated.TenantID,
		EventType:      eventType,
		OperationType:  AdminOperationUpdate,
		ResourceType:   AdminResourceUser,
		TargetType:     "user",
		TargetID:       auditID(updated.ID),
		TargetName:     updated.Username,
		Targets:        targets,
		Summary:        fmt.Sprintf("更新账号 %s", updated.Username),
		Representation: rep,
	})
	return uc.attachAccountBindings(ctx, convertAccount(updated)), nil
}

func isAccountUsernameConstraintError(err error) bool {
	return ent.IsConstraintError(err) && strings.Contains(err.Error(), "account_username_key")
}

// DeleteAccount deletes an account by ID.
func (uc *AccountUsecase) DeleteAccount(ctx context.Context, req *v1.DeleteAccountRequest) (*emptypb.Empty, error) {
	existing, err := uc.account.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	// 必须在清理角色和岗位关系之前拒绝删除，保证失败请求不损坏内置账号。
	if existing.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "内置超级管理员不能删除")
	}
	if claims, ok := authn.FromContext(ctx); ok && claims.SubjectType == authn.SubjectUser && claims.UserID == existing.ID {
		return nil, errors.Forbidden("ACCOUNT_SELF_DELETE_FORBIDDEN", "不能删除当前登录账号自身")
	}
	uc.revokeAllUserSessions(ctx, existing.ID)
	// OpenFGA cleanup first (idempotent, can retry)
	if err := uc.authz.DeleteUserPolicies(ctx, req.Id); err != nil {
		return nil, fmt.Errorf("clean openfga tuples for user %d: %w", req.Id, err)
	}
	// DB delete second (if fails, OpenFGA is already clean — log but return error)
	if uc.group != nil {
		if err := uc.group.RemoveAccountFromAllGroups(ctx, existing.TenantID, req.Id); err != nil {
			slog.Warn(fmt.Sprintf("Failed to clean account groups for user %d: %v", req.Id, err))
		}
	}
	if uc.webauthn != nil {
		if err := uc.webauthn.DeleteCredentialsByUser(ctx, req.Id); err != nil {
			slog.Warn(fmt.Sprintf("Failed to clean webauthn credentials for user %d: %v", req.Id, err))
		}
	}
	if err := uc.account.DeleteAccount(ctx, req.Id); err != nil {
		slog.Error(fmt.Sprintf("openfga cleaned but DB delete failed for user %d: %v", req.Id, err))
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      existing.TenantID,
		EventType:     "user.deleted",
		OperationType: AdminOperationDelete,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(existing.ID),
		TargetName:    existing.Username,
		Summary:       fmt.Sprintf("删除账号 %s", existing.Username),
		Representation: map[string]any{
			"username": existing.Username,
		},
	})
	return &emptypb.Empty{}, nil
}

// ListAccounts lists accounts with filtering, ordering, and pagination.
func (uc *AccountUsecase) ListAccounts(ctx context.Context, req *v1.ListAccountsRequest) (*v1.ListAccountsResponse, error) {
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("username", filtering.TypeString),
		filtering.DeclareIdent("email", filtering.TypeString),
		filtering.DeclareIdent("mobile", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("role_id", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListPage(req.Page),
		ListPageSize(req.PageSize),
	}
	if req.GroupId > 0 && uc.group != nil {
		tenantID := middleware.GetTenantIDFromContext(ctx)
		allGroups, gErr := uc.group.ListAllGroups(ctx, tenantID)
		if gErr != nil {
			return nil, gErr
		}
		targetGroupIDs := CollectDescendantGroupIDs(allGroups, req.GroupId)
		memberIDs, mErr := uc.group.ListMemberIDsByGroupIDs(ctx, tenantID, targetGroupIDs)
		if mErr != nil {
			return nil, mErr
		}
		if len(memberIDs) == 0 {
			return &v1.ListAccountsResponse{
				Items: []*v1.Account{},
				Total: 0,
			}, nil
		}
		opts = append(opts, ListAccountIDs(memberIDs))
	}

	accounts, total, err := uc.account.ListAccounts(ctx, opts...)
	if err != nil {
		return nil, err
	}

	var groupMap map[int64][]int64
	var primaryGroupMap map[int64]int64
	if uc.group != nil && len(accounts) > 0 {
		ids := make([]int64, 0, len(accounts))
		for _, a := range accounts {
			ids = append(ids, a.ID)
		}
		if gm, gmErr := uc.group.GetAccountGroupIDsMap(ctx, ids); gmErr == nil {
			groupMap = gm
		}
		if pgm, pgmErr := uc.group.GetAccountPrimaryGroupMap(ctx, ids); pgmErr == nil {
			primaryGroupMap = pgm
		}
	}

	items := make([]*v1.Account, 0, len(accounts))
	for _, account := range accounts {
		item := convertAccount(account)
		if groupMap != nil {
			item.GroupIds = groupMap[account.ID]
		}
		if primaryGroupMap != nil {
			item.PrimaryGroupId = primaryGroupMap[account.ID]
		}
		items = append(items, item)
	}

	return &v1.ListAccountsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// ListContacts 返回当前租户启用状态的联系人公开信息，避免普通用户发起聊天时依赖管理端 account/list 权限。
func (uc *AccountUsecase) ListContacts(ctx context.Context, req *v1.ListContactsRequest) (*v1.ListContactsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}

	page := req.GetPage()
	if page <= 0 {
		page = 1
	}
	pageSize := req.GetPageSize()
	if pageSize <= 0 {
		pageSize = 200
	}
	if pageSize > 500 {
		pageSize = 500
	}

	accounts, total, err := uc.account.ListAccounts(ctx,
		ListPage(page),
		ListPageSize(pageSize),
	)
	if err != nil {
		return nil, err
	}

	kw := strings.ToLower(strings.TrimSpace(req.GetKeyword()))
	items := make([]*v1.Contact, 0, len(accounts))
	for _, acc := range accounts {
		if acc.Status != 1 {
			continue
		}
		if kw != "" &&
			!strings.Contains(strings.ToLower(acc.Username), kw) &&
			!strings.Contains(strings.ToLower(acc.Name), kw) &&
			!strings.Contains(strings.ToLower(acc.RealName), kw) {
			continue
		}
		items = append(items, &v1.Contact{
			Id:       acc.ID,
			Username: acc.Username,
			Name:     acc.Name,
			RealName: acc.RealName,
			Avatar:   acc.Avatar,
		})
	}
	if kw != "" {
		total = len(items)
	}
	return &v1.ListContactsResponse{
		Items: items,
		Total: int32(total),
	}, nil
}

// AssignRoles assigns roles to an account using diff-sync mode.
func (uc *AccountUsecase) AssignRoles(ctx context.Context, req *v1.AssignRolesRequest) (*emptypb.Empty, error) {
	acct, err := uc.account.FindByID(ctx, req.AccountId)
	if err != nil {
		return nil, err
	}

	if err := uc.syncAccountRoles(ctx, req.AccountId, req.RoleIds, true); err != nil {
		return nil, err
	}
	targets := make([]AuditTarget, 0, len(req.RoleIds))
	for _, rid := range req.RoleIds {
		targets = append(targets, auditTarget("role", rid, ""))
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      acct.TenantID,
		EventType:     "user.role.updated",
		OperationType: AdminOperationUpdate,
		ResourceType:  AdminResourceUserRoleMapping,
		TargetType:    "user",
		TargetID:      auditID(acct.ID),
		TargetName:    acct.Username,
		Targets:       targets,
		Summary:       fmt.Sprintf("更新账号 %s 的角色分配", acct.Username),
		Representation: map[string]any{
			"role_ids": req.RoleIds,
		},
	})
	return &emptypb.Empty{}, nil
}

// GetAccountRoles retrieves roles assigned to an account.
func (uc *AccountUsecase) GetAccountRoles(ctx context.Context, req *v1.GetAccountRolesRequest) (*v1.ListRolesResponse, error) {
	// Verify account exists
	if _, err := uc.account.FindByID(ctx, req.AccountId); err != nil {
		return nil, err
	}

	// Get roles from authz engine
	roleIDs, err := uc.authz.GetUserRoles(ctx, req.AccountId)
	if err != nil {
		return nil, err
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Role, 0, len(roles))
	for _, role := range roles {
		items = append(items, ConvertRole(role))
	}

	return &v1.ListRolesResponse{Items: items}, nil
}

// GetAccess returns the access information for the current account.
func (uc *AccountUsecase) GetAccess(ctx context.Context, req *emptypb.Empty) (*v1.AccountAccess, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	current, err := uc.account.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	if actor.IsSuper && current.IsSuper {
		return uc.getSuperAccess(ctx)
	}

	roleIDs, err := uc.authz.GetUserEffectiveRoles(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	roles, err := uc.role.FindByIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}

	roleSummaries := make([]*v1.RoleSummary, 0, len(roles))
	for _, role := range roles {
		roleSummaries = append(roleSummaries, &v1.RoleSummary{
			Id:   role.ID,
			Name: role.Name,
			Code: role.Key,
		})
	}

	actions, err := uc.authz.GetUserActions(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}

	permissions, err := uc.permission.FindByCodes(ctx, actions)
	if err != nil {
		return nil, err
	}
	return &v1.AccountAccess{
		Permissions: enabledPermissionCodes(permissions),
		Roles:       roleSummaries,
	}, nil
}

func (uc *AccountUsecase) getSuperAccess(ctx context.Context) (*v1.AccountAccess, error) {
	permissions, err := uc.listEnabledPermissionValues(ctx)
	if err != nil {
		return nil, err
	}

	return &v1.AccountAccess{
		Permissions: permissions,
		Roles:       []*v1.RoleSummary{{Id: 0, Name: "Super User", Code: "super"}},
	}, nil
}

func (uc *AccountUsecase) listEnabledPermissionValues(ctx context.Context) ([]string, error) {
	perms, err := uc.permission.ListPermissions(ctx, ListPageSize(0))
	if err != nil {
		return nil, err
	}
	return enabledPermissionCodes(perms), nil
}

func enabledPermissionCodes(perms []*ent.Permission) []string {
	values := make([]string, 0, len(perms))
	for _, perm := range perms {
		if perm.Status == PermissionStatusEnabled {
			values = append(values, perm.Code)
		}
	}
	return values
}

// GetUserActions retrieves the action permissions for a user.
func (uc *AccountUsecase) GetUserActions(ctx context.Context, userID int64) ([]string, error) {
	return uc.authz.GetUserActions(ctx, userID)
}

// ChangePassword changes a user's password with history and complexity validation.
// It checks the effective tenant history window to prevent reuse.
func (uc *AccountUsecase) ChangePasswordFromProto(ctx context.Context, req *v1.ChangePasswordRequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	if userID == 0 {
		return nil, authn.ErrUnauthorized
	}
	if err := uc.ChangePassword(ctx, userID, req.GetOldPassword(), req.GetNewPassword()); err != nil {
		return nil, err
	}
	return &emptypb.Empty{}, nil
}

func (uc *AccountUsecase) ChangePassword(ctx context.Context, userID int64, oldPassword, newPassword string) error {
	// 1. Get account
	acct, err := uc.account.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	// 2. Verify old password
	if !uc.VerifyPassword(oldPassword, acct.PasswordHash) {
		return errors.BadRequest("INVALID_OLD_PASSWORD", "旧密码错误")
	}
	if err := uc.applyNewPassword(ctx, acct, newPassword); err != nil {
		return err
	}
	uc.revokeAllUserSessions(ctx, acct.ID)
	RecordUserSecurityEvent(ctx, event.EventPasswordChanged, acct.ID, acct.TenantID, acct.Username, nil)
	return nil
}

func (uc *AccountUsecase) revokeAllUserSessions(ctx context.Context, userID int64) {
	if uc.revocations != nil {
		_ = uc.revocations.RevokeUser(ctx, userID)
	}
	if uc.sessionRepo != nil {
		_ = uc.sessionRepo.RevokeAllByUser(ctx, userID)
	}
}

// ResetPasswordByID 通过账号 ID 重置密码，统一执行租户密码复杂度与历史密码策略校验。
func (uc *AccountUsecase) ResetPasswordByID(ctx context.Context, userID int64, newPassword string) error {
	acct, err := uc.account.FindByID(ctx, userID)
	if err != nil {
		return err
	}
	return uc.applyNewPassword(ctx, acct, newPassword)
}

func (uc *AccountUsecase) applyNewPassword(ctx context.Context, acct *ent.Account, newPassword string) error {
	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil {
		return err
	}

	// 校验不能与当前密码或历史密码重复
	if acct.PasswordHash != "" && uc.VerifyPassword(newPassword, acct.PasswordHash) {
		return errors.BadRequest("PASSWORD_REUSE", "新密码不能与当前密码相同")
	}
	historyToCheck := acct.PasswordHistory
	if len(historyToCheck) > policy.HistoryCount {
		historyToCheck = historyToCheck[:policy.HistoryCount]
	}
	for _, historicalHash := range historyToCheck {
		if uc.VerifyPassword(newPassword, historicalHash) {
			return errors.BadRequest("PASSWORD_REUSE", "新密码与近期使用过的密码相同")
		}
	}

	// 校验密码复杂度
	if err := validatePasswordComplexity(newPassword, policy); err != nil {
		return err
	}

	newHash, err := uc.HashPassword(newPassword)
	if err != nil {
		return errors.InternalServer("HASH_FAILED", "密码加密失败")
	}

	var history []string
	if acct.PasswordHash != "" {
		history = append([]string{acct.PasswordHash}, acct.PasswordHistory...)
	} else {
		history = append([]string(nil), acct.PasswordHistory...)
	}
	if len(history) > policy.HistoryCount {
		history = history[:policy.HistoryCount]
	}

	return uc.account.UpdatePassword(ctx, acct.ID, newHash, history, time.Now())
}

func (uc *AccountUsecase) issueAndSendInvite(ctx context.Context, acct *ent.Account) error {
	if uc.messageSender == nil || uc.flowStore == nil {
		return errors.New(412, "MESSAGE_SERVICE_NOT_CONFIGURED", "邮件服务未配置，无法发送邀请激活链接")
	}
	if acct == nil || strings.TrimSpace(acct.Email) == "" {
		return errors.BadRequest("INVITE_EMAIL_REQUIRED", "账号未设置有效邮箱，无法发送激活链接")
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return errors.InternalServer("INVITE_TOKEN_FAILED", "生成邀请令牌失败")
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(inviteTokenTTL)

	payload, err := json.Marshal(InviteTokenPayload{
		AccountID: acct.ID,
		TenantID:  acct.TenantID,
		Email:     acct.Email,
		Username:  acct.Username,
		RealName:  acct.RealName,
		ExpiresAt: expiresAt.Unix(),
	})
	if err != nil {
		return errors.InternalServer("INVITE_PAYLOAD_FAILED", "邀请状态编码失败")
	}
	if err := uc.flowStore.SaveInviteToken(ctx, token, payload, inviteTokenTTL); err != nil {
		return errors.InternalServer("INVITE_STORE_FAILED", "保存邀请状态失败")
	}

	baseURL := "http://localhost:8002"
	if uc.authConf != nil {
		if trimmed := strings.TrimRight(strings.TrimSpace(uc.authConf.ConsoleURL), "/"); trimmed != "" {
			baseURL = trimmed
		}
	}
	q := url.Values{}
	q.Set("token", token)
	activateURL := fmt.Sprintf("%s/auth/activate?%s", baseURL, q.Encode())

	content := fmt.Sprintf("您好，管理员已为您创建账号（%s）。\n请点击以下链接设置登录密码并完成账号激活（24小时内有效）：\n%s", acct.Username, activateURL)
	if sendErr := uc.messageSender.SendEmail(ctx, acct.TenantID, acct.Email, "邀请激活您的账号", content); sendErr != nil {
		_ = uc.flowStore.DeleteInviteToken(ctx, token)
		return errors.New(412, "INVITE_EMAIL_SEND_FAILED", "激活邮件发送失败，请检查邮件服务配置")
	}
	return nil
}

// ResetAccountPassword 管理员在当前租户作用域内重置成员密码，可选强制成员下次登录修改密码，并吊销其现有会话。
func (uc *AccountUsecase) ResetAccountPassword(ctx context.Context, req *v1.ResetAccountPasswordRequest) (*emptypb.Empty, error) {
	actor, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.GetAccountId() <= 0 {
		return nil, errors.BadRequest("INVALID_ACCOUNT_ID", "无效的账号 ID")
	}
	if req.GetNewPassword() == "" {
		return nil, errors.BadRequest("PASSWORD_REQUIRED", "新密码不能为空")
	}

	acct, err := uc.account.FindByID(ctx, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	if acct.IsSuper && !actor.IsSuper {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "无权重置超级管理员密码")
	}
	if acct.Status == AccountStatusPending {
		return nil, errors.BadRequest("ACCOUNT_PENDING_ACTIVATION", "未激活账号请使用重发邀请邮件")
	}

	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil {
		return nil, err
	}
	if err := validatePasswordComplexity(req.GetNewPassword(), policy); err != nil {
		return nil, err
	}

	newHash, err := uc.HashPassword(req.GetNewPassword())
	if err != nil {
		return nil, errors.InternalServer("HASH_FAILED", "密码加密失败")
	}
	history := append([]string(nil), acct.PasswordHistory...)
	if acct.PasswordHash != "" {
		history = append([]string{acct.PasswordHash}, history...)
	}
	if len(history) > policy.HistoryCount {
		history = history[:policy.HistoryCount]
	}

	if err := uc.account.AdminResetPassword(ctx, acct.ID, newHash, history, time.Now(), req.GetMustChangePassword()); err != nil {
		return nil, err
	}
	uc.revokeAllUserSessions(ctx, acct.ID)

	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      acct.TenantID,
		EventType:     "user.password_reset",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(acct.ID),
		TargetName:    acct.Username,
		Summary:       fmt.Sprintf("管理员重置账号 %s 密码", acct.Username),
		Representation: map[string]any{
			"must_change_password": req.GetMustChangePassword(),
		},
	})
	return &emptypb.Empty{}, nil
}

// ResetAccountMFA 管理员强制重置指定账号的 MFA/2FA（清空 TOTP 与恢复码，并吊销全部现有会话）。
func (uc *AccountUsecase) ResetAccountMFA(ctx context.Context, req *v1.ResetAccountMFARequest) (*emptypb.Empty, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.GetAccountId() <= 0 {
		return nil, errors.BadRequest("INVALID_ACCOUNT_ID", "无效的账号 ID")
	}
	acct, err := uc.account.FindByID(ctx, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	if acct.IsSuper && (!claims.IsSuper || claims.UserID != acct.ID) {
		return nil, errors.Forbidden("ACCOUNT_SUPERUSER_PROTECTED", "仅内置超级管理员本人可重置自身两步验证")
	}
	if uc.twoFactor == nil {
		return nil, errors.InternalServer("MFA_SERVICE_UNAVAILABLE", "MFA 服务未初始化")
	}
	if err := uc.twoFactor.Disable2FA(ctx, acct.ID); err != nil {
		return nil, err
	}
	uc.revokeAllUserSessions(ctx, acct.ID)

	RecordUserSecurityEvent(ctx, event.EventMFADisabled, acct.ID, acct.TenantID, acct.Username, map[string]any{
		"operator_user_id": claims.UserID,
		"source":           "admin_reset",
	})
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      acct.TenantID,
		EventType:     "user.mfa_reset",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(acct.ID),
		TargetName:    acct.Username,
		Summary:       fmt.Sprintf("管理员重置账号 %s 的两步验证 (MFA)", acct.Username),
	})
	return &emptypb.Empty{}, nil
}

// ResendAccountInvite 为仍处于未激活状态的账号重新签发 24 小时有效的邀请激活链接并发送邮件。
func (uc *AccountUsecase) ResendAccountInvite(ctx context.Context, req *v1.ResendAccountInviteRequest) (*emptypb.Empty, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if req.GetAccountId() <= 0 {
		return nil, errors.BadRequest("INVALID_ACCOUNT_ID", "无效的账号 ID")
	}
	acct, err := uc.account.FindByID(ctx, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	if acct.Status != AccountStatusPending {
		return nil, errors.BadRequest("ACCOUNT_ALREADY_ACTIVE", "该账号已激活或非待激活状态，无需重发邀请")
	}
	if err := uc.issueAndSendInvite(ctx, acct); err != nil {
		return nil, err
	}
	RecordAdminEvent(ctx, AdminEventRecord{
		TenantID:      acct.TenantID,
		EventType:     "user.invite_resent",
		OperationType: AdminOperationAction,
		ResourceType:  AdminResourceUser,
		TargetType:    "user",
		TargetID:      auditID(acct.ID),
		TargetName:    acct.Username,
		Summary:       fmt.Sprintf("重发激活邮件至 %s", acct.Username),
		Representation: map[string]any{
			"email": maskAuditContact(acct.Email),
		},
	})
	return &emptypb.Empty{}, nil
}

// CompleteForcedPasswordChange 在登录强制改密阶段更新用户密码并清除 must_change_password 标记。
func (uc *AccountUsecase) CompleteForcedPasswordChange(ctx context.Context, userID int64, newPassword string) error {
	if err := uc.ResetPasswordByID(ctx, userID, newPassword); err != nil {
		return err
	}
	if acct, err := uc.account.FindByID(ctx, userID); err == nil && acct != nil {
		RecordUserSecurityEvent(ctx, event.EventPasswordChanged, acct.ID, acct.TenantID, acct.Username, map[string]any{
			"source": "forced_first_login",
		})
	}
	return nil
}

// ActivatePendingAccount 完成待激活账号的首次密码设置并将账号置为启用。
func (uc *AccountUsecase) ActivatePendingAccount(ctx context.Context, userID, tenantID int64, newPassword string) (*ent.Account, error) {
	scopedCtx := middleware.WithTenantID(ctx, tenantID)
	acct, err := uc.account.FindByID(scopedCtx, userID)
	if err != nil {
		return nil, err
	}
	if acct.Status != AccountStatusPending {
		return nil, errors.BadRequest("ACCOUNT_ALREADY_ACTIVE", "该账号已激活，请直接登录")
	}
	policy, err := uc.passwordPolicy(scopedCtx, tenantID)
	if err != nil {
		return nil, err
	}
	if err := validatePasswordComplexity(newPassword, policy); err != nil {
		return nil, err
	}
	newHash, err := uc.HashPassword(newPassword)
	if err != nil {
		return nil, errors.InternalServer("HASH_FAILED", "密码加密失败")
	}
	now := time.Now()
	if err := uc.account.ActivatePendingAccount(scopedCtx, acct.ID, tenantID, newHash, now); err != nil {
		return nil, err
	}
	updated, err := uc.account.FindByID(scopedCtx, userID)
	if err != nil {
		return nil, err
	}
	RecordUserSecurityEvent(scopedCtx, "user.activated", updated.ID, updated.TenantID, updated.Username, map[string]any{
		"email": maskAuditContact(updated.Email),
	})
	return updated, nil
}

var selfRegisterUsernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)

// CreateSelfRegisteredAccount 创建自助注册账号，按租户策略校验密码复杂度并分配默认角色与用户组。
func (uc *AccountUsecase) CreateSelfRegisteredAccount(ctx context.Context, tenantID int64, input SelfRegisterInput) (*ent.Account, error) {
	scopedCtx := middleware.WithTenantID(ctx, tenantID)
	policy, err := uc.passwordPolicy(scopedCtx, tenantID)
	if err != nil {
		return nil, err
	}
	if err := validatePasswordComplexity(input.Password, policy); err != nil {
		return nil, err
	}
	hashedPassword, err := uc.HashPassword(input.Password)
	if err != nil {
		return nil, errors.InternalServer("ACCOUNT", "密码加密失败")
	}

	var email, mobile string
	switch input.IdentityType {
	case "email":
		_, normalizedEmail, _, emailErr := normalizeContactTarget("email", input.Identity)
		if emailErr != nil {
			return nil, emailErr
		}
		email = normalizedEmail
		if existing, findErr := uc.account.FindByEmail(scopedCtx, email); findErr == nil && existing != nil {
			return nil, errors.Conflict("ACCOUNT_ALREADY_EXISTS", "该邮箱已注册，请直接登录")
		}
	case "mobile":
		_, normalizedMobile, _, mobileErr := normalizeContactTarget("sms", input.Identity)
		if mobileErr != nil {
			return nil, mobileErr
		}
		mobile = normalizedMobile
		if existing, findErr := uc.account.FindByMobile(scopedCtx, mobile); findErr == nil && existing != nil {
			return nil, errors.Conflict("ACCOUNT_ALREADY_EXISTS", "该手机号已注册，请直接登录")
		}
	default:
		return nil, errors.BadRequest("INVALID_IDENTITY", "请使用邮箱或手机号进行注册")
	}

	username := strings.TrimSpace(input.Username)
	if username != "" {
		if !selfRegisterUsernameRegex.MatchString(username) {
			return nil, errors.BadRequest("INVALID_USERNAME", "用户名需为 3~32 位字母、数字或 . _ - 字符")
		}
		if existing, findErr := uc.account.FindByName(scopedCtx, username); findErr == nil && existing != nil {
			return nil, ErrAccountUsernameExists
		}
	} else {
		username, err = uc.generateUniqueUsername(scopedCtx, input.IdentityType, email, mobile)
		if err != nil {
			return nil, err
		}
	}

	roleIDs, err := uc.validateRoleIDs(scopedCtx, input.RoleIDs)
	if err != nil {
		return nil, err
	}
	groupIDs, err := uc.validateGroupIDs(scopedCtx, input.GroupIDs)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	realName := strings.TrimSpace(input.RealName)
	if realName == "" {
		realName = username
	}
	created, err := uc.account.CreateAccount(scopedCtx, &ent.Account{
		TenantID:           tenantID,
		RealName:           realName,
		Username:           username,
		PasswordHash:       hashedPassword,
		PasswordChangedAt:  &now,
		MustChangePassword: false,
		Email:              email,
		EmailVerified:      input.EmailVerified,
		Mobile:             mobile,
		PhoneVerified:      input.PhoneVerified,
		Status:             AccountStatusActive,
		Name:               realName,
	})
	if err != nil {
		if isAccountUsernameConstraintError(err) {
			return nil, ErrAccountUsernameExists
		}
		return nil, err
	}

	if err := uc.authz.SyncTenantMember(scopedCtx, created.TenantID, created.ID, false); err != nil {
		uc.rollbackCreatedAccount(scopedCtx, created.ID)
		return nil, err
	}
	if len(roleIDs) > 0 {
		if err := uc.syncAccountRoles(scopedCtx, created.ID, roleIDs, false); err != nil {
			uc.rollbackCreatedAccount(scopedCtx, created.ID)
			return nil, err
		}
	}
	if len(groupIDs) > 0 {
		if err := uc.syncAccountGroups(scopedCtx, created.TenantID, created.ID, groupIDs, groupIDs[0]); err != nil {
			uc.rollbackCreatedAccount(scopedCtx, created.ID)
			return nil, err
		}
	}
	return created, nil
}

func (uc *AccountUsecase) generateUniqueUsername(ctx context.Context, idType, email, mobile string) (string, error) {
	prefix := "u"
	if idType == "email" {
		if local, _, ok := strings.Cut(email, "@"); ok {
			cleaned := regexp.MustCompile(`[^a-zA-Z0-9_.-]`).ReplaceAllString(local, "")
			if len(cleaned) >= 3 {
				if len(cleaned) > 18 {
					cleaned = cleaned[:18]
				}
				prefix = cleaned
			}
		}
	} else if idType == "mobile" && len(mobile) >= 4 {
		prefix = "m" + mobile[len(mobile)-4:]
	}
	for range 6 {
		buf := make([]byte, 3)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		candidate := fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(buf))
		if existing, err := uc.account.FindByName(ctx, candidate); err != nil || existing == nil {
			return candidate, nil
		}
	}
	return "", errors.InternalServer("USERNAME_GENERATION_FAILED", "生成默认用户名失败，请手动输入用户名")
}

// GetPasswordPolicyStatus returns the effective policy and current account password age.
func (uc *AccountUsecase) GetPasswordPolicyStatus(ctx context.Context, _ *emptypb.Empty) (*v1.PasswordPolicyStatus, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	userID := claims.UserID
	if userID == 0 {
		return nil, authn.ErrUnauthorized
	}
	acct, err := uc.account.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	policy, err := uc.passwordPolicy(ctx, acct.TenantID)
	if err != nil {
		return nil, err
	}

	changedAt := acct.CreatedAt
	if acct.PasswordChangedAt != nil {
		changedAt = *acct.PasswordChangedAt
	}
	status := &v1.PasswordPolicyStatus{
		ChangedAt:      timestamppb.New(changedAt),
		MinLength:      int32(policy.MinLength),
		RequireSpecial: policy.RequireSpecial,
		HistoryCount:   int32(policy.HistoryCount),
		MaxAgeDays:     int32(policy.MaxAgeDays),
		ReminderDays:   int32(policy.ReminderDays),
	}
	if policy.MaxAgeDays == 0 {
		return status, nil
	}

	expiresAt := changedAt.AddDate(0, 0, policy.MaxAgeDays)
	status.ExpiresAt = timestamppb.New(expiresAt)
	remaining := time.Until(expiresAt)
	if remaining <= 0 {
		status.Expired = true
		return status, nil
	}
	status.DaysRemaining = int32((remaining + 24*time.Hour - 1) / (24 * time.Hour))
	status.ExpiringSoon = status.DaysRemaining <= int32(policy.ReminderDays)
	return status, nil
}

// validatePasswordComplexity checks password meets the effective tenant requirements.
func validatePasswordComplexity(password string, policy passwordPolicy) error {
	if utf8.RuneCountInString(password) < policy.MinLength {
		return errors.BadRequest("PASSWORD_TOO_SHORT", fmt.Sprintf("密码长度至少%d位", policy.MinLength))
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, c := range password {
		switch {
		case unicode.IsUpper(c):
			hasUpper = true
		case unicode.IsLower(c):
			hasLower = true
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsPunct(c) || unicode.IsSymbol(c):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return errors.BadRequest("PASSWORD_NO_UPPER", "密码需包含大写字母")
	}
	if !hasLower {
		return errors.BadRequest("PASSWORD_NO_LOWER", "密码需包含小写字母")
	}
	if !hasDigit {
		return errors.BadRequest("PASSWORD_NO_DIGIT", "密码需包含数字")
	}
	if policy.RequireSpecial && !hasSpecial {
		return errors.BadRequest("PASSWORD_NO_SPECIAL", "密码需包含特殊字符")
	}
	return nil
}
