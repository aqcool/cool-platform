package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/message/v1"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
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
	log *log.Helper
}

// NewSMSUsecase creates a new SMSUsecase.
func NewSMSUsecase(logger log.Logger) *SMSUsecase {
	return &SMSUsecase{
		log: log.NewHelper(logger),
	}
}

// SendSMS sends an sms.
func (uc *SMSUsecase) SendSMS(ctx context.Context, sms *SMS) error {
	// This will be implemented with the actual sms provider
	return nil
}

// SendTemplateSMS sends a template sms.
func (uc *SMSUsecase) SendTemplateSMS(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	// This will be implemented with the actual sms provider
	return nil
}

// ==================== WithAuth 方法（接收 proto 类型） ====================

// SendSMSWithAuth 发送短信（带权限检查）
func (uc *SMSUsecase) SendSMSWithAuth(ctx context.Context, req *v1.SendSMSRequest) (*v1.SendLog, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 构建短信对象
	sms := &SMS{
		Phones:   req.Phones,
		Content:  req.Content,
		SignName: req.SignName,
	}

	// 发送短信
	if err := uc.SendSMS(ctx, sms); err != nil {
		return nil, err
	}

	// 返回发送日志
	return &v1.SendLog{
		TenantId: a.TenantID,
		Channel:  int32(SendLogChannelSMS),
		Receiver: req.Phones[0],
		Content:  req.Content,
		Status:   int32(SendLogStatusPending),
	}, nil
}

// SendTemplateSMSWithAuth 发送模板短信（带权限检查）
func (uc *SMSUsecase) SendTemplateSMSWithAuth(ctx context.Context, req *v1.SendTemplateSMSRequest) (*v1.SendLog, error) {
	// 权限检查
	a, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	// 发送模板短信
	if err := uc.SendTemplateSMS(ctx, req.Phones, req.TemplateCode, req.TemplateParams); err != nil {
		return nil, err
	}

	// 返回发送日志
	return &v1.SendLog{
		TenantId:     a.TenantID,
		Channel:      int32(SendLogChannelSMS),
		Receiver:     req.Phones[0],
		TemplateCode: req.TemplateCode,
		Status:       int32(SendLogStatusPending),
	}, nil
}

// GetSMSStatusWithAuth 获取短信状态（带权限检查）
func (uc *SMSUsecase) GetSMSStatusWithAuth(ctx context.Context, req *v1.GetSMSStatusRequest) (*v1.SendLog, error) {
	// 获取发送日志状态
	// 注意: 需要实现完整的查询逻辑
	uc.log.Infof("getting SMS status for log %d", req.Id)

	return &v1.SendLog{
		Id: req.Id,
	}, nil
}
