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
)

// SMS is the sms domain model.
type SMS struct {
	Phones         []string
	Content        string
	SignName       string
	TemplateCode   string
	TemplateParams map[string]string
}

// SMSUsecase is the sms usecase.
type SMSUsecase struct {
	repo       SendLogRepo
	dispatcher TaskDispatcher
	log        *slog.Logger
}

// NewSMSUsecase creates a new SMSUsecase.
func NewSMSUsecase(repo SendLogRepo, dispatcher TaskDispatcher, logger *slog.Logger) *SMSUsecase {
	return &SMSUsecase{
		repo:       repo,
		dispatcher: dispatcher,
		log:        logger,
	}
}

// SendSMS sends an sms.
func (uc *SMSUsecase) SendSMS(ctx context.Context, sms *SMS) error {
	return uc.dispatcher.EnqueueSMS(ctx, SMSTaskPayload{
		Phones: sms.Phones, Content: sms.Content, SignName: sms.SignName,
	})
}

// SendTemplateSMS sends a template sms.
func (uc *SMSUsecase) SendTemplateSMS(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	return uc.dispatcher.EnqueueSMS(ctx, SMSTaskPayload{
		Phones: phones, TemplateCode: templateCode, TemplateParams: params,
	})
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// SendSMSWithAuth 发送短信（带权限检查）
func (uc *SMSUsecase) SendSMSWithAuth(ctx context.Context, req *v1.SendSMSRequest) (*v1.SendLog, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID
	if len(req.Phones) == 0 {
		return nil, errors.BadRequest("SMS", "至少需要一个手机号")
	}

	// 构建短信对象
	sms := &SMS{
		Phones:   req.Phones,
		Content:  req.Content,
		SignName: req.SignName,
	}

	sendLog, err := uc.repo.Create(ctx, &ent.SendLog{
		TenantID: tenantID,
		Channel:  int(SendLogChannelSMS),
		Receiver: strings.Join(req.Phones, ","),
		Content:  req.Content,
		Status:   int(SendLogStatusPending),
	})
	if err != nil {
		return nil, err
	}

	if err := uc.dispatcher.EnqueueSMS(ctx, SMSTaskPayload{
		SendLogID: sendLog.ID,
		TenantID:  tenantID,
		Phones:    sms.Phones,
		Content:   sms.Content,
		SignName:  sms.SignName,
	}); err != nil {
		if markErr := uc.repo.MarkAsFailed(ctx, sendLog.ID, err.Error()); markErr != nil {
			uc.log.Error("failed to mark sms send log as failed after enqueue error", "send_log_id", sendLog.ID, "err", markErr)
		}
		return nil, err
	}
	return convertSendLogToProto(sendLog), nil
}

// SendTemplateSMSWithAuth 发送模板短信（带权限检查）
func (uc *SMSUsecase) SendTemplateSMSWithAuth(ctx context.Context, req *v1.SendTemplateSMSRequest) (*v1.SendLog, error) {
	// 权限检查
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}

	tenantID := claims.TenantID
	if len(req.Phones) == 0 {
		return nil, errors.BadRequest("SMS", "至少需要一个手机号")
	}

	variablesJSON, err := json.Marshal(req.TemplateParams)
	if err != nil {
		return nil, err
	}

	sendLog, err := uc.repo.Create(ctx, &ent.SendLog{
		TenantID:     tenantID,
		Channel:      int(SendLogChannelSMS),
		Receiver:     strings.Join(req.Phones, ","),
		TemplateCode: biz.OptionalString(req.TemplateCode),
		Variables:    biz.OptionalString(string(variablesJSON)),
		Content:      "",
		Status:       int(SendLogStatusPending),
	})
	if err != nil {
		return nil, err
	}
	if err := uc.dispatcher.EnqueueSMS(ctx, SMSTaskPayload{
		SendLogID:      sendLog.ID,
		TenantID:       tenantID,
		Phones:         req.Phones,
		TemplateCode:   req.TemplateCode,
		TemplateParams: req.TemplateParams,
		SignName:       req.SignName,
	}); err != nil {
		if markErr := uc.repo.MarkAsFailed(ctx, sendLog.ID, err.Error()); markErr != nil {
			uc.log.Error("failed to mark sms send log as failed after enqueue error", "send_log_id", sendLog.ID, "err", markErr)
		}
		return nil, err
	}
	return convertSendLogToProto(sendLog), nil
}

// GetSMSStatusWithAuth 获取短信状态（带权限检查）
func (uc *SMSUsecase) GetSMSStatusWithAuth(ctx context.Context, req *v1.GetSMSStatusRequest) (*v1.SendLog, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	sendLog, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if sendLog.TenantID != tenantID || sendLog.Channel != int(SendLogChannelSMS) {
		return nil, authz.ErrForbidden
	}
	return convertSendLogToProto(sendLog), nil
}
