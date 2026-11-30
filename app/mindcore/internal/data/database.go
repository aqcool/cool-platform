package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentdatabase"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasefield"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databaserecord"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasesource"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/databasetable"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/crypto"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type databaseInfoRepo struct {
	data *Data
	log  *slog.Logger
}

func NewDatabaseRepo(data *Data, logger *slog.Logger) biz.DatabaseRepo {
	return &databaseInfoRepo{data: data, log: logger}
}

func (r *databaseInfoRepo) Save(ctx context.Context, db *biz.DatabaseEntity) (*biz.DatabaseEntity, error) {
	sourceType := databasesource.SourceTypeExternal
	if db.Type == "" || db.Type == "managed" || db.Host == "" {
		sourceType = databasesource.SourceTypeManaged
	}
	secretJSON, err := databaseSecretJSON(db, "", r.data.encryptionKey)
	if err != nil {
		return nil, err
	}
	source, err := r.data.db.DatabaseSource.Create().
		SetID(idgen.NextId()).
		SetTenantID(db.TenantID).
		SetName(db.Name).
		SetSourceType(sourceType).
		SetDriver(db.Type).
		SetDatabase(db.Database).
		SetConfigJSON(databaseConfigJSON(db)).
		SetSecretJSON(secretJSON).
		SetStatus(db.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	table, err := r.data.db.DatabaseTable.Create().
		SetID(idgen.NextId()).
		SetTenantID(db.TenantID).
		SetSourceID(source.ID).
		SetName(db.Name).
		SetPhysicalName(db.Name).
		SetDescription(db.TableDesc).
		SetRwMode(db.RwMode).
		SetRuntimeAccessDisabled(db.RuntimeAccessDisabled).
		SetExtraJSON(databaseTableExtraJSON(db)).
		SetStatus(db.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.replaceFields(ctx, db.TenantID, table.ID, db.FieldList); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, source.ID)
}

func (r *databaseInfoRepo) Update(ctx context.Context, db *biz.DatabaseEntity) (*biz.DatabaseEntity, error) {
	sourceType := databasesource.SourceTypeExternal
	if db.Type == "" || db.Type == "managed" || db.Host == "" {
		sourceType = databasesource.SourceTypeManaged
	}
	existingQuery := r.data.db.DatabaseSource.Query().Where(databasesource.IDEQ(db.ID), databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		existingQuery.Where(databasesource.TenantIDEQ(tenantID))
	}
	existingSource, err := existingQuery.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	secretJSON, err := databaseSecretJSON(db, existingSource.SecretJSON, r.data.encryptionKey)
	if err != nil {
		return nil, err
	}
	sourceUpdate := r.data.db.DatabaseSource.UpdateOneID(db.ID).Where(databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		sourceUpdate.Where(databasesource.TenantIDEQ(tenantID))
	}
	if _, err := sourceUpdate.
		SetName(db.Name).
		SetSourceType(sourceType).
		SetDriver(db.Type).
		SetDatabase(db.Database).
		SetConfigJSON(databaseConfigJSON(db)).
		SetSecretJSON(secretJSON).
		SetStatus(db.Status).
		Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	table, err := r.primaryTable(ctx, db.ID)
	if err != nil {
		return nil, err
	}
	tableUpdate := r.data.db.DatabaseTable.UpdateOneID(table.ID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		tableUpdate.Where(databasetable.TenantIDEQ(tenantID))
	}
	if _, err = tableUpdate.
		SetName(db.Name).
		SetPhysicalName(db.Name).
		SetDescription(db.TableDesc).
		SetRwMode(db.RwMode).
		SetRuntimeAccessDisabled(db.RuntimeAccessDisabled).
		SetExtraJSON(databaseTableExtraJSON(db)).
		SetStatus(db.Status).
		Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	if err := r.replaceFields(ctx, db.TenantID, table.ID, db.FieldList); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, db.ID)
}

