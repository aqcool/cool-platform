package data

import (
	"context"
	"strings"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgeitem"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/yitter/idgenerator-go/idgen"
)

type knowledgeRepo struct{ data *Data }

func NewKnowledgeRepo(data *Data) *knowledgeRepo { return &knowledgeRepo{data: data} }

func pageBounds(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return (page - 1) * pageSize, pageSize
}

func (r *knowledgeRepo) FindByID(ctx context.Context, id int64) (*ent.Knowledge, error) {
	predicates := []predicate.Knowledge{knowledge.IDEQ(id), knowledge.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, knowledge.TenantIDEQ(tenantID))
	}
	po, err := r.data.db.Knowledge.Query().Where(predicates...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrKnowledgeNotFound
	}
	return po, err
}

func (r *knowledgeRepo) ListKnowledges(ctx context.Context, query knowledgebiz.KnowledgeListQuery) ([]*ent.Knowledge, int, error) {
	predicates := []predicate.Knowledge{knowledge.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, knowledge.TenantIDEQ(tenantID))
	}
	if query.OwnerID > 0 {
		predicates = append(predicates, knowledge.OwnerIDEQ(query.OwnerID))
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		predicates = append(predicates, knowledge.NameContainsFold(keyword))
	}
	if query.Type != "" {
		predicates = append(predicates, knowledge.TypeEQ(knowledge.Type(query.Type)))
	}
	if query.Status != "" {
		predicates = append(predicates, knowledge.StatusEQ(knowledge.Status(query.Status)))
	}
	q := r.data.db.Knowledge.Query().Where(predicates...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	offset, limit := pageBounds(query.Page, query.PageSize)
	order := knowledge.ByUpdatedAt(entsql.OrderDesc())
	if query.OrderBy == "created_at" {
		order = knowledge.ByCreatedAt()
	}
	items, err := q.Order(order).Offset(offset).Limit(limit).All(ctx)
	return items, total, err
}

func (r *knowledgeRepo) CreateKnowledge(ctx context.Context, po *ent.Knowledge) (*ent.Knowledge, error) {
	builder := r.data.db.Knowledge.Create().SetID(idgen.NextId()).SetName(po.Name).SetType(po.Type).
		SetStatus(po.Status).SetOwnerID(po.OwnerID).SetCreatorID(po.CreatorID).SetIconURI(po.IconURI).
		SetProcessingConfig(po.ProcessingConfig).SetModelBindings(po.ModelBindings).SetMetadataSchema(po.MetadataSchema)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else {
		builder.SetTenantID(po.TenantID)
	}
	return builder.Save(ctx)
}

func (r *knowledgeRepo) UpdateKnowledge(ctx context.Context, po *ent.Knowledge) (*ent.Knowledge, error) {
	builder := r.data.db.Knowledge.UpdateOneID(po.ID).Where(knowledge.DeletedAtIsNil()).
		SetName(po.Name).SetType(po.Type).SetStatus(po.Status).SetIconURI(po.IconURI).
		SetProcessingConfig(po.ProcessingConfig).SetModelBindings(po.ModelBindings).SetMetadataSchema(po.MetadataSchema)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(knowledge.TenantIDEQ(tenantID))
	}
	updated, err := builder.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrKnowledgeNotFound
	}
	return updated, err
}

func (r *knowledgeRepo) DeleteKnowledge(ctx context.Context, id int64) error {
	if _, err := r.FindByID(ctx, id); err != nil {
		return err
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	chunkPredicates := []predicate.Chunk{chunk.KnowledgeIDEQ(id)}
	itemPredicates := []predicate.KnowledgeItem{knowledgeitem.KnowledgeIDEQ(id), knowledgeitem.DeletedAtIsNil()}
	knowledgePredicates := []predicate.Knowledge{knowledge.IDEQ(id), knowledge.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		chunkPredicates = append(chunkPredicates, chunk.TenantIDEQ(tenantID))
		itemPredicates = append(itemPredicates, knowledgeitem.TenantIDEQ(tenantID))
		knowledgePredicates = append(knowledgePredicates, knowledge.TenantIDEQ(tenantID))
	}
	if _, err = tx.Chunk.Delete().Where(chunkPredicates...).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err = tx.KnowledgeItem.Update().Where(itemPredicates...).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err = tx.Knowledge.Update().Where(knowledgePredicates...).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *knowledgeRepo) CountItems(ctx context.Context, knowledgeID int64) (int, error) {
	predicates := []predicate.KnowledgeItem{knowledgeitem.KnowledgeIDEQ(knowledgeID), knowledgeitem.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, knowledgeitem.TenantIDEQ(tenantID))
	}
	return r.data.db.KnowledgeItem.Query().Where(predicates...).Count(ctx)
}

