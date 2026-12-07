package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/conf"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webhook"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/webhookdelivery"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type webhookRepo struct {
	data   *Data
	aesKey string
}

func NewWebhookRepo(data *Data, auth *conf.Auth) biz.WebhookRepo {
	aesKey := ""
	if auth != nil {
		aesKey = auth.AesKey
	}
	return &webhookRepo{data: data, aesKey: aesKey}
}

func (r *webhookRepo) List(ctx context.Context, tenantID int64) ([]*ent.Webhook, error) {
	items, err := r.data.db.Webhook.Query().
		Where(webhook.TenantIDEQ(tenantID)).
		Order(ent.Desc(webhook.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		item.Secret = decryptAtRest(item.Secret, r.aesKey)
	}
	return items, nil
}

func (r *webhookRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.Webhook, error) {
	po, err := r.data.db.Webhook.Query().
		Where(
			webhook.IDEQ(id),
			webhook.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("WEBHOOK_NOT_FOUND", "Webhook 订阅不存在")
		}
		return nil, err
	}
	po.Secret = decryptAtRest(po.Secret, r.aesKey)
	return po, nil
}

func (r *webhookRepo) Create(ctx context.Context, w *ent.Webhook) (*ent.Webhook, error) {
	encSecret, err := encryptAtRest(w.Secret, r.aesKey)
	if err != nil {
		return nil, err
	}
	po, err := r.data.db.Webhook.Create().
		SetID(idgen.NextId()).
		SetTenantID(w.TenantID).
		SetName(w.Name).
		SetURL(w.URL).
		SetSecret(encSecret).
		SetEvents(w.Events).
		SetHeaders(w.Headers).
		SetStatus(w.Status).
		SetRetryMax(w.RetryMax).
		SetTimeoutMs(w.TimeoutMs).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	po.Secret = w.Secret
	return po, nil
}

func (r *webhookRepo) Update(ctx context.Context, w *ent.Webhook) (*ent.Webhook, error) {
	po, err := r.data.db.Webhook.UpdateOneID(w.ID).
		SetName(w.Name).
		SetURL(w.URL).
		SetEvents(w.Events).
		SetHeaders(w.Headers).
		SetStatus(w.Status).
		SetRetryMax(w.RetryMax).
		SetTimeoutMs(w.TimeoutMs).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	po.Secret = decryptAtRest(po.Secret, r.aesKey)
	return po, nil
}

func (r *webhookRepo) Delete(ctx context.Context, tenantID, id int64) error {
	_, err := r.data.db.Webhook.Delete().
		Where(
			webhook.IDEQ(id),
			webhook.TenantIDEQ(tenantID),
		).
		Exec(ctx)
	return err
}

func (r *webhookRepo) CreateDelivery(ctx context.Context, d *ent.WebhookDelivery) (*ent.WebhookDelivery, error) {
	return r.data.db.WebhookDelivery.Create().
		SetID(idgen.NextId()).
		SetTenantID(d.TenantID).
		SetWebhookID(d.WebhookID).
		SetEventID(d.EventID).
		SetEventType(d.EventType).
		SetPayload(d.Payload).
		SetStatus(d.Status).
		SetHTTPStatus(d.HTTPStatus).
		SetResponseBody(d.ResponseBody).
		SetAttemptCount(d.AttemptCount).
		SetNillableNextRetryAt(d.NextRetryAt).
		Save(ctx)
}

func (r *webhookRepo) UpdateDelivery(ctx context.Context, d *ent.WebhookDelivery) (*ent.WebhookDelivery, error) {
	upd := r.data.db.WebhookDelivery.UpdateOneID(d.ID).
		SetStatus(d.Status).
		SetHTTPStatus(d.HTTPStatus).
		SetResponseBody(d.ResponseBody).
		SetAttemptCount(d.AttemptCount).
		SetUpdatedAt(time.Now())
	if d.NextRetryAt != nil {
		upd = upd.SetNextRetryAt(*d.NextRetryAt)
	} else {
		upd = upd.ClearNextRetryAt()
	}
	return upd.Save(ctx)
}

func (r *webhookRepo) FindDeliveryByID(ctx context.Context, tenantID, id int64) (*ent.WebhookDelivery, error) {
	po, err := r.data.db.WebhookDelivery.Query().
		Where(
			webhookdelivery.IDEQ(id),
			webhookdelivery.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("WEBHOOK_DELIVERY_NOT_FOUND", "投递记录不存在")
		}
		return nil, err
	}
	return po, nil
}

func (r *webhookRepo) ListDeliveries(ctx context.Context, tenantID, webhookID int64, page, pageSize int) ([]*ent.WebhookDelivery, int, error) {
	q := r.data.db.WebhookDelivery.Query().
		Where(
			webhookdelivery.TenantIDEQ(tenantID),
			webhookdelivery.WebhookIDEQ(webhookID),
		)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	items, err := q.Order(ent.Desc(webhookdelivery.FieldCreatedAt)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
