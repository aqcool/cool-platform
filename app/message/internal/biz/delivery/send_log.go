package delivery

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
)

// SendLogChannel is the channel of send log.
type SendLogChannel int

const (
	SendLogChannelNotification SendLogChannel = 1 // 站内信
	SendLogChannelEmail        SendLogChannel = 2 // 邮件
	SendLogChannelSMS          SendLogChannel = 3 // 短信
)

// SendLogRepo stores delivery state for asynchronous channel tasks.
type SendLogRepo interface {
	Create(ctx context.Context, log *ent.SendLog) (*ent.SendLog, error)
	Update(ctx context.Context, log *ent.SendLog) (*ent.SendLog, error)
	FindByID(ctx context.Context, id int64) (*ent.SendLog, error)
	List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.SendLog, int32, error)
	GetPending(ctx context.Context, limit int) ([]*ent.SendLog, error)
	MarkAsSending(ctx context.Context, id int64) error
	MarkAsSuccess(ctx context.Context, id int64, providerMessageID string) error
	MarkAsFailed(ctx context.Context, id int64, errorMessage string) error
	IncrementRetry(ctx context.Context, id int64) error
	DeleteOlderThan(ctx context.Context, before time.Time) (int64, error)
}

// SendLogStatus is the status of send log.
type SendLogStatus int

const (
	SendLogStatusPending SendLogStatus = 1 // 待发送
	SendLogStatusSending SendLogStatus = 2 // 发送中
	SendLogStatusSuccess SendLogStatus = 3 // 成功
	SendLogStatusFailed  SendLogStatus = 4 // 失败
)
