package biz

import (
	"context"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// ErrFolderHasChildren is returned when trying to delete a folder that has children.
var ErrFolderHasChildren = errors.BadRequest("FOLDER_HAS_CHILDREN", "folder has children, please delete them first")

// FolderRepo is the repository interface for Folder.
type FolderRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.Folder, error)
	ListByParentID(ctx context.Context, parentID int64, opts ...ListOption) ([]*ent.Folder, error)
	CountByParentID(ctx context.Context, parentID int64, opts ListOptions) (int, error)
	Create(ctx context.Context, f *ent.Folder) (*ent.Folder, error)
	Update(ctx context.Context, f *ent.Folder) (*ent.Folder, error)
	Delete(ctx context.Context, id int64) error
	CountChildren(ctx context.Context, parentID int64) (int, error)
}

// FolderUsecase is a Folder usecase.
type FolderUsecase struct {
	folderRepo FolderRepo
	agentRepo  AgentRepo
	appRepo    AppRepo
	log        *log.Helper
}

// NewFolderUsecase creates a new FolderUsecase.
func NewFolderUsecase(folderRepo FolderRepo, agentRepo AgentRepo, appRepo AppRepo, logger log.Logger) *FolderUsecase {
	return &FolderUsecase{
		folderRepo: folderRepo,
		agentRepo:  agentRepo,
		appRepo:    appRepo,
		log:        log.NewHelper(logger),
	}
}

// Service layer methods

func (uc *FolderUsecase) ListFolder(ctx context.Context, req *v1.ListFolderRequest) (*v1.ListFolderResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	folderID := req.FolderId
	status := int(req.Status)
	name := req.Name
	page := req.Page
	pageSize := req.PageSize
	orderBy := req.OrderBy

	// Query folders
	folders, folderTotal, err := uc.listFolderInternal(ctx, folderID, status, name, page, pageSize, orderBy)
	if err != nil {
		return nil, err
	}

	// Query agents under this folder
	agents, err := uc.agentRepo.ListByFolderID(ctx, folderID, status, name, page, pageSize, orderBy)
	if err != nil {
		uc.log.Warnf("failed to list agents: %v", err)
		agents = nil
	}

	// Query apps under this folder
	apps, err := uc.appRepo.ListByFolderID(ctx, folderID, status, name, page, pageSize, orderBy)
	if err != nil {
		uc.log.Warnf("failed to list apps: %v", err)
		apps = nil
	}

	// Calculate total
	total := folderTotal + len(agents) + len(apps)

	// Convert to proto
	pbFolders := make([]*v1.FolderItem, 0, len(folders))
	for _, f := range folders {
		pbFolders = append(pbFolders, convertFolderToPb(f))
	}

	pbAgents := make([]*v1.AgentSummary, 0, len(agents))
	for _, a := range agents {
		pbAgents = append(pbAgents, convertAgentToSummaryPb(a))
	}

	pbApps := make([]*v1.AppSummary, 0, len(apps))
	for _, a := range apps {
		pbApps = append(pbApps, convertAppToSummaryPb(a))
	}

	return &v1.ListFolderResponse{
		Folders: pbFolders,
		Agents:  pbAgents,
		Apps:    pbApps,
		Total:   int32(total),
	}, nil
}