func (r *databaseInfoRepo) FindByID(ctx context.Context, id int64) (*biz.DatabaseEntity, error) {
	query := r.data.db.DatabaseSource.Query().Where(databasesource.IDEQ(id), databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(databasesource.TenantIDEQ(tenantID))
	}
	source, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return r.composeEntity(ctx, source)
}

func (r *databaseInfoRepo) List(ctx context.Context, opts ...querybiz.ListOption) ([]*biz.DatabaseEntity, int, error) {
	o := querybiz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.DatabaseSource{ents.ApplyFilter(o.Filter), databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasesource.TenantIDEQ(tenantID))
	}
	if o.Name != "" {
		conditions = append(conditions, databasesource.NameContains(o.Name))
	}
	query := r.data.db.DatabaseSource.Query().Where(conditions...)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	sources, err := query.Order(ents.ApplyOrderBy(o.OrderBy)).Offset(o.Offset).Limit(o.Limit).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	items := make([]*biz.DatabaseEntity, 0, len(sources))
	for _, source := range sources {
		entity, err := r.composeEntity(ctx, source)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, entity)
	}
	return items, total, nil
}

func (r *databaseInfoRepo) ListByAgentID(ctx context.Context, agentID int64) ([]*biz.DatabaseEntity, error) {
	query := r.data.db.AgentDatabase.Query().Where(agentdatabase.AgentIDEQ(agentID), agentdatabase.EnabledEQ(true))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query = query.Where(agentdatabase.TenantIDEQ(tenantID))
	}
	bindings, err := query.All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*biz.DatabaseEntity, 0, len(bindings))
	seen := make(map[int64]struct{}, len(bindings))
	for _, binding := range bindings {
		if binding.SourceID == nil || *binding.SourceID <= 0 {
			continue
		}
		if _, ok := seen[*binding.SourceID]; ok {
			continue
		}
		seen[*binding.SourceID] = struct{}{}
		item, err := r.FindByID(ctx, *binding.SourceID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *databaseInfoRepo) Delete(ctx context.Context, id int64) error {
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}
	now := time.Now()
	sourceUpdate := r.data.db.DatabaseSource.UpdateOneID(id).Where(databasesource.StatusNEQ(3), databasesource.DeletedAtIsNil()).SetStatus(3).SetDeletedAt(now)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		sourceUpdate.Where(databasesource.TenantIDEQ(tenantID))
	}
	if _, err := sourceUpdate.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrResourceNotFound
		}
		return err
	}
	tablePreds := []predicate.DatabaseTable{databasetable.SourceIDEQ(id)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		tablePreds = append(tablePreds, databasetable.TenantIDEQ(tenantID))
	}
	_, err := r.data.db.DatabaseTable.Update().Where(tablePreds...).SetStatus(3).SetDeletedAt(now).Save(ctx)
	return err
}

const (
	defaultRecordQueryLimit = 1000
	recordFilterBatchSize   = 200
)

func (r *databaseInfoRepo) LoadRecords(ctx context.Context, sourceID int64) ([]*biz.DatabaseRecord, error) {
	records, _, err := r.QueryRecords(ctx, sourceID, biz.DatabaseRecordQueryOptions{
		Offset: 0,
		Limit:  defaultRecordQueryLimit,
	})
	return records, err
}

