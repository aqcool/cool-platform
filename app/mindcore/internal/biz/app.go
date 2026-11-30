package biz

import (
	"context"
	"strconv"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// AppRepo is a App repo.
type AppRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.App, error)
	ListApps(ctx context.Context, opts ...ListOption) ([]*ent.App, error)
	CountApps(ctx context.Context, opts ListOptions) (int, error)
	CreateApp(ctx context.Context, app *ent.App) (*ent.App, error)
	UpdateApp(ctx context.Context, app *ent.App) (*ent.App, error)
	DeleteApp(ctx context.Context, id int64) error
	ListByFolderID(ctx context.Context, folderID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.App, error)
}

// AppReleaseRecordRepo is a AppReleaseRecord repo.
type AppReleaseRecordRepo interface {
	FindByID(ctx context.Context, id int64) (*ent.AppReleaseRecord, error)
	ListByAppID(ctx context.Context, appID int64, opts ...ListOption) ([]*ent.AppReleaseRecord, error)
	CountByAppID(ctx context.Context, appID int64) (int, error)
	Create(ctx context.Context, record *ent.AppReleaseRecord) (*ent.AppReleaseRecord, error)
}

// AppUsecase is a App usecase.
type AppUsecase struct {
	repo              AppRepo
	releaseRepo       AppReleaseRecordRepo
	workflowRepo      WorkflowRepo
	convTemplateRepo  AppConversationTemplateRepo
	log               *log.Helper
}

// NewAppUsecase new a App usecase.
func NewAppUsecase(repo AppRepo, releaseRepo AppReleaseRecordRepo, workflowRepo WorkflowRepo, convTemplateRepo AppConversationTemplateRepo, logger log.Logger) *AppUsecase {
	return &AppUsecase{
		repo:             repo,
		releaseRepo:      releaseRepo,
		workflowRepo:     workflowRepo,
		convTemplateRepo: convTemplateRepo,
		log:              log.NewHelper(logger),
	}
}

