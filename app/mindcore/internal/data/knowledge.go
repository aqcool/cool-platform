package data

import (
	"context"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/chunk"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgedocument"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledgedocumentreview"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/go-kratos/aip-go/ents"
	"github.com/yitter/idgenerator-go/idgen"
)

type knowledgeRepo struct {
	data *Data
}

// NewKnowledgeRepo creates a new KnowledgeRepo instance.
func NewKnowledgeRepo(data *Data) biz.KnowledgeRepo {
	return &knowledgeRepo{data: data}
}

// Knowledge methods

func (r *knowledgeRepo) FindByID(ctx context.Context, id int64) (*ent.Knowledge, error) {
	var po *ent.Knowledge
	var err error
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		po, err = r.data.db.Knowledge.Query().
			Where(knowledge.IDEQ(id), knowledge.TenantIDEQ(tenantID)).
			Only(ctx)
	} else {
		po, err = r.data.db.Knowledge.Get(ctx, id)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrKnowledgeNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) ListKnowledges(ctx context.Context, opts ...biz.ListOption) ([]*ent.Knowledge, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Knowledge{ents.ApplyFilter(o.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, knowledge.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Knowledge.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *knowledgeRepo) CountKnowledges(ctx context.Context, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Knowledge{ents.ApplyFilter(opts.Filter)}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, knowledge.TenantIDEQ(tenantID))
	}
	return r.data.db.Knowledge.Query().Where(conditions...).Count(ctx)
}