func (r *databaseInfoRepo) QueryRecords(ctx context.Context, sourceID int64, opts biz.DatabaseRecordQueryOptions) ([]*biz.DatabaseRecord, int, error) {
	table, err := r.primaryTable(ctx, sourceID)
	if err != nil {
		return nil, 0, err
	}
	recordPreds := []predicate.DatabaseRecord{databaserecord.TableIDEQ(table.ID), databaserecord.StatusEQ(1)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		recordPreds = append(recordPreds, databaserecord.TenantIDEQ(tenantID))
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = defaultRecordQueryLimit
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}
	filter := strings.ToLower(strings.TrimSpace(opts.Filter))
	baseQuery := r.data.db.DatabaseRecord.Query().Where(recordPreds...)
	if filter == "" {
		total, err := baseQuery.Clone().Count(ctx)
		if err != nil {
			return nil, 0, err
		}
		rows, err := baseQuery.
			Order(ent.Asc(databaserecord.FieldCreatedAt), ent.Asc(databaserecord.FieldID)).
			Offset(offset).
			Limit(limit).
			All(ctx)
		if err != nil {
			return nil, 0, err
		}
		records := make([]*biz.DatabaseRecord, 0, len(rows))
		for _, row := range rows {
			records = append(records, entRecordToBiz(row))
		}
		return records, total, nil
	}

	// 有关键字过滤时分批扫描并在满足分页窗口后立即停止，避免无界全表加载。
	matched := make([]*biz.DatabaseRecord, 0, limit)
	matchedTotal := 0
	scanOffset := 0
	for {
		batch, err := baseQuery.Clone().
			Order(ent.Asc(databaserecord.FieldCreatedAt), ent.Asc(databaserecord.FieldID)).
			Offset(scanOffset).
			Limit(recordFilterBatchSize).
			All(ctx)
		if err != nil {
			return nil, 0, err
		}
		if len(batch) == 0 {
			break
		}
		for _, row := range batch {
			rec := entRecordToBiz(row)
			if !databaseRecordMatchesKeyword(rec, filter) {
				continue
			}
			if matchedTotal >= offset && len(matched) < limit {
				matched = append(matched, rec)
			}
			matchedTotal++
		}
		if len(matched) >= limit || len(batch) < recordFilterBatchSize {
			break
		}
		scanOffset += len(batch)
	}
	return matched, matchedTotal, nil
}

func databaseRecordMatchesKeyword(r *biz.DatabaseRecord, filter string) bool {
	if r == nil {
		return false
	}
	if strings.Contains(strings.ToLower(r.ID), filter) {
		return true
	}
	for _, v := range r.Values {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return false
}

func (r *databaseInfoRepo) SaveRecords(ctx context.Context, sourceID int64, records []*biz.DatabaseRecord) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	if err := r.replaceRecordsTx(ctx, tx, sourceID, records); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *databaseInfoRepo) ApplyRecordChanges(ctx context.Context, sourceID int64, changes biz.DatabaseRecordChanges) ([]*biz.DatabaseRecord, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	if err := lockDatabaseSource(ctx, tx, sourceID); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	table, err := primaryDatabaseTable(ctx, tx, sourceID)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	existingRows, err := loadDatabaseRecordEntities(ctx, tx, table)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	merged, err := applyDatabaseRecordChangesIncremental(ctx, tx, table, existingRows, changes)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return merged, nil
}

func (r *databaseInfoRepo) replaceRecordsTx(ctx context.Context, tx *ent.Tx, sourceID int64, records []*biz.DatabaseRecord) error {
	if err := lockDatabaseSource(ctx, tx, sourceID); err != nil {
		return err
	}
	table, err := primaryDatabaseTable(ctx, tx, sourceID)
	if err != nil {
		return err
	}
	return replaceDatabaseRecords(ctx, tx, table, records)
}

// lockDatabaseSource serializes record replacement at the aggregate root. The
// first statement in the transaction is an UPDATE so PostgreSQL and MySQL both
// expose the latest committed record set to the reads that follow.
func lockDatabaseSource(ctx context.Context, tx *ent.Tx, sourceID int64) error {
	conditions := []predicate.DatabaseSource{
		databasesource.StatusNEQ(3),
		databasesource.DeletedAtIsNil(),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasesource.TenantIDEQ(tenantID))
	}
	_, err := tx.DatabaseSource.UpdateOneID(sourceID).
		Where(conditions...).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if ent.IsNotFound(err) {
		return biz.ErrResourceNotFound
	}
	return err
}

