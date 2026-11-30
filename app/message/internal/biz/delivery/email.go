package delivery

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"

	v1 "github.com/aqcool/cool-platform/api/gen/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/aqcool/cool-platform/pkg/authz"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Email is the email domain model.
type Email struct {
	To          []string
	Subject     string
	Content     string
	IsHTML      bool
	Attachments []*Attachment
}

// Attachment is the email attachment.
type Attachment struct {
	Name        string
	ContentType string
	Data        []byte
	FileID      int64
}

// EmailUsecase is the email usecase.
type EmailUsecase struct {
	repo       SendLogRepo
	dispatcher TaskDispatcher
	log        *slog.Logger
}

// NewEmailUsecase creates a new EmailUsecase.
func NewEmailUsecase(repo SendLogRepo, dispatcher TaskDispatcher, logger *slog.Logger) *EmailUsecase {
	return &EmailUsecase{
		repo:       repo,
		dispatcher: dispatcher,
		log:        logger,
	}
}

// SendEmail sends an email.
func (uc *EmailUsecase) SendEmail(ctx context.Context, email *Email) error {
	return uc.dispatcher.EnqueueEmail(ctx, EmailTaskPayload{
		To:          email.To,
		Subject:     email.Subject,
		Content:     email.Content,
		IsHTML:      email.IsHTML,
		Attachments: toEmailAttachmentPayloads(email.Attachments),
	})
}

// SendTemplateEmail sends a template email.
func (uc *EmailUsecase) SendTemplateEmail(ctx context.Context, to []string, templateCode string, variables map[string]string) error {
	return uc.dispatcher.EnqueueEmail(ctx, EmailTaskPayload{
		To:           to,
		TemplateCode: templateCode,
		Variables:    variables,
		IsHTML:       true,
	})
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// SendEmailWithAuth 发送邮件（带权限检查）
func (uc *EmailUsecase) SendEmailWithAuth(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendLog, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID
	if len(req.To) == 0 {
		return nil, errors.BadRequest("Email", "至少需要一个收件人")
	}

	// 构建邮件对象
	email := &Email{
		To:      req.To,
		Subject: req.Subject,
		Content: req.Content,
		IsHTML:  req.IsHtml,
	}

	// 转换附件
	if len(req.Attachments) > 0 {
		email.Attachments = make([]*Attachment, len(req.Attachments))
		for i, att := range req.Attachments {
			email.Attachments[i] = &Attachment{
				Name:        att.Name,
				ContentType: att.ContentType,
				Data:        att.Data,
				FileID:      att.FileId,
			}
		}
	}

	sendLog, err := uc.repo.Create(ctx, &ent.SendLog{
		TenantID: tenantID,
		Channel:  int(SendLogChannelEmail),
		Receiver: strings.Join(req.To, ","),
		Subject:  biz.OptionalString(req.Subject),
		Content:  req.Content,
		Status:   int(SendLogStatusPending),
	})
	if err != nil {
		return nil, err
	}

	payload := EmailTaskPayload{
		SendLogID:   sendLog.ID,
		TenantID:    tenantID,
		To:          email.To,
		Subject:     email.Subject,
		Content:     email.Content,
		IsHTML:      email.IsHTML,
		Attachments: toEmailAttachmentPayloads(email.Attachments),
	}
	if err := uc.dispatcher.EnqueueEmail(ctx, payload); err != nil {
		if markErr := uc.repo.MarkAsFailed(ctx, sendLog.ID, err.Error()); markErr != nil {
			uc.log.Error("failed to mark email send log as failed after enqueue error", "send_log_id", sendLog.ID, "err", markErr)
		}
		return nil, err
	}

	return convertSendLogToProto(sendLog), nil
}

// SendTemplateEmailWithAuth 发送模板邮件（带权限检查）
func (uc *EmailUsecase) SendTemplateEmailWithAuth(ctx context.Context, req *v1.SendTemplateEmailRequest) (*v1.SendLog, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID
	if len(req.To) == 0 {
		return nil, errors.BadRequest("Email", "至少需要一个收件人")
	}

	variablesJSON, err := json.Marshal(req.Variables)
	if err != nil {
		return nil, err
	}

	sendLog, err := uc.repo.Create(ctx, &ent.SendLog{
		TenantID:     tenantID,
		Channel:      int(SendLogChannelEmail),
		Receiver:     strings.Join(req.To, ","),
		TemplateCode: biz.OptionalString(req.TemplateCode),
		Variables:    biz.OptionalString(string(variablesJSON)),
		Content:      "",
		Status:       int(SendLogStatusPending),
	})
	if err != nil {
		return nil, err
	}

	if err := uc.dispatcher.EnqueueEmail(ctx, EmailTaskPayload{
		SendLogID:    sendLog.ID,
		TenantID:     tenantID,
		To:           req.To,
		TemplateCode: req.TemplateCode,
		Variables:    req.Variables,
		IsHTML:       true,
	}); err != nil {
		if markErr := uc.repo.MarkAsFailed(ctx, sendLog.ID, err.Error()); markErr != nil {
			uc.log.Error("failed to mark template email send log as failed after enqueue error", "send_log_id", sendLog.ID, "err", markErr)
		}
		return nil, err
	}

	return convertSendLogToProto(sendLog), nil
}

// SendBatchEmailWithAuth 批量发送邮件（带权限检查）
func (uc *EmailUsecase) SendBatchEmailWithAuth(ctx context.Context, req *v1.SendBatchEmailRequest) (*v1.SendLogResponse, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	_ = claims
	logs := make([]*v1.SendLog, 0, len(req.Emails))
	for _, emailReq := range req.Emails {
		sendLog, err := uc.SendEmailWithAuth(ctx, emailReq)
		if err != nil {
			return nil, err
		}
		logs = append(logs, sendLog)
	}
	return &v1.SendLogResponse{SendLogs: logs, Total: int32(len(logs))}, nil
}

// GetEmailStatusWithAuth 获取邮件状态（带权限检查）
func (uc *EmailUsecase) GetEmailStatusWithAuth(ctx context.Context, req *v1.GetEmailStatusRequest) (*v1.SendLog, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	sendLog, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if sendLog.TenantID != tenantID || sendLog.Channel != int(SendLogChannelEmail) {
		return nil, authz.ErrForbidden
	}
	return convertSendLogToProto(sendLog), nil
}

// ListSendLogsWithAuth 列出当前租户的发送记录（支持按渠道、状态与接收方筛选）
func (uc *EmailUsecase) ListSendLogsWithAuth(ctx context.Context, req *v1.ListSendLogsRequest) (*v1.SendLogResponse, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	page := int(req.GetPage())
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.GetPageSize())
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	opts := []biz.ListOption{
		biz.ListOffset((page - 1) * pageSize),
		biz.ListLimit(pageSize),
	}
	if req.GetChannel() > 0 {
		opts = append(opts, biz.ListChannel(req.GetChannel()))
	}
	if req.GetStatus() > 0 {
		opts = append(opts, biz.ListStatus(req.GetStatus()))
	}
	if receiver := strings.TrimSpace(req.GetReceiver()); receiver != "" {
		opts = append(opts, biz.ListKeyword(receiver))
	}

	logs, total, err := uc.repo.List(ctx, claims.TenantID, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.SendLog, 0, len(logs))
	for _, item := range logs {
		items = append(items, convertSendLogToProto(item))
	}
	return &v1.SendLogResponse{
		SendLogs: items,
		Total:    total,
	}, nil
}

