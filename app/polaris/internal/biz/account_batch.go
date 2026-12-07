package biz

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/polaris/v1"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const maxBatchImportRows = 500

// BatchImportAccounts 批量导入租户账号，返回成功数、跳过数与逐行错误明细。
func (uc *AccountUsecase) BatchImportAccounts(ctx context.Context, req *v1.BatchImportAccountsRequest) (*v1.BatchImportAccountsResponse, error) {
	rows := req.GetRows()
	if len(rows) == 0 {
		return nil, errors.BadRequest("INVALID_ARGUMENT", "导入数据不能为空")
	}
	if len(rows) > maxBatchImportRows {
		return nil, errors.BadRequest("INVALID_ARGUMENT", fmt.Sprintf("单次最多导入 %d 条账号记录", maxBatchImportRows))
	}

	resp := &v1.BatchImportAccountsResponse{}
	tenantID := middleware.GetTenantIDFromContext(ctx)

	for idx, row := range rows {
		rowNum := int32(idx + 1)
		username := strings.TrimSpace(row.GetUsername())
		if username == "" {
			resp.Errors = append(resp.Errors, &v1.BatchImportAccountError{
				RowIndex: rowNum,
				Message:  "用户名不能为空",
			})
			continue
		}

		// 检查用户名是否已存在
		if existing, err := uc.account.FindByName(ctx, username); err == nil && existing != nil {
			if req.GetSkipExisting() {
				resp.SkippedCount++
				continue
			}
			resp.Errors = append(resp.Errors, &v1.BatchImportAccountError{
				RowIndex: rowNum,
				Username: username,
				Message:  "用户名已存在",
			})
			continue
		}

		password := strings.TrimSpace(row.GetPassword())
		if password == "" {
			buf := make([]byte, 12)
			if _, err := rand.Read(buf); err != nil {
				resp.Errors = append(resp.Errors, &v1.BatchImportAccountError{
					RowIndex: rowNum,
					Username: username,
					Message:  "生成初始密码失败",
				})
				continue
			}
			password = "Cp!" + base64.RawURLEncoding.EncodeToString(buf)
		}

		created, err := uc.CreateAccount(ctx, &v1.CreateAccountRequest{
			Username: username,
			RealName: strings.TrimSpace(row.GetRealName()),
			Email:    strings.TrimSpace(row.GetEmail()),
			Mobile:   strings.TrimSpace(row.GetMobile()),
			Password: password,
			RoleIds:  row.GetRoleIds(),
		})
		if err != nil {
			resp.Errors = append(resp.Errors, &v1.BatchImportAccountError{
				RowIndex: rowNum,
				Username: username,
				Message:  err.Error(),
			})
			continue
		}

		if row.GetGroupId() > 0 && uc.group != nil && tenantID > 0 {
			_, _ = uc.group.AddMembers(ctx, tenantID, row.GetGroupId(), []int64{created.GetId()})
		}
		resp.CreatedCount++
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "account.batch_import",
		OperationType: "CREATE",
		ResourceType:  "account",
		TargetType:    "tenant",
		TargetID:      fmt.Sprintf("%d", tenantID),
		Representation: map[string]any{
			"total_rows":    len(rows),
			"created_count": resp.CreatedCount,
			"skipped_count": resp.SkippedCount,
			"error_count":   len(resp.Errors),
		},
	})
	return resp, nil
}

// ExportAccounts 导出当前租户账号为 UTF-8 BOM CSV（不含敏感密码字段，防公式注入）。
func (uc *AccountUsecase) ExportAccounts(ctx context.Context, req *v1.ExportAccountsRequest) (*v1.ExportAccountsResponse, error) {
	listResp, err := uc.ListAccounts(ctx, &v1.ListAccountsRequest{
		PageSize: 5000,
	})
	if err != nil {
		return nil, err
	}

	keyword := strings.ToLower(strings.TrimSpace(req.GetKeyword()))
	statusFilter := req.GetStatus()

	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM，兼容 Excel 直接打开中文
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"username", "real_name", "email", "mobile", "status", "created_at"})

	count := int32(0)
	for _, acc := range listResp.GetItems() {
		if statusFilter > 0 && acc.GetStatus() != statusFilter {
			continue
		}
		if keyword != "" {
			if !strings.Contains(strings.ToLower(acc.GetUsername()), keyword) &&
				!strings.Contains(strings.ToLower(acc.GetRealName()), keyword) &&
				!strings.Contains(strings.ToLower(acc.GetEmail()), keyword) &&
				!strings.Contains(strings.ToLower(acc.GetMobile()), keyword) {
				continue
			}
		}
		statusLabel := "active"
		switch acc.GetStatus() {
		case 2:
			statusLabel = "disabled"
		case 3:
			statusLabel = "pending"
		}
		createdAt := ""
		if acc.GetCreatedAt() != nil {
			createdAt = acc.GetCreatedAt().AsTime().Format(time.RFC3339)
		}
		_ = w.Write([]string{
			sanitizeCSVCell(acc.GetUsername()),
			sanitizeCSVCell(acc.GetRealName()),
			sanitizeCSVCell(acc.GetEmail()),
			sanitizeCSVCell(acc.GetMobile()),
			statusLabel,
			createdAt,
		})
		count++
	}
	w.Flush()

	return &v1.ExportAccountsResponse{
		Filename:    fmt.Sprintf("accounts-%s.csv", time.Now().Format("20060102-150405")),
		ContentType: "text/csv; charset=utf-8",
		CsvContent:  buf.String(),
		Total:       count,
	}, nil
}