func primaryDatabaseTable(ctx context.Context, tx *ent.Tx, sourceID int64) (*ent.DatabaseTable, error) {
	conditions := []predicate.DatabaseTable{databasetable.SourceIDEQ(sourceID), databasetable.StatusNEQ(3), databasetable.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasetable.TenantIDEQ(tenantID))
	}
	table, err := tx.DatabaseTable.Query().Where(conditions...).Order(ent.Asc(databasetable.FieldCreatedAt)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, biz.ErrResourceNotFound
	}
	return table, err
}

func loadDatabaseRecordEntities(ctx context.Context, tx *ent.Tx, table *ent.DatabaseTable) ([]*ent.DatabaseRecord, error) {
	predicates := []predicate.DatabaseRecord{databaserecord.TableIDEQ(table.ID), databaserecord.StatusEQ(1)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, databaserecord.TenantIDEQ(tenantID))
	}
	return tx.DatabaseRecord.Query().
		Where(predicates...).
		Order(ent.Asc(databaserecord.FieldCreatedAt), ent.Asc(databaserecord.FieldID)).
		All(ctx)
}

func bizRecordToEntData(record *biz.DatabaseRecord) map[string]any {
	data := make(map[string]any, len(record.Values)+1)
	for k, v := range record.Values {
		data[k] = v
	}
	if record.ID != "" {
		data["id"] = record.ID
	}
	return data
}

// applyDatabaseRecordChangesIncremental 在事务中按记录级增量执行删除、更新与插入，
// 避免全表物理删除再逐条重写导致的写放大与未变更记录主键/创建时间丢失。
func applyDatabaseRecordChangesIncremental(
	ctx context.Context,
	tx *ent.Tx,
	table *ent.DatabaseTable,
	existingRows []*ent.DatabaseRecord,
	changes biz.DatabaseRecordChanges,
) ([]*biz.DatabaseRecord, error) {
	type recordEntry struct {
		entID  int64
		record *biz.DatabaseRecord
	}
	byID := make(map[string]*recordEntry, len(existingRows))
	order := make([]string, 0, len(existingRows)+len(changes.Add))
	for _, row := range existingRows {
		if row == nil {
			continue
		}
		rec := entRecordToBiz(row)
		if rec.ID == "" {
			continue
		}
		if _, exists := byID[rec.ID]; !exists {
			order = append(order, rec.ID)
		}
		byID[rec.ID] = &recordEntry{entID: row.ID, record: cloneDatabaseRecord(rec)}
	}

	tenantID := TenantIDFromCtx(ctx)

	// 1. 增量删除：仅删除命中的记录行。
	deleteEntIDs := make([]int64, 0, len(changes.Delete))
	for _, record := range changes.Delete {
		if record == nil || record.ID == "" {
			continue
		}
		if entry, exists := byID[record.ID]; exists {
			deleteEntIDs = append(deleteEntIDs, entry.entID)
			delete(byID, record.ID)
		}
	}
	if len(deleteEntIDs) > 0 {
		deletePreds := []predicate.DatabaseRecord{
			databaserecord.TableIDEQ(table.ID),
			databaserecord.IDIn(deleteEntIDs...),
		}
		if tenantID > 0 {
			deletePreds = append(deletePreds, databaserecord.TenantIDEQ(tenantID))
		}
		if _, err := tx.DatabaseRecord.Delete().Where(deletePreds...).Exec(ctx); err != nil {
			return nil, err
		}
	}

	upsertRecord := func(rec *biz.DatabaseRecord, entry *recordEntry) error {
		data := bizRecordToEntData(rec)
		if entry != nil {
			upd := tx.DatabaseRecord.UpdateOneID(entry.entID).
				Where(databaserecord.TableIDEQ(table.ID)).
				SetData(data)
			if tenantID > 0 {
				upd.Where(databaserecord.TenantIDEQ(tenantID))
			}
			if _, err := upd.Save(ctx); err != nil {
				return err
			}
			entry.record = cloneDatabaseRecord(rec)
			return nil
		}
		newID := idgen.NextId()
		if _, err := tx.DatabaseRecord.Create().
			SetID(newID).
			SetTenantID(table.TenantID).
			SetTableID(table.ID).
			SetData(data).
			SetStatus(1).
			Save(ctx); err != nil {
			return err
		}
		order = append(order, rec.ID)
		byID[rec.ID] = &recordEntry{entID: newID, record: cloneDatabaseRecord(rec)}
		return nil
	}

	// 2. 增量修改：仅更新变更行，不存在时按 MergeAlterValues 语义报错或插入。
	for _, record := range changes.Alter {
		if record == nil || record.ID == "" {
			continue
		}
		entry, exists := byID[record.ID]
		if changes.MergeAlterValues {
			if !exists {
				return nil, fmt.Errorf("record %q not found", record.ID)
			}
			merged := cloneDatabaseRecord(entry.record)
			for key, value := range record.Values {
				merged.Values[key] = value
			}
			merged.Values["id"] = record.ID
			if err := upsertRecord(merged, entry); err != nil {
				return nil, err
			}
			continue
		}
		if err := upsertRecord(cloneDatabaseRecord(record), entry); err != nil {
			return nil, err
		}
	}

	// 3. 增量新增：相同逻辑 ID 幂等覆盖更新，新 ID 直接插入。
	for _, record := range changes.Add {
		if record == nil || record.ID == "" {
			continue
		}
		entry := byID[record.ID]
		if err := upsertRecord(cloneDatabaseRecord(record), entry); err != nil {
			return nil, err
		}
	}

	merged := make([]*biz.DatabaseRecord, 0, len(byID))
	for _, id := range order {
		if entry, exists := byID[id]; exists {
			merged = append(merged, entry.record)
		}
	}
	return merged, nil
}

