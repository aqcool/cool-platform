package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agenttodatabase"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/database"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/onlinedatabase"
	"github.com/yitter/idgenerator-go/idgen"
)

func (r *databaseInfoRepo) ListByAgentID(ctx context.Context, agentID int64) ([]*ent.Database, error) {
	q := r.data.db.AgentToDatabase.Query().
		Where(
			agenttodatabase.AgentIDEQ(agentID),
			agenttodatabase.IsDraftEQ(true),
		)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		q = q.Where(agenttodatabase.TenantIDEQ(tenantID))
	}
	rels, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	if len(rels) == 0 {
		return []*ent.Database{}, nil
	}
	ids := make([]int64, 0, len(rels))
	seen := make(map[int64]struct{}, len(rels))
	for _, rel := range rels {
		if rel.DatabaseID <= 0 {
			continue
		}
		if _, ok := seen[rel.DatabaseID]; ok {
			continue
		}
		seen[rel.DatabaseID] = struct{}{}
		ids = append(ids, rel.DatabaseID)
	}
	if len(ids) == 0 {
		return []*ent.Database{}, nil
	}
	return r.data.db.Database.Query().
		Where(
			database.IDIn(ids...),
			database.StatusNEQ(3),
		).
		All(ctx)
}

func (r *databaseInfoRepo) SaveDraftRecords(ctx context.Context, id int64, records []*biz.DatabaseRecord) (*ent.Database, error) {
	return r.data.db.Database.UpdateOneID(id).
		SetRecordsJSON(biz.EncodeDatabaseRecords(records)).
		Save(ctx)
}

func (r *databaseInfoRepo) LoadDraftRecords(ctx context.Context, id int64) ([]*biz.DatabaseRecord, error) {
	db, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return biz.DecodeDatabaseRecords(db.RecordsJSON), nil
}

func (r *databaseInfoRepo) LoadOnlineRecords(ctx context.Context, databaseID int64) ([]*biz.DatabaseRecord, error) {
	row, err := r.data.db.OnlineDatabase.Query().
		Where(onlinedatabase.DatabaseIDEQ(databaseID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return []*biz.DatabaseRecord{}, nil
		}
		return nil, err
	}
	return biz.ExtractOnlineRecords(row.ConfigJSON), nil
}

func (r *databaseInfoRepo) SaveOnlineRecords(ctx context.Context, databaseID int64, records []*biz.DatabaseRecord) error {
	row, err := r.data.db.OnlineDatabase.Query().
		Where(onlinedatabase.DatabaseIDEQ(databaseID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			builder := r.data.db.OnlineDatabase.Create().
				SetID(idgen.NextId()).
				SetDatabaseID(databaseID).
				SetConfigJSON(biz.EmbedOnlineRecords("", records)).
				SetTableFieldsJSON("[]").
				SetStatus(1)
			if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
				builder.SetTenantID(tenantID)
			}
			_, err = builder.Save(ctx)
			return err
		}
		return err
	}
	_, err = r.data.db.OnlineDatabase.UpdateOneID(row.ID).
		SetConfigJSON(biz.EmbedOnlineRecords(row.ConfigJSON, records)).
		Save(ctx)
	return err
}