// PublishApp publishes an app by updating its status and creating a release record.
func (uc *AppUsecase) PublishApp(ctx context.Context, id int64, version string, workflowID *int64, workflowVersion int, changeLog string, publisherID int64) (*ent.AppReleaseRecord, error) {
	app, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	app.Status = 2 // published
	app.PublishedVersion++
	if workflowID == nil && app.DefaultWorkflowID != nil && *app.DefaultWorkflowID > 0 {
		wid := *app.DefaultWorkflowID
		workflowID = &wid
	}
	if workflowVersion == 0 && workflowID != nil && uc.workflowRepo != nil {
		wf, wfErr := uc.workflowRepo.FindByID(ctx, *workflowID)
		if wfErr == nil && wf != nil && wf.CurrentVersion > 0 {
			workflowVersion = wf.CurrentVersion
		}
	}
	if _, err := uc.repo.UpdateApp(ctx, app); err != nil {
		return nil, err
	}
	now := time.Now()
	record := &ent.AppReleaseRecord{
		AppID:           id,
		OwnerID:         app.OwnerID,
		Name:            app.Name,
		IconURI:         app.IconURI,
		Description:     app.Description,
		Version:         version,
		WorkflowID:      workflowID,
		WorkflowVersion: workflowVersion,
		ChangeLog:       changeLog,
		PublishedBy:     publisherID,
		PublishAt:       now.UnixMilli(),
		PublishStatus:   1,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if uc.releaseRepo != nil {
		created, err := uc.releaseRepo.Create(ctx, record)
		if err != nil {
			return nil, err
		}
		if uc.convTemplateRepo != nil {
			if pubErr := uc.convTemplateRepo.PublishForApp(ctx, id); pubErr != nil {
				return nil, pubErr
			}
		}
		return created, nil
	}
	if uc.convTemplateRepo != nil {
		if pubErr := uc.convTemplateRepo.PublishForApp(ctx, id); pubErr != nil {
			return nil, pubErr
		}
	}
	return record, nil
}

// GetAppReleaseRecord gets a release record by ID.
func (uc *AppUsecase) GetAppReleaseRecord(ctx context.Context, id int64) (*ent.AppReleaseRecord, error) {
	if uc.releaseRepo == nil {
		return nil, ErrAppNotFound
	}
	return uc.releaseRepo.FindByID(ctx, id)
}

// ListAppReleaseRecords lists release records for an app.
func (uc *AppUsecase) ListAppReleaseRecords(ctx context.Context, appID int64, opts ...ListOption) ([]*ent.AppReleaseRecord, error) {
	if uc.releaseRepo == nil {
		return nil, nil
	}
	return uc.releaseRepo.ListByAppID(ctx, appID, opts...)
}

// Service layer methods

func (uc *AppUsecase) CreateApp(ctx context.Context, req *v1.CreateAppRequest) (*v1.App, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	app := &ent.App{
		Name:     req.Name,
		TenantID: actor.TenantID,
		OwnerID:  actor.UserID,
	}
	if req.FolderId > 0 {
		fid := req.FolderId
		app.FolderID = &fid
	}
	if req.Description != "" {
		app.Description = req.Description
	}
	if req.IconUri != "" {
		app.IconURI = req.IconUri
	}
	if req.DefaultWorkflowId > 0 {
		wid := req.DefaultWorkflowId
		app.DefaultWorkflowID = &wid
	}

	created, err := uc.repo.CreateApp(ctx, app)
	if err != nil {
		return nil, err
	}
	return convertAppToProto(created), nil
}

func (uc *AppUsecase) GetApp(ctx context.Context, req *v1.GetAppRequest) (*v1.App, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	app, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertAppToProto(app), nil
}

func (uc *AppUsecase) UpdateApp(ctx context.Context, req *v1.UpdateAppRequest) (*v1.App, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.IconUri != nil {
		existing.IconURI = *req.IconUri
	}
	if req.DefaultWorkflowId != nil {
		wid := *req.DefaultWorkflowId
		existing.DefaultWorkflowID = &wid
	}

	updated, err := uc.repo.UpdateApp(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertAppToProto(updated), nil
}

func (uc *AppUsecase) ListApps(ctx context.Context, req *v1.ListAppsRequest) (*v1.ListAppsResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("owner_id", filtering.TypeInt),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}
	opts := []ListOption{
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListOffset(int((req.Page - 1) * req.PageSize)),
		ListLimit(int(req.PageSize)),
	}

	apps, err := uc.repo.ListApps(ctx, opts...)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.CountApps(ctx, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.App, 0, len(apps))
	for _, a := range apps {
		items = append(items, convertAppToProto(a))
	}
	return &v1.ListAppsResponse{Items: items, Total: int32(total)}, nil
}

func (uc *AppUsecase) DeleteApp(ctx context.Context, req *v1.DeleteAppRequest) (*v1.App, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	app, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.DeleteApp(ctx, req.Id); err != nil {
		return nil, err
	}
	app.Status = 4 // deleted
	return convertAppToProto(app), nil
}

func (uc *AppUsecase) PublishAppForService(ctx context.Context, req *v1.PublishAppRequest) (*v1.PublishAppResponse, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	record, err := uc.PublishApp(ctx, req.Id, req.VersionNumber, nil, 0, req.Description, actor.UserID)
	if err != nil {
		return nil, err
	}
	return &v1.PublishAppResponse{PublishRecordId: record.ID}, nil
}

func (uc *AppUsecase) GetAppPublishRecord(ctx context.Context, req *v1.GetAppPublishRecordRequest) (*v1.AppPublishRecord, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	record, err := uc.GetAppReleaseRecord(ctx, req.RecordId)
	if err != nil {
		return nil, err
	}
	result := &v1.AppPublishRecord{
		Id:            record.ID,
		AppId:         record.AppID,
		VersionNumber: record.Version,
		Description:   record.ChangeLog,
		PublishedBy:   record.PublishedBy,
	}
	if record.PublishAt > 0 {
		result.PublishedAt = timestamppb.New(time.UnixMilli(record.PublishAt))
	}
	return result, nil
}

func (uc *AppUsecase) ListAppReleases(ctx context.Context, req *v1.ListAppReleasesRequest) (*v1.ListAppReleasesResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	if req.Page < 1 {
		req.Page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	opts := []ListOption{
		ListOffset(int((req.Page - 1) * pageSize)),
		ListLimit(int(pageSize)),
	}

	records, err := uc.ListAppReleaseRecords(ctx, req.AppId, opts...)
	if err != nil {
		return nil, err
	}

	items := make([]*v1.AppReleaseRecord, 0, len(records))
	for _, r := range records {
		items = append(items, convertAppReleaseRecordToProto(r))
	}
	return &v1.ListAppReleasesResponse{Items: items, Total: int32(len(items))}, nil
}

// Type conversion functions

func convertAppToProto(m *ent.App) *v1.App {
	a := &v1.App{
		Id:               m.ID,
		TenantId:         m.TenantID,
		Name:             m.Name,
		Description:      m.Description,
		IconUri:          m.IconURI,
		OwnerId:          m.OwnerID,
		Status:           int32(m.Status),
		PublishedVersion: int32(m.PublishedVersion),
		CreatedAt:        timestamppb.New(m.CreatedAt),
		UpdatedAt:        timestamppb.New(m.UpdatedAt),
	}
	if m.FolderID != nil {
		a.FolderId = *m.FolderID
	}
	if m.DefaultWorkflowID != nil {
		a.DefaultWorkflowId = *m.DefaultWorkflowID
	}
	return a
}

func convertAppReleaseRecordToProto(m *ent.AppReleaseRecord) *v1.AppReleaseRecord {
	r := &v1.AppReleaseRecord{
		Id:              m.ID,
		TenantId:        m.TenantID,
		AppId:           m.AppID,
		Version:         m.Version,
		WorkflowVersion: int32(m.WorkflowVersion),
		ChangeLog:       m.ChangeLog,
		PublishedBy:     m.PublishedBy,
		CreatedAt:       timestamppb.New(m.CreatedAt),
		UpdatedAt:       timestamppb.New(m.UpdatedAt),
	}
	if m.PublishAt > 0 {
		r.PublishedAt = timestamppb.New(time.UnixMilli(m.PublishAt))
	}
	if m.WorkflowID != nil {
		r.WorkflowId = *m.WorkflowID
	}
	return r
}

// --- merged from app_capabilities.go ---

// CopyApp duplicates an app draft (Coze DraftProjectCopy subset).
func (uc *AppUsecase) CopyApp(ctx context.Context, req *v1.CopyAppRequest) (*v1.App, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	src, err := uc.repo.FindByID(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if actor.TenantID > 0 && src.TenantID != actor.TenantID {
		return nil, auth.ErrForbidden
	}
	dup := &ent.App{
		Name:     req.Name,
		TenantID: src.TenantID,
		OwnerID:  actor.UserID,
		Status:   1,
	}
	if req.Description != "" {
		dup.Description = req.Description
	} else {
		dup.Description = src.Description
	}
	if req.IconUri != "" {
		dup.IconURI = req.IconUri
	} else {
		dup.IconURI = src.IconURI
	}
	if src.FolderID != nil {
		dup.FolderID = src.FolderID
	}
	if src.DefaultWorkflowID != nil {
		wid := *src.DefaultWorkflowID
		dup.DefaultWorkflowID = &wid
	}
	created, err := uc.repo.CreateApp(ctx, dup)
	if err != nil {
		return nil, err
	}
	if uc.convTemplateRepo != nil {
		drafts, listErr := uc.convTemplateRepo.ListDraftByAppID(ctx, req.AppId)
		if listErr == nil {
			for _, d := range drafts {
				_, _ = uc.convTemplateRepo.SaveDraft(ctx, &ent.AppConversationTemplateDraft{
					AppID:        created.ID,
					TenantID:     created.TenantID,
					TemplateName: d.TemplateName,
					TemplateJSON: d.TemplateJSON,
					Status:       1,
				})
			}
		}
	}
	return convertAppToProto(created), nil
}

// GetOnlineAppData returns latest published app release snapshot (Coze GetOnlineAppData).
func (uc *AppUsecase) GetOnlineAppData(ctx context.Context, req *v1.GetOnlineAppDataRequest) (*v1.GetOnlineAppDataResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	app, err := uc.repo.FindByID(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	if app.Status != 2 {
		return nil, errors.BadRequest("App", "app is not published")
	}
	data := &v1.AppOnlineData{
		AppId:       app.ID,
		Name:        app.Name,
		Description: app.Description,
		IconUri:     app.IconURI,
		Version:     req.Version,
	}
	if data.Version == "" && app.PublishedVersion > 0 {
		data.Version = formatAppVersionLabel(int(app.PublishedVersion))
	}
	if app.DefaultWorkflowID != nil {
		data.DefaultWorkflowId = *app.DefaultWorkflowID
		if uc.workflowRepo != nil {
			if wf, wfErr := uc.workflowRepo.FindByID(ctx, *app.DefaultWorkflowID); wfErr == nil && wf != nil {
				data.WorkflowVersion = int32(wf.CurrentVersion)
			}
		}
	}
	if uc.releaseRepo != nil {
		records, listErr := uc.releaseRepo.ListByAppID(ctx, req.AppId, ListLimit(1))
		if listErr == nil && len(records) > 0 {
			r := records[0]
			if r.Version != "" {
				data.Version = r.Version
			}
			if r.WorkflowID != nil && *r.WorkflowID > 0 {
				data.DefaultWorkflowId = *r.WorkflowID
				data.WorkflowVersion = int32(r.WorkflowVersion)
			}
		}
	}
	return &v1.GetOnlineAppDataResponse{Data: data}, nil
}

func formatAppVersionLabel(n int) string {
	return "v0.0." + strconv.Itoa(n)
}

// --- merged from app_conversation_template.go ---

// AppConversationTemplateRepo draft/online conversation templates for Chatflow apps.
type AppConversationTemplateRepo interface {
	ListDraftByAppID(ctx context.Context, appID int64) ([]*ent.AppConversationTemplateDraft, error)
	ListOnlineByAppID(ctx context.Context, appID int64) ([]*ent.AppConversationTemplateOnline, error)
	SaveDraft(ctx context.Context, row *ent.AppConversationTemplateDraft) (*ent.AppConversationTemplateDraft, error)
	DeleteDraft(ctx context.Context, id int64) error
	PublishForApp(ctx context.Context, appID int64) error
}

func (uc *AppUsecase) ListAppConversationTemplates(ctx context.Context, req *v1.ListAppConversationTemplatesRequest) (*v1.ListAppConversationTemplatesResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	if uc.convTemplateRepo == nil {
		return &v1.ListAppConversationTemplatesResponse{}, nil
	}
	if req.OnlineOnly {
		online, err := uc.convTemplateRepo.ListOnlineByAppID(ctx, req.AppId)
		if err != nil {
			return nil, err
		}
		return &v1.ListAppConversationTemplatesResponse{Items: onlineTemplatesToProto(online)}, nil
	}
	drafts, err := uc.convTemplateRepo.ListDraftByAppID(ctx, req.AppId)
	if err != nil {
		return nil, err
	}
	return &v1.ListAppConversationTemplatesResponse{Items: draftTemplatesToProto(drafts)}, nil
}

func (uc *AppUsecase) SaveAppConversationTemplate(ctx context.Context, req *v1.SaveAppConversationTemplateRequest) (*v1.AppConversationTemplate, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}
	if uc.convTemplateRepo == nil {
		return nil, errors.InternalServer("App", "conversation template repo not configured")
	}
	if _, err := uc.repo.FindByID(ctx, req.AppId); err != nil {
		return nil, err
	}
	row := &ent.AppConversationTemplateDraft{
		AppID:        req.AppId,
		TemplateName: req.TemplateName,
		TemplateJSON: req.TemplateJson,
		Status:       1,
		TenantID:     actor.TenantID,
	}
	if req.Id > 0 {
		row.ID = req.Id
	}
	saved, err := uc.convTemplateRepo.SaveDraft(ctx, row)
	if err != nil {
		return nil, err
	}
	return draftTemplateToProto(saved), nil
}

func (uc *AppUsecase) DeleteAppConversationTemplate(ctx context.Context, req *v1.DeleteAppConversationTemplateRequest) error {
	if _, ok := auth.FromContext(ctx); !ok {
		return auth.ErrUnauthorized
	}
	if uc.convTemplateRepo == nil {
		return errors.InternalServer("App", "conversation template repo not configured")
	}
	return uc.convTemplateRepo.DeleteDraft(ctx, req.Id)
}

func draftTemplatesToProto(rows []*ent.AppConversationTemplateDraft) []*v1.AppConversationTemplate {
	out := make([]*v1.AppConversationTemplate, 0, len(rows))
	for _, r := range rows {
		out = append(out, draftTemplateToProto(r))
	}
	return out
}

func onlineTemplatesToProto(rows []*ent.AppConversationTemplateOnline) []*v1.AppConversationTemplate {
	out := make([]*v1.AppConversationTemplate, 0, len(rows))
	for _, r := range rows {
		out = append(out, &v1.AppConversationTemplate{
			Id:           r.ID,
			AppId:        r.AppID,
			TemplateName: r.TemplateName,
			TemplateJson: r.TemplateJSON,
			Status:       2,
			IsOnline:     true,
		})
	}
	return out
}

func draftTemplateToProto(r *ent.AppConversationTemplateDraft) *v1.AppConversationTemplate {
	if r == nil {
		return nil
	}
	return &v1.AppConversationTemplate{
		Id:           r.ID,
		AppId:        r.AppID,
		TemplateName: r.TemplateName,
		TemplateJson: r.TemplateJSON,
		Status:       int32(r.Status),
		IsOnline:     false,
	}
}