func replaceDatabaseRecords(ctx context.Context, tx *ent.Tx, table *ent.DatabaseTable, records []*biz.DatabaseRecord) error {
	deletePreds := []predicate.DatabaseRecord{databaserecord.TableIDEQ(table.ID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		deletePreds = append(deletePreds, databaserecord.TenantIDEQ(tenantID))
	}
	if _, err := tx.DatabaseRecord.Delete().Where(deletePreds...).Exec(ctx); err != nil {
		return err
	}
	tenantID := table.TenantID
	for _, record := range records {
		if record == nil {
			continue
		}
		data := make(map[string]any, len(record.Values)+1)
		for k, v := range record.Values {
			data[k] = v
		}
		if record.ID != "" {
			data["id"] = record.ID
		}
		if _, err := tx.DatabaseRecord.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetTableID(table.ID).
			SetData(data).
			SetStatus(1).
			Save(ctx); err != nil {
			return err
		}
	}
	return nil
}

func applyDatabaseRecordChanges(existing []*biz.DatabaseRecord, changes biz.DatabaseRecordChanges) ([]*biz.DatabaseRecord, error) {
	byID := make(map[string]*biz.DatabaseRecord, len(existing))
	order := make([]string, 0, len(existing)+len(changes.Add))
	for _, record := range existing {
		if record == nil || record.ID == "" {
			continue
		}
		if _, exists := byID[record.ID]; !exists {
			order = append(order, record.ID)
		}
		byID[record.ID] = cloneDatabaseRecord(record)
	}
	for _, record := range changes.Delete {
		if record == nil || record.ID == "" {
			continue
		}
		delete(byID, record.ID)
	}
	for _, record := range changes.Alter {
		if record == nil || record.ID == "" {
			continue
		}
		current, exists := byID[record.ID]
		if changes.MergeAlterValues {
			if !exists {
				return nil, fmt.Errorf("record %q not found", record.ID)
			}
			for key, value := range record.Values {
				current.Values[key] = value
			}
			current.Values["id"] = record.ID
			continue
		}
		if !exists {
			order = append(order, record.ID)
		}
		byID[record.ID] = cloneDatabaseRecord(record)
	}
	for _, record := range changes.Add {
		if record == nil || record.ID == "" {
			continue
		}
		if _, exists := byID[record.ID]; !exists {
			order = append(order, record.ID)
		}
		byID[record.ID] = cloneDatabaseRecord(record)
	}
	merged := make([]*biz.DatabaseRecord, 0, len(byID))
	for _, id := range order {
		if record, exists := byID[id]; exists {
			merged = append(merged, record)
		}
	}
	return merged, nil
}

func cloneDatabaseRecord(record *biz.DatabaseRecord) *biz.DatabaseRecord {
	values := make(map[string]string, len(record.Values))
	for key, value := range record.Values {
		values[key] = value
	}
	return &biz.DatabaseRecord{ID: record.ID, Values: values}
}

func (r *databaseInfoRepo) RecordQuery(ctx context.Context, audit *biz.DatabaseQueryAudit) (int64, error) {
	if audit == nil || audit.SourceID <= 0 {
		return 0, nil
	}
	tableID := audit.TableID
	if tableID <= 0 {
		if table, err := r.primaryTable(ctx, audit.SourceID); err == nil && table != nil {
			tableID = table.ID
		}
	}
	status := audit.Status
	if status == 0 {
		status = 1
	}
	builder := r.data.db.DatabaseQueryLog.Create().
		SetID(idgen.NextId()).
		SetSourceID(audit.SourceID).
		SetTableID(tableID).
		SetOperation(audit.Operation).
		SetQuery(audit.Query).
		SetInputJSON(audit.InputJSON).
		SetOutputJSON(audit.OutputJSON).
		SetStatus(status).
		SetErrorCode(audit.ErrorCode).
		SetErrorMessage(audit.ErrorMessage).
		SetDurationMs(audit.DurationMs)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if audit.AgentID > 0 {
		builder.SetAgentID(audit.AgentID)
	}
	if audit.WorkflowID > 0 {
		builder.SetWorkflowID(audit.WorkflowID)
	}
	if audit.ExecutionID > 0 {
		builder.SetExecutionID(audit.ExecutionID)
	}
	log, err := builder.Save(ctx)
	if ent.IsConstraintError(err) {
		return 0, fmt.Errorf("record database query log: %w", err)
	}
	if err != nil {
		return 0, err
	}
	return log.ID, nil
}

func (r *databaseInfoRepo) primaryTable(ctx context.Context, sourceID int64) (*ent.DatabaseTable, error) {
	conditions := []predicate.DatabaseTable{databasetable.SourceIDEQ(sourceID), databasetable.StatusNEQ(3), databasetable.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, databasetable.TenantIDEQ(tenantID))
	}
	table, err := r.data.db.DatabaseTable.Query().
		Where(conditions...).
		Order(ent.Asc(databasetable.FieldCreatedAt)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrResourceNotFound
		}
		return nil, err
	}
	return table, nil
}

