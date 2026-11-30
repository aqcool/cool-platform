package data

import (
	"context"
	"log/slog"

	"entgo.io/ent/dialect/sql"
	filebiz "github.com/aqcool/cool-platform/app/storage/internal/biz/file"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent"
	"github.com/aqcool/cool-platform/app/storage/internal/data/ent/file"
	"github.com/yitter/idgenerator-go/idgen"
)

// fileRepo is the File repository.
type fileRepo struct {
	data *Data
	log  *slog.Logger
}

// NewFileRepo creates a new File repository.
func NewFileRepo(data *Data, logger *slog.Logger) filebiz.FileRepo {
	return &fileRepo{
		data: data,
		log:  logger.With("module", "data/file"),
	}
}

// FindByID retrieves a file by ID.
func (r *fileRepo) FindByID(ctx context.Context, tenantID int64, id int64) (*ent.File, error) {
	po, err := r.data.db.File.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, filebiz.ErrFileNotFound
		}
		return nil, err
	}

	// Verify tenant isolation
	if po.TenantID != tenantID {
		return nil, filebiz.ErrTenantIsolation
	}

	return po, nil
}

// FindByObjectKey retrieves a file by object key.
func (r *fileRepo) FindByObjectKey(ctx context.Context, objectKey string) (*ent.File, error) {
	po, err := r.data.db.File.Query().
		Where(file.ObjectKey(objectKey)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, filebiz.ErrFileNotFound
		}
		return nil, err
	}

	return po, nil
}

// List returns a list of files.
func (r *fileRepo) List(ctx context.Context, tenantID int64, pageSize int32, page int32, parentID int64, fileType string, orderBy string) ([]*ent.File, int32, error) {
	query := r.data.db.File.Query().
		Where(file.TenantID(tenantID)).
		Where(file.ParentID(parentID)).
		Where(file.BizTypeNEQ(int32(filebiz.BizTypeCallRecording)))

	// Apply type filter
	if fileType != "" {
		query = query.Where(file.Type(fileType))
	}

	// Apply ordering — default: type ASC, name ASC (folders first)
	if orderBy == "" {
		orderBy = "type asc, name asc"
	}

	// Parse and apply ordering
	switch orderBy {
	case "name asc":
		query = query.Order(ent.Asc(file.FieldName))
	case "name desc":
		query = query.Order(ent.Desc(file.FieldName))
	case "size asc":
		query = query.Order(ent.Asc(file.FieldSize))
	case "size desc":
		query = query.Order(ent.Desc(file.FieldSize))
	case "created_at asc":
		query = query.Order(ent.Asc(file.FieldCreatedAt))
	case "created_at desc":
		query = query.Order(ent.Desc(file.FieldCreatedAt))
	case "updated_at asc":
		query = query.Order(ent.Asc(file.FieldUpdatedAt))
	case "updated_at desc":
		query = query.Order(ent.Desc(file.FieldUpdatedAt))
	default:
		// Default: folders first, then by name
		query = query.Order(ent.Asc(file.FieldType), ent.Asc(file.FieldName))
	}

	// Get total count
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if pageSize > 0 && page > 0 {
		offset := (page - 1) * pageSize
		query = query.Limit(int(pageSize)).Offset(int(offset))
	}

	// Execute query
	pos, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}

	return pos, int32(total), nil
}

