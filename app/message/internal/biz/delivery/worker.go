package delivery

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/infra/email"
	"github.com/aqcool/cool-platform/app/message/internal/infra/sms"
	socketioinfra "github.com/aqcool/cool-platform/app/message/internal/infra/socketio"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
	"github.com/go-kratos/kratos/v3/errors"
	socketio "github.com/zishang520/socket.io/servers/socket/v3"
)

const defaultSendLogRetention = 30 * 24 * time.Hour

// DeliveryWorker 负责异步消息投递任务的业务编排（邮件、短信、站内通知推送及过期记录清理）。
// server 层的 Hatchet 调度器仅负责任务生命周期和重试调度，将具体业务执行委托给本执行器。
type DeliveryWorker struct {
	emailManager     *email.Manager
	smsManager       *sms.Manager
	sendLogRepo      SendLogRepo
	templateUsecase  *TemplateUsecase
	verificationRepo VerificationCodeRepo
	socketioServer   *socketioinfra.Server
	log              *slog.Logger
}

// NewDeliveryWorker creates a new DeliveryWorker.
func NewDeliveryWorker(
	emailManager *email.Manager,
	smsManager *sms.Manager,
	sendLogRepo SendLogRepo,
	templateUsecase *TemplateUsecase,
	verificationRepo VerificationCodeRepo,
	socketioServer *socketioinfra.Server,
	logger *slog.Logger,
) *DeliveryWorker {
	if logger == nil {
		logger = slog.Default()
	}
	return &DeliveryWorker{
		emailManager:     emailManager,
		smsManager:       smsManager,
		sendLogRepo:      sendLogRepo,
		templateUsecase:  templateUsecase,
		verificationRepo: verificationRepo,
		socketioServer:   socketioServer,
		log:              logger,
	}
}

// ExecuteEmailTask 执行异步邮件发送任务，维护 SendLog 状态机与模板渲染。
func (w *DeliveryWorker) ExecuteEmailTask(ctx context.Context, input EmailTaskPayload, retryCount int) error {
	if input.SendLogID > 0 {
		if retryCount > 0 {
			if err := w.sendLogRepo.IncrementRetry(ctx, input.SendLogID); err != nil {
				w.log.Error("failed to increment email send log retry count", "send_log_id", input.SendLogID, "retry_count", retryCount, "err", err)
			}
		}
		if err := w.sendLogRepo.MarkAsSending(ctx, input.SendLogID); err != nil {
			return err
		}
	}

	subject, content := input.Subject, input.Content
	if input.TemplateCode != "" {
		renderedContent, renderedSubject, err := w.templateUsecase.RenderTemplate(
			ctx, input.TenantID, input.TemplateCode, input.Variables,
		)
		if err != nil {
			w.markSendFailure(ctx, input.SendLogID, err)
			return err
		}
		content = renderedContent
		if renderedSubject != nil {
			subject = *renderedSubject
		}
	}

	if w.emailManager == nil {
		err := errors.ServiceUnavailable("Email", "邮件发送管理器未初始化")
		w.markSendFailure(ctx, input.SendLogID, err)
		return err
	}

	attachments := make([]*email.Attachment, 0, len(input.Attachments))
	for _, attachment := range input.Attachments {
		attachments = append(attachments, &email.Attachment{
			Name:        attachment.Name,
			ContentType: attachment.ContentType,
			Data:        attachment.Data,
			FileID:      attachment.FileID,
		})
	}

	if err := w.emailManager.Send(ctx, &email.Email{
		To:          input.To,
		Subject:     subject,
		Content:     content,
		IsHTML:      input.IsHTML,
		Attachments: attachments,
	}); err != nil {
		w.markSendFailure(ctx, input.SendLogID, err)
		return err
	}

	if input.SendLogID > 0 {
		if err := w.sendLogRepo.MarkAsSuccess(ctx, input.SendLogID, ""); err != nil {
			return err
		}
	}
	return nil
}