func toEmailAttachmentPayloads(attachments []*Attachment) []EmailAttachmentPayload {
	result := make([]EmailAttachmentPayload, 0, len(attachments))
	for _, attachment := range attachments {
		if attachment == nil {
			continue
		}
		result = append(result, EmailAttachmentPayload{
			Name: attachment.Name, ContentType: attachment.ContentType,
			Data: attachment.Data, FileID: attachment.FileID,
		})
	}
	return result
}

// ==================== 类型转换 ====================

// convertSendLogToProto 转换为 Proto 消息
func convertSendLogToProto(sl *ent.SendLog) *v1.SendLog {
	sendLog := &v1.SendLog{
		Id:         sl.ID,
		TenantId:   sl.TenantID,
		Channel:    int32(sl.Channel),
		Receiver:   sl.Receiver,
		Content:    sl.Content,
		Status:     int32(sl.Status),
		RetryCount: int32(sl.RetryCount),
		CreatedAt:  timestamppb.New(sl.CreatedAt),
		UpdatedAt:  timestamppb.New(sl.UpdatedAt),
	}
	if sl.TemplateID != nil {
		sendLog.TemplateId = *sl.TemplateID
	}
	if sl.TemplateCode != nil {
		sendLog.TemplateCode = *sl.TemplateCode
	}
	if sl.Subject != nil {
		sendLog.Subject = *sl.Subject
	}
	if sl.Variables != nil {
		sendLog.Variables = *sl.Variables
	}
	if sl.Provider != nil {
		sendLog.Provider = *sl.Provider
	}
	if sl.ProviderMessageID != nil {
		sendLog.ProviderMessageId = *sl.ProviderMessageID
	}
	if sl.ErrorMessage != nil {
		sendLog.ErrorMessage = *sl.ErrorMessage
	}
	if sl.SentAt != nil {
		sendLog.SentAt = timestamppb.New(*sl.SentAt)
	}
	if sl.DeliveredAt != nil {
		sendLog.DeliveredAt = timestamppb.New(*sl.DeliveredAt)
	}
	return sendLog
}