func sanitizeCSVCell(v string) string {
	if v == "" {
		return ""
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}

const defaultDeletionCooldownDays = 7

// RequestAccountDeletion 申请自助注销当前账号（进入 7 天冷静期，期间可随时撤销）。
func (uc *AccountUsecase) RequestAccountDeletion(ctx context.Context, req *v1.RequestAccountDeletionRequest) (*v1.RequestAccountDeletionResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	acc, err := uc.account.FindByID(middleware.SkipTenantScope(ctx), claims.UserID)
	if err != nil || acc == nil {
		return nil, ErrAccountNotFound
	}
	if acc.IsSuper {
		return nil, errors.Forbidden("CANNOT_DELETE_SUPER", "平台超级管理员账号不可自助注销")
	}
	pwd := strings.TrimSpace(req.GetPassword())
	if pwd == "" {
		return nil, errors.BadRequest("PASSWORD_REQUIRED", "申请注销账号必须校验当前密码")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte(pwd)); err != nil {
		return nil, errors.BadRequest("INVALID_PASSWORD", "当前密码校验失败")
	}

	scheduledAt := time.Now().AddDate(0, 0, defaultDeletionCooldownDays)
	if err := uc.account.UpdateDeletionScheduledAt(middleware.SkipTenantScope(ctx), acc.ID, &scheduledAt); err != nil {
		return nil, err
	}

	RecordAdminEvent(ctx, AdminEventRecord{
		EventType:     "account.deletion.requested",
		OperationType: "UPDATE",
		ResourceType:  "account",
		TargetType:    "account",
		TargetID:      fmt.Sprintf("%d", acc.ID),
		TargetName:    acc.Username,
		Representation: map[string]any{
			"reason":       strings.TrimSpace(req.GetReason()),
			"scheduled_at": scheduledAt.Format(time.RFC3339),
		},
	})

	return &v1.RequestAccountDeletionResponse{
		DeletionScheduledAt: timestamppb.New(scheduledAt),
		CooldownDays:        defaultDeletionCooldownDays,
	}, nil
}

// CancelAccountDeletion 撤销尚在冷静期内的自助注销申请。
func (uc *AccountUsecase) CancelAccountDeletion(ctx context.Context) error {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return authn.ErrUnauthorized
	}
	return uc.account.UpdateDeletionScheduledAt(middleware.SkipTenantScope(ctx), claims.UserID, nil)
}

// ExportMyData 导出当前登录用户的个人基础数据（GDPR / 合规数据可携权）。
func (uc *AccountUsecase) ExportMyData(ctx context.Context) (*v1.ExportMyDataResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok || claims.UserID <= 0 {
		return nil, authn.ErrUnauthorized
	}
	acc, err := uc.account.FindByID(middleware.SkipTenantScope(ctx), claims.UserID)
	if err != nil || acc == nil {
		return nil, ErrAccountNotFound
	}

	payload := map[string]any{
		"exported_at":           time.Now().UTC().Format(time.RFC3339),
		"id":                    acc.ID,
		"tenant_id":             acc.TenantID,
		"username":              acc.Username,
		"real_name":             acc.RealName,
		"email":                 acc.Email,
		"email_verified":        acc.EmailVerified,
		"mobile":                acc.Mobile,
		"phone_verified":        acc.PhoneVerified,
		"mfa_enabled":           acc.MfaEnabled,
		"custom_attributes":     acc.CustomAttributes,
		"deletion_scheduled_at": acc.DeletionScheduledAt,
		"created_at":            acc.CreatedAt,
	}
	raw, _ := json.MarshalIndent(payload, "", "  ")
	return &v1.ExportMyDataResponse{
		Filename:    fmt.Sprintf("my-data-%s-%s.json", acc.Username, time.Now().Format("20060102")),
		ContentType: "application/json; charset=utf-8",
		JsonContent: string(raw),
	}, nil
}