func (r *databaseInfoRepo) composeEntity(ctx context.Context, source *ent.DatabaseSource) (*biz.DatabaseEntity, error) {
	table, err := r.primaryTable(ctx, source.ID)
	if err != nil {
		return nil, err
	}
	fieldPreds := []predicate.DatabaseField{databasefield.TableIDEQ(table.ID), databasefield.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		fieldPreds = append(fieldPreds, databasefield.TenantIDEQ(tenantID))
	}
	fields, err := r.data.db.DatabaseField.Query().
		Where(fieldPreds...).
		Order(ent.Asc(databasefield.FieldSort)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	recordPreds := []predicate.DatabaseRecord{databaserecord.TableIDEQ(table.ID), databaserecord.StatusEQ(1)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		recordPreds = append(recordPreds, databaserecord.TenantIDEQ(tenantID))
	}
	count, err := r.data.db.DatabaseRecord.Query().
		Where(recordPreds...).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	entity := &biz.DatabaseEntity{
		ID:                    source.ID,
		TenantID:              source.TenantID,
		TableID:               table.ID,
		Name:                  source.Name,
		Type:                  source.Driver,
		Database:              source.Database,
		Status:                source.Status,
		TableDesc:             table.Description,
		RwMode:                table.RwMode,
		RuntimeAccessDisabled: table.RuntimeAccessDisabled,
		FieldList:             entFieldsToBiz(fields),
		RecordCount:           count,
		CreatedAt:             source.CreatedAt,
		UpdatedAt:             source.UpdatedAt,
	}
	if err := applyDatabaseConfig(entity, source.ConfigJSON, source.SecretJSON, table.ExtraJSON, r.data.encryptionKey); err != nil {
		return nil, err
	}
	if entity.Type == "" {
		entity.Type = string(source.SourceType)
	}
	return entity, nil
}

func (r *databaseInfoRepo) replaceFields(ctx context.Context, tenantID, tableID int64, fields []*biz.DatabaseField) error {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	if _, err := tx.DatabaseField.Delete().Where(databasefield.TableIDEQ(tableID)).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	for i, field := range fields {
		if field == nil {
			continue
		}
		fieldType := strconv.Itoa(int(field.Type))
		if _, err := tx.DatabaseField.Create().
			SetID(idgen.NextId()).
			SetTenantID(tenantID).
			SetTableID(tableID).
			SetName(field.Name).
			SetType(fieldType).
			SetDescription(field.Desc).
			SetRequired(field.MustRequired).
			SetWritable(!field.IsSystemField).
			SetIndexed(field.IsSystemField).
			SetOptionsJSON(fmt.Sprintf(`{"legacy_id":%d,"system":%t}`, field.ID, field.IsSystemField)).
			SetSort(i).
			Save(ctx); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func entFieldsToBiz(fields []*ent.DatabaseField) []*biz.DatabaseField {
	out := make([]*biz.DatabaseField, 0, len(fields))
	for _, field := range fields {
		if field == nil {
			continue
		}
		var opts struct {
			LegacyID int64 `json:"legacy_id"`
			System   bool  `json:"system"`
		}
		_ = json.Unmarshal([]byte(field.OptionsJSON), &opts)
		fieldType, _ := strconv.Atoi(field.Type)
		id := opts.LegacyID
		if id == 0 {
			id = field.ID
		}
		out = append(out, &biz.DatabaseField{
			ID:            id,
			Name:          field.Name,
			Desc:          field.Description,
			Type:          biz.DatabaseFieldType(fieldType),
			MustRequired:  field.Required,
			IsSystemField: opts.System || !field.Writable,
		})
	}
	return out
}

func entRecordToBiz(row *ent.DatabaseRecord) *biz.DatabaseRecord {
	values := make(map[string]string, len(row.Data))
	id := strconv.FormatInt(row.ID, 10)
	for k, v := range row.Data {
		if k == "id" {
			id = fmt.Sprint(v)
			continue
		}
		values[k] = fmt.Sprint(v)
	}
	return &biz.DatabaseRecord{ID: id, Values: values}
}

func databaseConfigJSON(db *biz.DatabaseEntity) string {
	b, _ := json.Marshal(map[string]any{
		"host": db.Host,
		"port": db.Port,
	})
	return string(b)
}

const encryptedSecretPrefix = "enc:v1:"

var sensitiveJSONSecretKeys = map[string]struct{}{
	"password":            {},
	"service_token":       {},
	"client_secret":       {},
	"oauth_client_secret": {},
	"api_key":             {},
	"secret":              {},
	"token":               {},
	"access_token":        {},
	"refresh_token":       {},
}

// encryptSecretValue 使用 AES-256-GCM 加密敏感字段并附加版本前缀，便于区分历史明文。
func encryptSecretValue(plaintext string, key []byte) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if strings.HasPrefix(plaintext, encryptedSecretPrefix) {
		return plaintext, nil
	}
	encrypted, err := crypto.Encrypt(plaintext, key)
	if err != nil {
		return "", err
	}
	return encryptedSecretPrefix + encrypted, nil
}

// decryptSecretValue 解密带版本前缀的密文；历史未加密明文原样兼容返回。
func decryptSecretValue(stored string, key []byte) (string, error) {
	if stored == "" {
		return "", nil
	}
	if !strings.HasPrefix(stored, encryptedSecretPrefix) {
		return stored, nil
	}
	return crypto.Decrypt(strings.TrimPrefix(stored, encryptedSecretPrefix), key)
}

func encryptJSONSecrets(raw string, key []byte) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw, nil
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return raw, nil
	}
	if err := transformJSONSecrets(payload, key, true); err != nil {
		return "", err
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decryptJSONSecrets(raw string, key []byte) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return raw, nil
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		return raw, nil
	}
	if err := transformJSONSecrets(payload, key, false); err != nil {
		return "", err
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func transformJSONSecrets(m map[string]any, key []byte, encrypt bool) error {
	for k, v := range m {
		switch val := v.(type) {
		case map[string]any:
			if err := transformJSONSecrets(val, key, encrypt); err != nil {
				return err
			}
		case string:
			if _, sensitive := sensitiveJSONSecretKeys[strings.ToLower(strings.TrimSpace(k))]; !sensitive || val == "" {
				continue
			}
			var (
				out string
				err error
			)
			if encrypt {
				out, err = encryptSecretValue(val, key)
			} else {
				out, err = decryptSecretValue(val, key)
			}
			if err != nil {
				return err
			}
			m[k] = out
		}
	}
	return nil
}

func databaseSecretJSON(db *biz.DatabaseEntity, existingSecretJSON string, encryptionKey []byte) (string, error) {
	storedPassword := ""
	if db.Password != "" {
		var err error
		storedPassword, err = encryptSecretValue(db.Password, encryptionKey)
		if err != nil {
			return "", fmt.Errorf("encrypt database password: %w", err)
		}
	} else if existingSecretJSON != "" {
		var existing struct {
			Password string `json:"password"`
		}
		_ = json.Unmarshal([]byte(existingSecretJSON), &existing)
		if existing.Password != "" {
			if strings.HasPrefix(existing.Password, encryptedSecretPrefix) {
				storedPassword = existing.Password
			} else {
				var err error
				storedPassword, err = encryptSecretValue(existing.Password, encryptionKey)
				if err != nil {
					return "", fmt.Errorf("encrypt existing database password: %w", err)
				}
			}
		}
	}
	b, err := json.Marshal(map[string]any{
		"username": db.Username,
		"password": storedPassword,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func databaseTableExtraJSON(db *biz.DatabaseEntity) string {
	b, _ := json.Marshal(map[string]any{
		"icon_uri": db.IconURI,
	})
	return string(b)
}

func applyDatabaseConfig(db *biz.DatabaseEntity, configJSON, secretJSON, extraJSON string, encryptionKey []byte) error {
	var cfg struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	}
	_ = json.Unmarshal([]byte(configJSON), &cfg)
	db.Host = cfg.Host
	db.Port = cfg.Port
	var secret struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	_ = json.Unmarshal([]byte(secretJSON), &secret)
	db.Username = secret.Username
	password, err := decryptSecretValue(secret.Password, encryptionKey)
	if err != nil {
		return fmt.Errorf("decrypt database password: %w", err)
	}
	db.Password = password
	var extra struct {
		IconURI string `json:"icon_uri"`
	}
	_ = json.Unmarshal([]byte(extraJSON), &extra)
	db.IconURI = extra.IconURI
	return nil
}
