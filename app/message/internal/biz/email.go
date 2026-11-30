package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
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
	log *log.Helper
}

// NewEmailUsecase creates a new EmailUsecase.
func NewEmailUsecase(logger log.Logger) *EmailUsecase {
	return &EmailUsecase{
		log: log.NewHelper(logger),
	}
}

// SendEmail sends an email.
func (uc *EmailUsecase) SendEmail(ctx context.Context, email *Email) error {
	// This will be implemented with the actual email provider
	return nil
}

// SendTemplateEmail sends a template email.
func (uc *EmailUsecase) SendTemplateEmail(ctx context.Context, to []string, templateCode string, variables map[string]string) error {
	// This will be implemented with template rendering
	return nil
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// SendEmailWithAuth 发送邮件（带权限检查）
func (uc *EmailUsecase) SendEmailWithAuth(ctx context.Context, req *v1.SendEmailRequest) (*v1.SendLog, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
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

	// 发送邮件
	if err := uc.SendEmail(ctx, email); err != nil {
		return nil, err
	}

	// 返回发送日志
	return &v1.SendLog{
		TenantId: a.TenantID,
		Channel:  int32(SendLogChannelEmail),
		Receiver: req.To[0],
		Subject:  req.Subject,
		Content:  req.Content,
		Status:   int32(SendLogStatusPending),
	}, nil
}

// SendTemplateEmailWithAuth 发送模板邮件（带权限检查）
func (uc *EmailUsecase) SendTemplateEmailWithAuth(ctx context.Context, req *v1.SendTemplateEmailRequest) (*v1.SendLog, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 发送模板邮件
	if err := uc.SendTemplateEmail(ctx, req.To, req.TemplateCode, req.Variables); err != nil {
		return nil, err
	}

	// 返回发送日志
	return &v1.SendLog{
		TenantId:     a.TenantID,
		Channel:      int32(SendLogChannelEmail),
		Receiver:     req.To[0],
		TemplateCode: req.TemplateCode,
		Status:       int32(SendLogStatusPending),
	}, nil
}

// SendBatchEmailWithAuth 批量发送邮件（带权限检查）
func (uc *EmailUsecase) SendBatchEmailWithAuth(ctx context.Context, req *v1.SendBatchEmailRequest) (*v1.SendLogResponse, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 批量发送邮件
	// 注意: 需要实现批量发送逻辑,遍历请求中的邮件列表逐个发送
	uc.log.Infof("batch email sending requested by tenant %d - pending implementation", a.TenantID)

	return &v1.SendLogResponse{
		SendLogs: make([]*v1.SendLog, 0),
		Total:    0,
	}, nil
}

// GetEmailStatusWithAuth 获取邮件状态（带权限检查）
func (uc *EmailUsecase) GetEmailStatusWithAuth(ctx context.Context, req *v1.GetEmailStatusRequest) (*v1.SendLog, error) {
	// 获取邮件发送状态
	// 注意: 需要实现查询逻辑
	uc.log.Infof("getting email status for log %d", req.Id)

	return &v1.SendLog{
		Id: req.Id,
	}, nil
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