func (r *knowledgeRepo) CreateKnowledge(ctx context.Context, k *ent.Knowledge) (*ent.Knowledge, error) {
	builder := r.data.db.Knowledge.Create().
		SetID(idgen.NextId()).
		SetName(k.Name).
		SetOwnerID(k.OwnerID)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if k.Description != "" {
		builder.SetDescription(k.Description)
	}
	if k.FormatType != 0 {
		builder.SetFormatType(k.FormatType)
	}
	if k.IconURI != "" {
		builder.SetIconURI(k.IconURI)
	}
	if k.EmbeddingModel != "" {
		builder.SetEmbeddingModel(k.EmbeddingModel)
	}
	if k.SummaryModel != "" {
		builder.SetSummaryModel(k.SummaryModel)
	}
	if k.ExtraConfig != "" {
		builder.SetExtraConfig(k.ExtraConfig)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) UpdateKnowledge(ctx context.Context, k *ent.Knowledge) (*ent.Knowledge, error) {
	builder := r.data.db.Knowledge.UpdateOneID(k.ID).
		SetName(k.Name)
	if k.Description != "" {
		builder.SetDescription(k.Description)
	}
	if k.IconURI != "" {
		builder.SetIconURI(k.IconURI)
	}
	if k.EmbeddingModel != "" {
		builder.SetEmbeddingModel(k.EmbeddingModel)
	}
	if k.SummaryModel != "" {
		builder.SetSummaryModel(k.SummaryModel)
	}
	if k.ExtraConfig != "" {
		builder.SetExtraConfig(k.ExtraConfig)
	}
	if k.Status > 0 {
		builder.SetStatus(k.Status)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) DeleteKnowledge(ctx context.Context, id int64) error {
	return r.data.db.Knowledge.UpdateOneID(id).SetStatus(3).Exec(ctx) // 3=已删除
}

// Document methods

func (r *knowledgeRepo) FindDocumentByID(ctx context.Context, id int64) (*ent.KnowledgeDocument, error) {
	po, err := r.data.db.KnowledgeDocument.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDocumentNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) ListDocuments(ctx context.Context, knowledgeID int64, opts ...biz.ListOption) ([]*ent.KnowledgeDocument, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.KnowledgeDocument{
		knowledgedocument.KnowledgeIDEQ(knowledgeID),
		ents.ApplyFilter(o.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, knowledgedocument.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.KnowledgeDocument.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *knowledgeRepo) CountDocuments(ctx context.Context, knowledgeID int64, opts biz.ListOptions) (int, error) {
	conditions := []predicate.KnowledgeDocument{
		knowledgedocument.KnowledgeIDEQ(knowledgeID),
		ents.ApplyFilter(opts.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, knowledgedocument.TenantIDEQ(tenantID))
	}
	return r.data.db.KnowledgeDocument.Query().Where(conditions...).Count(ctx)
}

func (r *knowledgeRepo) CreateDocument(ctx context.Context, d *ent.KnowledgeDocument) (*ent.KnowledgeDocument, error) {
	builder := r.data.db.KnowledgeDocument.Create().
		SetID(idgen.NextId()).
		SetKnowledgeID(d.KnowledgeID).
		SetName(d.Name)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		builder.SetTenantID(tenantID)
	}
	if d.SourceURI != "" {
		builder.SetSourceURI(d.SourceURI)
	}
	if d.MimeType != "" {
		builder.SetMimeType(d.MimeType)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) UpdateDocument(ctx context.Context, d *ent.KnowledgeDocument) (*ent.KnowledgeDocument, error) {
	builder := r.data.db.KnowledgeDocument.UpdateOneID(d.ID)
	if d.Name != "" {
		builder.SetName(d.Name)
	}
	if d.SourceURI != "" {
		builder.SetSourceURI(d.SourceURI)
	}
	if d.MimeType != "" {
		builder.SetMimeType(d.MimeType)
	}
	if d.Status > 0 {
		builder.SetStatus(d.Status)
	}
	builder.SetParseStatus(d.ParseStatus)
	builder.SetChunkCount(d.ChunkCount)
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) DeleteDocument(ctx context.Context, knowledgeID, documentID int64) error {
	return r.data.db.KnowledgeDocument.UpdateOneID(documentID).
		SetStatus(2). // 2=已删除
		Exec(ctx)
}

// Chunk methods

func (r *knowledgeRepo) FindChunkByID(ctx context.Context, id int64) (*ent.Chunk, error) {
	po, err := r.data.db.Chunk.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrChunkNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) ListChunks(ctx context.Context, documentID int64, opts ...biz.ListOption) ([]*ent.Chunk, error) {
	o := biz.ListOptions{Limit: 20}
	for _, opt := range opts {
		opt(&o)
	}
	conditions := []predicate.Chunk{
		chunk.DocumentIDEQ(documentID),
		ents.ApplyFilter(o.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, chunk.TenantIDEQ(tenantID))
	}
	pos, err := r.data.db.Chunk.Query().
		Where(conditions...).
		Order(ents.ApplyOrderBy(o.OrderBy)).
		Offset(o.Offset).
		Limit(o.Limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *knowledgeRepo) CountChunks(ctx context.Context, documentID int64, opts biz.ListOptions) (int, error) {
	conditions := []predicate.Chunk{
		chunk.DocumentIDEQ(documentID),
		ents.ApplyFilter(opts.Filter),
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, chunk.TenantIDEQ(tenantID))
	}
	return r.data.db.Chunk.Query().Where(conditions...).Count(ctx)
}

func (r *knowledgeRepo) UpdateChunk(ctx context.Context, c *ent.Chunk) (*ent.Chunk, error) {
	builder := r.data.db.Chunk.UpdateOneID(c.ID)
	if c.Content != "" {
		builder.SetContent(c.Content)
	}
	if c.MetadataJSON != "" {
		builder.SetMetadataJSON(c.MetadataJSON)
	}
	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) CreateChunks(ctx context.Context, chunks []*ent.Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	builders := make([]*ent.ChunkCreate, 0, len(chunks))
	for _, c := range chunks {
		builder := r.data.db.Chunk.Create().
			SetID(idgen.NextId()).
			SetDocumentID(c.DocumentID).
			SetContent(c.Content)
		if c.KnowledgeID > 0 {
			builder.SetKnowledgeID(c.KnowledgeID)
		}
		if c.TenantID > 0 {
			builder.SetTenantID(c.TenantID)
		} else if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			builder.SetTenantID(tenantID)
		}
		builder.SetSequence(c.Sequence)
		if c.MetadataJSON != "" {
			builder.SetMetadataJSON(c.MetadataJSON)
		}
		builders = append(builders, builder)
	}
	_, err := r.data.db.Chunk.CreateBulk(builders...).Save(ctx)
	return err
}

func (r *knowledgeRepo) SearchByKeyword(ctx context.Context, knowledgeID int64, query string, topK int) ([]*ent.Chunk, error) {
	if topK <= 0 {
		topK = 5
	}
	docIDs, err := r.data.db.KnowledgeDocument.Query().
		Where(
			knowledgedocument.KnowledgeIDEQ(knowledgeID),
		).
		IDs(ctx)
	if err != nil {
		return nil, err
	}
	if len(docIDs) == 0 {
		return nil, nil
	}

	pos, err := r.data.db.Chunk.Query().
		Where(
			chunk.DocumentIDIn(docIDs...),
			chunk.ContentContains(query),
		).
		Limit(topK).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return pos, nil
}

func (r *knowledgeRepo) UpdateEmbeddingStatus(ctx context.Context, chunkID int64, status int32) error {
	_, err := r.data.db.Chunk.UpdateOneID(chunkID).
		SetEmbeddingStatus(status).
		Save(ctx)
	return err
}

// DocumentReview methods

func (r *knowledgeRepo) CreateDocumentReview(ctx context.Context, review *ent.KnowledgeDocumentReview) (*ent.KnowledgeDocumentReview, error) {
	po, err := r.data.db.KnowledgeDocumentReview.Create().
		SetID(idgen.NextId()).
		SetDocumentID(review.DocumentID).
		SetReviewerID(review.ReviewerID).
		SetStatus(review.Status).
		SetComments(review.Comments).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) FindDocumentReviewByDocumentID(ctx context.Context, documentID int64) (*ent.KnowledgeDocumentReview, error) {
	po, err := r.data.db.KnowledgeDocumentReview.Query().
		Where(knowledgedocumentreview.DocumentIDEQ(documentID)).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDocumentReviewNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *knowledgeRepo) UpdateDocumentReview(ctx context.Context, review *ent.KnowledgeDocumentReview) (*ent.KnowledgeDocumentReview, error) {
	po, err := r.data.db.KnowledgeDocumentReview.UpdateOneID(review.ID).
		SetStatus(review.Status).
		SetComments(review.Comments).
		SetReviewerID(review.ReviewerID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}