// ExecuteSmsTask 执行异步短信发送任务，维护 SendLog 状态机。
func (w *DeliveryWorker) ExecuteSmsTask(ctx context.Context, input SMSTaskPayload, retryCount int) error {
	if input.SendLogID > 0 {
		if retryCount > 0 {
			if err := w.sendLogRepo.IncrementRetry(ctx, input.SendLogID); err != nil {
				w.log.Error("failed to increment sms send log retry count", "send_log_id", input.SendLogID, "retry_count", retryCount, "err", err)
			}
		}
		if err := w.sendLogRepo.MarkAsSending(ctx, input.SendLogID); err != nil {
			return err
		}
	}

	if w.smsManager == nil {
		err := errors.ServiceUnavailable("SMS", "短信发送管理器未初始化")
		w.markSendFailure(ctx, input.SendLogID, err)
		return err
	}

	var err error
	if input.TemplateCode != "" {
		err = w.smsManager.SendTemplate(ctx, input.Phones, input.TemplateCode, input.TemplateParams)
	} else {
		err = w.smsManager.Send(ctx, &sms.SMS{
			Phones:   input.Phones,
			Content:  input.Content,
			SignName: input.SignName,
		})
	}
	if err != nil {
		w.markSendFailure(ctx, input.SendLogID, err)
		return err
	}

	if input.SendLogID > 0 {
		if err := w.sendLogRepo.MarkAsSuccess(ctx, input.SendLogID, ""); err != nil {
			return err
		}
	}
	return nil
}

// ExecuteNotificationTask 执行系统通知实时推送任务。
func (w *DeliveryWorker) ExecuteNotificationTask(ctx context.Context, input NotificationTaskPayload) error {
	if w.socketioServer == nil || w.socketioServer.Server() == nil {
		w.log.Error("socketio server is not initialized, skipping notification push",
			"notification_id", input.NotificationID,
			"user_id", input.UserID,
		)
		return errors.ServiceUnavailable("SocketIO", "Socket.IO 服务未初始化")
	}

	message := map[string]any{
		"id":         input.NotificationID,
		"type":       input.Type,
		"title":      input.Title,
		"content":    input.Content,
		"created_at": time.Now().Format(time.RFC3339),
	}
	if input.Data != "" {
		message["data"] = input.Data
	}

	w.socketioServer.Server().To(socketio.Room(fmt.Sprintf("user:%d", input.UserID))).
		Emit("notification:new", message)
	return nil
}

// CleanupExpiredSendLogs 清理超过 30 天的发送日志。
func (w *DeliveryWorker) CleanupExpiredSendLogs(ctx context.Context) (int64, error) {
	systemCtx := pkgMiddleware.SkipTenantScope(ctx)
	return w.sendLogRepo.DeleteOlderThan(systemCtx, time.Now().Add(-defaultSendLogRetention))
}

// CleanupExpiredVerificationCodes 清理已过期的验证码记录。
func (w *DeliveryWorker) CleanupExpiredVerificationCodes(ctx context.Context) error {
	systemCtx := pkgMiddleware.SkipTenantScope(ctx)
	return w.verificationRepo.DeleteExpired(systemCtx)
}

// CleanupExpiredRecords 一次性清理过期发送日志和验证码记录。
func (w *DeliveryWorker) CleanupExpiredRecords(ctx context.Context) error {
	if _, err := w.CleanupExpiredSendLogs(ctx); err != nil {
		return err
	}
	return w.CleanupExpiredVerificationCodes(ctx)
}

func (w *DeliveryWorker) markSendFailure(ctx context.Context, id int64, sendErr error) {
	if id <= 0 {
		return
	}
	if err := w.sendLogRepo.MarkAsFailed(ctx, id, sendErr.Error()); err != nil {
		w.log.Error("failed to mark send log as failed", "send_log_id", id, "send_err", sendErr, "err", err)
	}
}