func (r *knowledgeRepo) CountChunks(ctx context.Context, knowledgeID int64) (int, error) {
	predicates := []predicate.Chunk{chunk.KnowledgeIDEQ(knowledgeID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, chunk.TenantIDEQ(tenantID))
	}
	return r.data.db.Chunk.Query().Where(predicates...).Count(ctx)
}

func (r *knowledgeRepo) FindItemByID(ctx context.Context, knowledgeID, itemID int64) (*ent.KnowledgeItem, error) {
	predicates := []predicate.KnowledgeItem{knowledgeitem.IDEQ(itemID), knowledgeitem.KnowledgeIDEQ(knowledgeID), knowledgeitem.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, knowledgeitem.TenantIDEQ(tenantID))
	}
	po, err := r.data.db.KnowledgeItem.Query().Where(predicates...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrKnowledgeItemNotFound
	}
	return po, err
}

func (r *knowledgeRepo) ListItems(ctx context.Context, query knowledgebiz.KnowledgeItemListQuery) ([]*ent.KnowledgeItem, int, error) {
	if _, err := r.FindByID(ctx, query.KnowledgeID); err != nil {
		return nil, 0, err
	}
	predicates := []predicate.KnowledgeItem{knowledgeitem.KnowledgeIDEQ(query.KnowledgeID), knowledgeitem.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, knowledgeitem.TenantIDEQ(tenantID))
	}
	if keyword := strings.TrimSpace(query.Keyword); keyword != "" {
		predicates = append(predicates, knowledgeitem.Or(knowledgeitem.TitleContainsFold(keyword), knowledgeitem.ContentContainsFold(keyword)))
	}
	if query.Kind != "" {
		predicates = append(predicates, knowledgeitem.KindEQ(knowledgeitem.Kind(query.Kind)))
	}
	if query.Status != "" {
		predicates = append(predicates, knowledgeitem.StatusEQ(knowledgeitem.Status(query.Status)))
	}
	if query.RootOnly {
		predicates = append(predicates, knowledgeitem.ParentIDIsNil())
	} else if query.ParentID != nil {
		predicates = append(predicates, knowledgeitem.ParentIDEQ(*query.ParentID))
	}
	q := r.data.db.KnowledgeItem.Query().Where(predicates...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	offset, limit := pageBounds(query.Page, query.PageSize)
	order := knowledgeitem.ByUpdatedAt(entsql.OrderDesc())
	if query.OrderBy == "sort_order" {
		order = knowledgeitem.BySortOrder()
	}
	items, err := q.Order(order).Offset(offset).Limit(limit).All(ctx)
	return items, total, err
}

func (r *knowledgeRepo) CreateItem(ctx context.Context, po *ent.KnowledgeItem) (*ent.KnowledgeItem, error) {
	if _, err := r.FindByID(ctx, po.KnowledgeID); err != nil {
		return nil, err
	}
	builder := r.data.db.KnowledgeItem.Create().SetID(idgen.NextId()).SetKnowledgeID(po.KnowledgeID).SetKind(po.Kind).
		SetTitle(po.Title).SetContent(po.Content).SetSlug(po.Slug).SetSortOrder(po.SortOrder).SetSourceURI(po.SourceURI).
		SetObjectKey(po.ObjectKey).SetMimeType(po.MimeType).SetSizeBytes(po.SizeBytes).SetContentHash(po.ContentHash).
		SetMediaInfo(po.MediaInfo).SetArtifacts(po.Artifacts).SetCustomMetadata(po.CustomMetadata).SetSourceRefs(po.SourceRefs).
		SetStatus(po.Status).SetHatchetRunID(po.HatchetRunID).SetFailReason(po.FailReason).SetCreatorID(po.CreatorID)
	if po.ParentID != nil {
		builder.SetParentID(*po.ParentID)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else {
		builder.SetTenantID(po.TenantID)
	}
	return builder.Save(ctx)
}

func (r *knowledgeRepo) UpdateItem(ctx context.Context, po *ent.KnowledgeItem) (*ent.KnowledgeItem, error) {
	builder := r.data.db.KnowledgeItem.UpdateOneID(po.ID).Where(knowledgeitem.KnowledgeIDEQ(po.KnowledgeID), knowledgeitem.DeletedAtIsNil()).
		SetTitle(po.Title).SetContent(po.Content).SetSlug(po.Slug).SetSortOrder(po.SortOrder).SetSourceURI(po.SourceURI).
		SetObjectKey(po.ObjectKey).SetMimeType(po.MimeType).SetSizeBytes(po.SizeBytes).SetContentHash(po.ContentHash).
		SetMediaInfo(po.MediaInfo).SetArtifacts(po.Artifacts).SetCustomMetadata(po.CustomMetadata).SetSourceRefs(po.SourceRefs).
		SetStatus(po.Status).SetHatchetRunID(po.HatchetRunID).SetFailReason(po.FailReason)
	if po.ParentID != nil {
		builder.SetParentID(*po.ParentID)
	} else {
		builder.ClearParentID()
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(knowledgeitem.TenantIDEQ(tenantID))
	}
	updated, err := builder.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrKnowledgeItemNotFound
	}
	return updated, err
}

