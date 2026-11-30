package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttodatabase"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/onlinedatabase"
	"github.com/yitter/idgenerator-go/idgen"
)

type agentDatabasePublishRepo struct {
	data *Data
}

func NewAgentDatabasePublishRepo(data *Data) biz.AgentDatabasePublishRepo {
	return &agentDatabasePublishRepo{data: data}
}

func (r *agentDatabasePublishRepo) ListDraftRelationsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToDatabase, error) {
	q := r.data.db.AgentToDatabase.Query().
		Where(
			agenttodatabase.AgentIDEQ(agentID),
			agenttodatabase.IsDraftEQ(true),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(agenttodatabase.TenantIDEQ(tenantID))
	}
	return q.All(ctx)
}

func (r *agentDatabasePublishRepo) ReplaceDraftBindings(ctx context.Context, agentID int64, databaseIDs []int64) error {
	del := r.data.db.AgentToDatabase.Delete().
		Where(
			agenttodatabase.AgentIDEQ(agentID),
			agenttodatabase.IsDraftEQ(true),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		del = del.Where(agenttodatabase.TenantIDEQ(tenantID))
	}
	if _, err := del.Exec(ctx); err != nil {
		return err
	}
	seen := make(map[int64]struct{})
	for _, dbID := range databaseIDs {
		if dbID <= 0 {
			continue
		}
		if _, ok := seen[dbID]; ok {
			continue
		}
		seen[dbID] = struct{}{}
		if _, err := r.data.db.Database.Get(ctx, dbID); err != nil {
			if ent.IsNotFound(err) {
				continue
			}
			return err
		}
		builder := r.data.db.AgentToDatabase.Create().
			SetID(idgen.NextId()).
			SetAgentID(agentID).
			SetDatabaseID(dbID).
			SetIsDraft(true)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		if _, err := builder.Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *agentDatabasePublishRepo) PublishDatabasesForAgent(ctx context.Context, agentID int64) ([]*ent.OnlineDatabase, error) {
	relations, err := r.ListDraftRelationsByAgentID(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if len(relations) == 0 {
		return nil, nil
	}
	now := time.Now()
	var published []*ent.OnlineDatabase
	for _, rel := range relations {
		db, err := r.data.db.Database.Get(ctx, rel.DatabaseID)
		if err != nil {
			if ent.IsNotFound(err) {
				continue
			}
			return nil, err
		}
		existing, err := r.data.db.OnlineDatabase.Query().
			Where(onlinedatabase.DatabaseIDEQ(rel.DatabaseID)).
			First(ctx)
		if err != nil && !ent.IsNotFound(err) {
			return nil, err
		}
		fieldsJSON := db.FieldListJSON
		if fieldsJSON == "" {
			fieldsJSON = "[]"
		}
		onlineConfig := biz.EmbedOnlineRecords(rel.ConfigJSON, biz.DecodeDatabaseRecords(db.RecordsJSON))
		if existing != nil {
			row, err := r.data.db.OnlineDatabase.UpdateOneID(existing.ID).
				SetConfigJSON(onlineConfig).
				SetTableFieldsJSON(fieldsJSON).
				SetPhysicalTableName(db.Name).
				SetStatus(1).
				Save(ctx)
			if err != nil {
				return nil, err
			}
			published = append(published, row)
			continue
		}
		builder := r.data.db.OnlineDatabase.Create().
			SetID(idgen.NextId()).
			SetDatabaseID(rel.DatabaseID).
			SetConfigJSON(onlineConfig).
			SetTableFieldsJSON(fieldsJSON).
			SetPhysicalTableName(db.Name).
			SetStatus(1).
			SetPublishedAt(now)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		row, err := builder.Save(ctx)
		if err != nil {
			return nil, err
		}
		published = append(published, row)
	}
	return published, nil
}
