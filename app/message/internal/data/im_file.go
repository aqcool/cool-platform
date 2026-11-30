package data

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/imfile"
	"github.com/go-kratos/kratos/v2/log"
)

type imFileRepo struct {
	data *Data
	log  *log.Helper
}

func NewIMFileRepo(data *Data, logger log.Logger) biz.IMFileRepo {
	return &imFileRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *imFileRepo) Create(ctx context.Context, file *ent.IMFile) (*ent.IMFile, error) {
	po, err := r.data.db.IMFile.Create().
		SetTenantID(file.TenantID).
		SetFileID(file.FileID).
		SetFilename(file.Filename).
		SetContentType(file.ContentType).
		SetSize(file.Size).
		SetStorageURL(file.StorageURL).
		SetStorageProvider(file.StorageProvider).
		SetUploaderID(file.UploaderID).
		SetConversationID(file.ConversationID).
		SetIsDeleted(file.IsDeleted).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

func (r *imFileRepo) FindByID(ctx context.Context, fileID string) (*ent.IMFile, error) {
	po, err := r.data.db.IMFile.Query().
		Where(imfile.FileID(fileID), imfile.IsDeletedEQ(false)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrFileNotFound
		}
		return nil, err
	}
	return po, nil
}

func (r *imFileRepo) FindByConversation(ctx context.Context, conversationID int64, opts ...biz.ListOption) ([]*ent.IMFile, int32, error) {
	o := &biz.ListOptions{Limit: 50}
	for _, opt := range opts {
		opt(o)
	}

	query := r.data.db.IMFile.Query().
		Where(imfile.ConversationID(conversationID), imfile.IsDeletedEQ(false))

	if o.Limit > 0 {
		query = query.Limit(o.Limit)
	}
	query = query.Order(ent.Desc(imfile.FieldCreatedAt))

	files, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return toIMFiles(files), int32(len(files)), nil
}

func (r *imFileRepo) Delete(ctx context.Context, fileID string) error {
	return r.data.db.IMFile.Update().
		Where(imfile.FileID(fileID)).
		SetIsDeleted(true).
		SetUpdatedAt(time.Now()).
		Exec(ctx)
}


func toIMFiles(files []*ent.IMFile) []*ent.IMFile {
	result := make([]*ent.IMFile, len(files))
	for i, f := range files {
		result[i] = f
	}
	return result
}