func (r *knowledgeRepo) DeleteItem(ctx context.Context, knowledgeID, itemID int64) error {
	if _, err := r.FindItemByID(ctx, knowledgeID, itemID); err != nil {
		return err
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	chunkPredicates := []predicate.Chunk{chunk.KnowledgeIDEQ(knowledgeID), chunk.ItemIDEQ(itemID)}
	itemPredicates := []predicate.KnowledgeItem{knowledgeitem.IDEQ(itemID), knowledgeitem.KnowledgeIDEQ(knowledgeID), knowledgeitem.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		chunkPredicates = append(chunkPredicates, chunk.TenantIDEQ(tenantID))
		itemPredicates = append(itemPredicates, knowledgeitem.TenantIDEQ(tenantID))
	}
	if _, err = tx.Chunk.Delete().Where(chunkPredicates...).Exec(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if _, err = tx.KnowledgeItem.Update().Where(itemPredicates...).SetDeletedAt(time.Now()).Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (r *knowledgeRepo) CountItemChunks(ctx context.Context, itemID int64) (int, error) {
	predicates := []predicate.Chunk{chunk.ItemIDEQ(itemID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, chunk.TenantIDEQ(tenantID))
	}
	return r.data.db.Chunk.Query().Where(predicates...).Count(ctx)
}

func (r *knowledgeRepo) FindChunkByID(ctx context.Context, knowledgeID, chunkID int64) (*ent.Chunk, error) {
	predicates := []predicate.Chunk{chunk.IDEQ(chunkID), chunk.KnowledgeIDEQ(knowledgeID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, chunk.TenantIDEQ(tenantID))
	}
	po, err := r.data.db.Chunk.Query().Where(predicates...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrChunkNotFound
	}
	return po, err
}

func (r *knowledgeRepo) ListChunks(ctx context.Context, query knowledgebiz.KnowledgeChunkListQuery) ([]*ent.Chunk, int, error) {
	if _, err := r.FindItemByID(ctx, query.KnowledgeID, query.ItemID); err != nil {
		return nil, 0, err
	}
	predicates := []predicate.Chunk{chunk.KnowledgeIDEQ(query.KnowledgeID), chunk.ItemIDEQ(query.ItemID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, chunk.TenantIDEQ(tenantID))
	}
	if query.RootOnly {
		predicates = append(predicates, chunk.ParentIDIsNil())
	} else if query.ParentID != nil {
		predicates = append(predicates, chunk.ParentIDEQ(*query.ParentID))
	}
	q := r.data.db.Chunk.Query().Where(predicates...)
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	offset, limit := pageBounds(query.Page, query.PageSize)
	items, err := q.Order(chunk.BySequence()).Offset(offset).Limit(limit).All(ctx)
	return items, total, err
}

func (r *knowledgeRepo) CreateChunk(ctx context.Context, po *ent.Chunk) (*ent.Chunk, error) {
	if _, err := r.FindItemByID(ctx, po.KnowledgeID, po.ItemID); err != nil {
		return nil, err
	}
	projectChunkTimeline(po)
	builder := r.data.db.Chunk.Create().SetID(idgen.NextId()).SetKnowledgeID(po.KnowledgeID).SetItemID(po.ItemID).
		SetKind(po.Kind).SetSequence(po.Sequence).SetContent(po.Content).SetEmbeddingContent(po.EmbeddingContent).
		SetTokenCount(po.TokenCount).SetContentHash(po.ContentHash).SetLocator(po.Locator).SetMetadata(po.Metadata).
		SetArtifacts(po.Artifacts).SetEnabled(po.Enabled).SetStatus(po.Status).SetFailReason(po.FailReason).
		SetHitCount(po.HitCount).SetCreatorID(po.CreatorID).
		SetNillableTimelineStartMs(po.TimelineStartMs).SetNillableTimelineEndMs(po.TimelineEndMs)
	if po.ParentID != nil {
		builder.SetParentID(*po.ParentID)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	} else {
		builder.SetTenantID(po.TenantID)
	}
	return builder.Save(ctx)
}

func (r *knowledgeRepo) CreateChunks(ctx context.Context, items []*ent.Chunk) error {
	if len(items) == 0 {
		return nil
	}
	builders := make([]*ent.ChunkCreate, 0, len(items))
	for _, po := range items {
		projectChunkTimeline(po)
		if po.ID == 0 {
			po.ID = idgen.NextId()
		}
		builder := r.data.db.Chunk.Create().SetID(po.ID).SetKnowledgeID(po.KnowledgeID).SetItemID(po.ItemID).
			SetKind(po.Kind).SetSequence(po.Sequence).SetContent(po.Content).SetEmbeddingContent(po.EmbeddingContent).
			SetTokenCount(po.TokenCount).SetContentHash(po.ContentHash).SetLocator(po.Locator).SetMetadata(po.Metadata).
			SetArtifacts(po.Artifacts).SetEnabled(po.Enabled).SetStatus(po.Status).SetFailReason(po.FailReason).
			SetHitCount(po.HitCount).SetCreatorID(po.CreatorID).
			SetNillableTimelineStartMs(po.TimelineStartMs).SetNillableTimelineEndMs(po.TimelineEndMs)
		if po.ParentID != nil {
			builder.SetParentID(*po.ParentID)
		}
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		} else {
			builder.SetTenantID(po.TenantID)
		}
		builders = append(builders, builder)
	}
	_, err := r.data.db.Chunk.CreateBulk(builders...).Save(ctx)
	return err
}

func (r *knowledgeRepo) UpdateChunk(ctx context.Context, po *ent.Chunk) (*ent.Chunk, error) {
	projectChunkTimeline(po)
	builder := r.data.db.Chunk.UpdateOneID(po.ID).Where(chunk.KnowledgeIDEQ(po.KnowledgeID)).SetKind(po.Kind).
		SetSequence(po.Sequence).SetContent(po.Content).SetEmbeddingContent(po.EmbeddingContent).SetTokenCount(po.TokenCount).
		SetContentHash(po.ContentHash).SetLocator(po.Locator).SetMetadata(po.Metadata).SetArtifacts(po.Artifacts).
		SetEnabled(po.Enabled).SetStatus(po.Status).SetFailReason(po.FailReason).SetHitCount(po.HitCount)
	if po.ParentID != nil {
		builder.SetParentID(*po.ParentID)
	} else {
		builder.ClearParentID()
	}
	if po.TimelineStartMs != nil && po.TimelineEndMs != nil {
		builder.SetTimelineStartMs(*po.TimelineStartMs).SetTimelineEndMs(*po.TimelineEndMs)
	} else {
		builder.ClearTimelineStartMs().ClearTimelineEndMs()
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.Where(chunk.TenantIDEQ(tenantID))
	}
	updated, err := builder.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, knowledgebiz.ErrChunkNotFound
	}
	return updated, err
}

func projectChunkTimeline(po *ent.Chunk) {
	if po == nil {
		return
	}
	startMS, endMS, ok := chunkTimeline(po.Locator)
	if !ok {
		po.TimelineStartMs = nil
		po.TimelineEndMs = nil
		return
	}
	po.TimelineStartMs = &startMS
	po.TimelineEndMs = &endMS
}

func (r *knowledgeRepo) DeleteChunk(ctx context.Context, knowledgeID, chunkID int64) error {
	predicates := []predicate.Chunk{chunk.IDEQ(chunkID), chunk.KnowledgeIDEQ(knowledgeID)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		predicates = append(predicates, chunk.TenantIDEQ(tenantID))
	}
	count, err := r.data.db.Chunk.Delete().Where(predicates...).Exec(ctx)
	if err == nil && count == 0 {
		return knowledgebiz.ErrChunkNotFound
	}
	return err
}