func (uc *FolderUsecase) listFolderInternal(ctx context.Context, parentID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.Folder, int, error) {
	opts := []ListOption{
		WithPage(int(page), int(pageSize)),
	}

	if status > 0 {
		opts = append(opts, WithStatus(status))
	}
	if name != "" {
		opts = append(opts, WithName(name))
	}
	if orderBy != "" {
		opts = append(opts, WithOrderBy(orderBy))
	}

	items, err := uc.folderRepo.ListByParentID(ctx, parentID, opts...)
	if err != nil {
		return nil, 0, err
	}

	countOpts := ListOptions{Limit: 1}
	if status > 0 {
		countOpts.Status = &status
	}
	if name != "" {
		countOpts.Name = name
	}
	total, err := uc.folderRepo.CountByParentID(ctx, parentID, countOpts)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (uc *FolderUsecase) CreateFolder(ctx context.Context, req *v1.CreateFolderRequest) (*v1.FolderItem, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	description := ""
	if req.Description != nil {
		description = *req.Description
	}

	f := &ent.Folder{
		ParentID:    req.ParentId,
		Name:        req.Name,
		Description: description,
		Status:      1,
		TenantID:    actor.TenantID,
	}

	created, err := uc.folderRepo.Create(ctx, f)
	if err != nil {
		return nil, err
	}

	return convertFolderToPb(created), nil
}

func (uc *FolderUsecase) UpdateFolder(ctx context.Context, req *v1.UpdateFolderRequest) (*v1.FolderItem, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	f, err := uc.folderRepo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		f.Name = *req.Name
	}
	if req.Description != nil {
		f.Description = *req.Description
	}

	updated, err := uc.folderRepo.Update(ctx, f)
	if err != nil {
		return nil, err
	}

	return convertFolderToPb(updated), nil
}

func (uc *FolderUsecase) DeleteFolder(ctx context.Context, req *v1.DeleteFolderRequest) (*v1.DeleteFolderResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	count, err := uc.folderRepo.CountChildren(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return &v1.DeleteFolderResponse{
			Success: false,
			Message: ErrFolderHasChildren.Error(),
		}, nil
	}

	err = uc.folderRepo.Delete(ctx, req.Id)
	if err != nil {
		return &v1.DeleteFolderResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &v1.DeleteFolderResponse{
		Success: true,
		Message: "Folder deleted successfully",
	}, nil
}

func (uc *FolderUsecase) GetFolder(ctx context.Context, req *v1.GetFolderRequest) (*v1.FolderItem, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	f, err := uc.folderRepo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, nil
	}
	return convertFolderToPb(f), nil
}

// Type conversion functions

func convertFolderToPb(f *ent.Folder) *v1.FolderItem {
	return &v1.FolderItem{
		Id:          f.ID,
		TenantId:    f.TenantID,
		ParentId:    f.ParentID,
		Name:        f.Name,
		Status:      int32(f.Status),
		IconUri:     f.IconURI,
		Description: f.Description,
		CreatedAt:   timestamppb.New(f.CreatedAt),
		UpdatedAt:   timestamppb.New(f.UpdatedAt),
	}
}

func convertAgentToSummaryPb(a *ent.Agent) *v1.AgentSummary {
	summary := &v1.AgentSummary{
		Id:          a.ID,
		TenantId:    a.TenantID,
		Name:        a.Name,
		Description: a.Description,
		Status:      int32(a.Status),
		AvatarUri:   a.AvatarURI,
		Model:       a.Model,
		CreatedAt:   timestamppb.New(a.CreatedAt),
		UpdatedAt:   timestamppb.New(a.UpdatedAt),
	}
	if a.FolderID != nil {
		summary.FolderId = *a.FolderID
	}
	if a.WorkflowID != nil {
		summary.WorkflowId = *a.WorkflowID
	}
	return summary
}

func convertAppToSummaryPb(a *ent.App) *v1.AppSummary {
	summary := &v1.AppSummary{
		Id:               a.ID,
		TenantId:         a.TenantID,
		Name:             a.Name,
		Description:      a.Description,
		Status:           int32(a.Status),
		IconUri:          a.IconURI,
		OwnerId:          a.OwnerID,
		PublishedVersion: int32(a.PublishedVersion),
		CreatedAt:        timestamppb.New(a.CreatedAt),
		UpdatedAt:        timestamppb.New(a.UpdatedAt),
	}
	if a.FolderID != nil {
		summary.FolderId = *a.FolderID
	}
	return summary
}