package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/sendlog"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// SendLogChannel is the channel of send log.
type SendLogChannel int

const (
	SendLogChannelNotification SendLogChannel = 1
	SendLogChannelEmail        SendLogChannel = 2
	SendLogChannelSMS          SendLogChannel = 3
)

// SendLogStatus is the status of send log.
type SendLogStatus int

const (
	SendLogStatusPending SendLogStatus = 1 // 待发送
	SendLogStatusSending SendLogStatus = 2 // 发送中
	SendLogStatusSuccess SendLogStatus = 3 // 成功
	SendLogStatusFailed  SendLogStatus = 4 // 失败
)

// SendLogRepo is the send log repository interface.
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
}

// sendLogRepo implements SendLogRepo.
type sendLogRepo struct {
	data *Data
	log  *log.Helper
}

// NewSendLogRepo creates a new SendLogRepo.
func NewSendLogRepo(data *Data, logger log.Logger) SendLogRepo {
	return &sendLogRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// Create creates a new send log.
func (r *sendLogRepo) Create(ctx context.Context, sl *ent.SendLog) (*ent.SendLog, error) {
	po, err := r.data.db.SendLog.Create().
		SetID(idgen.NextId()).
		SetTenantID(sl.TenantID).
		SetChannel(int(sl.Channel)).
		SetNillableTemplateID(sl.TemplateID).
		SetNillableTemplateCode(sl.TemplateCode).
		SetReceiver(sl.Receiver).
		SetNillableSubject(sl.Subject).
		SetContent(sl.Content).
		SetNillableVariables(sl.Variables).
		SetNillableProvider(sl.Provider).
		SetStatus(int(sl.Status)).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// Update updates a send log.
func (r *sendLogRepo) Update(ctx context.Context, sl *ent.SendLog) (*ent.SendLog, error) {
	po, err := r.data.db.SendLog.UpdateOneID(sl.ID).
		SetStatus(int(sl.Status)).
		SetNillableProvider(sl.Provider).
		SetNillableProviderMessageID(sl.ProviderMessageID).
		SetNillableErrorMessage(sl.ErrorMessage).
		SetRetryCount(sl.RetryCount).
		SetNillableSentAt(sl.SentAt).
		SetNillableDeliveredAt(sl.DeliveredAt).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrNotificationNotFound
		}
		return nil, err
	}
	return po, nil
}

// FindByID finds a send log by ID.
func (r *sendLogRepo) FindByID(ctx context.Context, id int64) (*ent.SendLog, error) {
	po, err := r.data.db.SendLog.Query().
		Where(sendlog.IDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrNotificationNotFound
		}
		return nil, err
	}
	return po, nil
}

// List lists send logs.
func (r *sendLogRepo) List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.SendLog, int32, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.SendLog.Query().
		Where(sendlog.TenantIDEQ(tenantID))

	// Default ordering by creation time (newest first)
	query.Order(sendlog.ByCreatedAt(sql.OrderDesc()))

	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	if o.Offset > 0 {
		query = query.Offset(o.Offset)
	}
	if o.Limit > 0 {
		query = query.Limit(o.Limit)
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]*ent.SendLog, len(pos))
	for i, po := range pos {
		result[i] = po
	}
	return result, int32(total), nil
}

// GetPending gets pending send logs.
func (r *sendLogRepo) GetPending(ctx context.Context, limit int) ([]*ent.SendLog, error) {
	pos, err := r.data.db.SendLog.Query().
		Where(
			sendlog.StatusEQ(int(SendLogStatusPending)),
		).
		Order(sendlog.ByCreatedAt(sql.OrderAsc())).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*ent.SendLog, len(pos))
	for i, po := range pos {
		result[i] = po
	}
	return result, nil
}

// MarkAsSending marks a send log as sending.
func (r *sendLogRepo) MarkAsSending(ctx context.Context, id int64) error {
	return r.data.db.SendLog.UpdateOneID(id).
		SetStatus(int(SendLogStatusSending)).
		Exec(ctx)
}

// MarkAsSuccess marks a send log as success.
func (r *sendLogRepo) MarkAsSuccess(ctx context.Context, id int64, providerMessageID string) error {
	now := time.Now()
	return r.data.db.SendLog.UpdateOneID(id).
		SetStatus(int(SendLogStatusSuccess)).
		SetProviderMessageID(providerMessageID).
		SetSentAt(now).
		SetDeliveredAt(now).
		Exec(ctx)
}

// MarkAsFailed marks a send log as failed.
func (r *sendLogRepo) MarkAsFailed(ctx context.Context, id int64, errorMessage string) error {
	return r.data.db.SendLog.UpdateOneID(id).
		SetStatus(int(SendLogStatusFailed)).
		SetErrorMessage(errorMessage).
		Exec(ctx)
}

// IncrementRetry increments the retry count.
func (r *sendLogRepo) IncrementRetry(ctx context.Context, id int64) error {
	return r.data.db.SendLog.UpdateOneID(id).
		AddRetryCount(1).
		SetStatus(int(SendLogStatusPending)). // Reset to pending for retry
		Exec(ctx)
}

// convertSendLog converts an ent.SendLog to biz.SendLog.