// Create creates a new file.
func (r *fileRepo) Create(ctx context.Context, f *ent.File) (*ent.File, error) {
	builder := r.data.db.File.Create().
		SetID(idgen.NextId()).
		SetTenantID(f.TenantID).
		SetType(f.Type).
		SetParentID(f.ParentID).
		SetLevel(f.Level).
		SetTree(f.Tree).
		SetName(f.Name).
		SetBucket(f.Bucket).
		SetExt(f.Ext).
		SetMimeType(f.MimeType).
		SetSize(f.Size).
		SetStatus(f.Status).
		SetBizType(f.BizType).
		SetVisibility(f.Visibility).
		SetUploadedBy(f.UploadedBy)

	// 只有 ObjectKey 非空时才设置，文件夹的 object_key 保持 NULL（避免唯一约束冲突）
	if f.ObjectKey != "" {
		builder.SetObjectKey(f.ObjectKey)
	}

	// 只有 SHA256 非空时才设置，文件夹的 sha256 保持 NULL（避免唯一约束冲突）
	if f.Sha256 != "" {
		builder.SetSha256(f.Sha256)
	}

	po, err := builder.Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Update updates an existing file.
func (r *fileRepo) Update(ctx context.Context, f *ent.File) (*ent.File, error) {
	po, err := r.data.db.File.UpdateOneID(f.ID).
		SetName(f.Name).
		SetBizType(f.BizType).
		SetVisibility(f.Visibility).
		SetStatus(f.Status).
		SetNillableSha256(&f.Sha256).
		SetParentID(f.ParentID).
		SetLevel(f.Level).
		SetTree(f.Tree).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return po, nil
}

// Delete deletes a file by ID.
func (r *fileRepo) Delete(ctx context.Context, tenantID int64, id int64) error {
	// Verify file belongs to tenant
	po, err := r.data.db.File.Get(ctx, id)
	if err != nil {
		return err
	}

	if po.TenantID != tenantID {
		return filebiz.ErrTenantIsolation
	}

	return r.data.db.File.DeleteOneID(id).Exec(ctx)
}

// BatchDelete deletes multiple files.
func (r *fileRepo) BatchDelete(ctx context.Context, tenantID int64, ids []int64) error {
	_, err := r.data.db.File.Delete().
		Where(file.TenantID(tenantID), file.IDIn(ids...)).
		Exec(ctx)
	return err
}

// FindBySHA256 retrieves a file by SHA256 hash (for deduplication).
func (r *fileRepo) FindBySHA256(ctx context.Context, tenantID int64, bizType int32, sha256 string) (*ent.File, error) {
	po, err := r.data.db.File.Query().
		Where(file.TenantID(tenantID), file.BizType(bizType), file.Sha256(sha256)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil // Not found is not an error for deduplication
		}
		return nil, err
	}

	return po, nil
}

// ListByTreePrefix retrieves files by tree prefix (for finding descendants).
func (r *fileRepo) ListByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) ([]*ent.File, error) {
	query := r.data.db.File.Query().
		Where(file.TenantID(tenantID))

	if treePrefix != "" {
		query = query.Where(func(s *sql.Selector) {
			s.Where(sql.HasPrefix(s.C("tree"), treePrefix))
		})
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return pos, nil
}

// ListByParentID returns files by parent ID.
func (r *fileRepo) ListByParentID(ctx context.Context, tenantID int64, parentID int64) ([]*ent.File, error) {
	pos, err := r.data.db.File.Query().
		Where(file.TenantID(tenantID), file.ParentID(parentID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	return pos, nil
}

// HasChildren checks if a parent has children.
func (r *fileRepo) HasChildren(ctx context.Context, tenantID int64, parentID int64) (bool, error) {
	count, err := r.data.db.File.Query().
		Where(file.TenantID(tenantID), file.ParentID(parentID)).
		Count(ctx)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// UpdateTreePath updates the tree path of a file.
func (r *fileRepo) UpdateTreePath(ctx context.Context, id int64, level int32, tree string) error {
	return r.data.db.File.UpdateOneID(id).
		SetLevel(level).
		SetTree(tree).
		Exec(ctx)
}

// DeleteByTreePrefix deletes all files matching a tree prefix (for folder deletion).
func (r *fileRepo) DeleteByTreePrefix(ctx context.Context, tenantID int64, treePrefix string) error {
	_, err := r.data.db.File.Delete().
		Where(
			file.TenantID(tenantID),
			func(s *sql.Selector) {
				s.Where(sql.HasPrefix(s.C("tree"), treePrefix))
			},
		).
		Exec(ctx)
	return err
}
