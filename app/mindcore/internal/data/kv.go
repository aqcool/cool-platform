package data

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/kventries"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentPublishInfoRepo struct {
	data *Data
}

func NewAgentPublishInfoRepo(data *Data) biz.AgentPublishInfoRepo {
	return &agentPublishInfoRepo{data: data}
}

func (r *agentPublishInfoRepo) Get(ctx context.Context, agentID int64) (*biz.AgentPublishInfo, error) {
	key := agentPublishInfoKey(agentID)
	q := r.data.db.KVEntries.Query().
		Where(
			kventries.NamespaceEQ(biz.AgentPublishInfoNamespace()),
			kventries.KeyDataEQ(key),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(kventries.TenantIDEQ(tenantID))
	}
	row, err := q.First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return &biz.AgentPublishInfo{AgentID: agentID, ConnectorID2PublishTime: map[int64]int64{}}, nil
		}
		return nil, err
	}
	var info biz.AgentPublishInfo
	if row.ValueData != "" {
		if err := json.Unmarshal([]byte(row.ValueData), &info); err != nil {
			return nil, err
		}
	}
	if info.ConnectorID2PublishTime == nil {
		info.ConnectorID2PublishTime = map[int64]int64{}
	}
	if info.ConnectorType2Version == nil {
		info.ConnectorType2Version = map[string]string{}
	}
	info.AgentID = agentID
	return &info, nil
}

func (r *agentPublishInfoRepo) Save(ctx context.Context, info *biz.AgentPublishInfo) error {
	if info == nil {
		return nil
	}
	if info.ConnectorID2PublishTime == nil {
		info.ConnectorID2PublishTime = map[int64]int64{}
	}
	payload, err := json.Marshal(info)
	if err != nil {
		return err
	}
	key := agentPublishInfoKey(info.AgentID)
	q := r.data.db.KVEntries.Query().
		Where(
			kventries.NamespaceEQ(biz.AgentPublishInfoNamespace()),
			kventries.KeyDataEQ(key),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(kventries.TenantIDEQ(tenantID))
	}
	existing, err := q.First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return err
	}
	if existing != nil {
		_, err = r.data.db.KVEntries.UpdateOneID(existing.ID).
			SetValueData(string(payload)).
			Save(ctx)
		return err
	}
	builder := r.data.db.KVEntries.Create().
		SetID(idgen.NextId()).
		SetNamespace(biz.AgentPublishInfoNamespace()).
		SetKeyData(key).
		SetValueData(string(payload))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	_, err = builder.Save(ctx)
	return err
}

func agentPublishInfoKey(agentID int64) string {
	return strconv.FormatInt(agentID, 10)
}
