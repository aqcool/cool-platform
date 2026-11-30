package data

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	agentbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agentrun"
	ea "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/artifact"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflowexecution"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
	"trpc.group/trpc-go/trpc-agent-go/artifact"
)

type artifactRepo struct {
	data    *Data
	storage artifact.Service
}

func NewArtifactRepo(data *Data, storage artifact.Service) biz.ArtifactRepo {
	return &artifactRepo{data: data, storage: storage}
}
func artifactScope(session, name string) string {
	if strings.HasPrefix(name, "user:") {
		return "user"
	}
	return "session:" + session
}
func (r *artifactRepo) List(ctx context.Context, tenant, user int64, keyword, kind string, offset, limit int) ([]*ent.Artifact, int, map[int64]*biz.ArtifactSource, error) {
	q := r.data.db.Artifact.Query().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.StorageStatusNEQ(ea.StorageStatusDeleted))
	// 先取每个存储身份的最新版本，再做筛选和分页，避免同名旧版本重复出现。
	q.Where(func(s *sql.Selector) {
		t := sql.Table(ea.Table).As("newer_artifact")
		sub := sql.Select(t.C(ea.FieldID)).From(t).Where(sql.And(sql.ColumnsEQ(t.C(ea.FieldTenantID), s.C(ea.FieldTenantID)), sql.ColumnsEQ(t.C(ea.FieldUserID), s.C(ea.FieldUserID)),
			sql.ColumnsEQ(t.C(ea.FieldAppName), s.C(ea.FieldAppName)), sql.ColumnsEQ(t.C(ea.FieldScope), s.C(ea.FieldScope)), sql.ColumnsEQ(t.C(ea.FieldName), s.C(ea.FieldName)), sql.ColumnsGT(t.C(ea.FieldVersion), s.C(ea.FieldVersion)), sql.NEQ(t.C(ea.FieldStorageStatus), string(ea.StorageStatusDeleted))))
		s.Where(sql.Not(sql.Exists(sub)))
	})
	if keyword != "" {
		q.Where(ea.NameContainsFold(keyword))
	}
	if kind != "" {
		p := artifactKindPredicate(kind)
		q.Where(p)
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, nil, err
	}
	rows, err := q.Order(ent.Desc(ea.FieldCreatedAt), ent.Desc(ea.FieldID)).Offset(offset).Limit(limit).All(ctx)
	if err != nil {
		return nil, 0, nil, err
	}
	ids := []int64{}
	for _, row := range rows {
		if row.AgentID > 0 {
			ids = append(ids, row.AgentID)
		}
	}
	names := map[int64]string{}
	if len(ids) > 0 {
		agents, err := r.data.db.Agent.Query().Where(agent.TenantIDEQ(tenant), agent.IDIn(ids...), agent.DeletedAtIsNil(), agent.StatusEQ(1), agent.PublishedEQ(true)).All(ctx)
		if err != nil {
			return nil, 0, nil, err
		}
		for _, a := range agents {
			names[a.ID] = a.Name
		}
	}
	sources := map[int64]*biz.ArtifactSource{}
	runIDs, sessions := []int64{}, []string{}
	for _, row := range rows {
		runIDs = append(runIDs, row.RunID)
		sessions = append(sessions, strings.Split(row.SessionID, "/multi/")[0])
	}
	runs, err := r.data.db.AgentRun.Query().Where(agentrun.TenantIDEQ(tenant), agentrun.UserIDEQ(fmt.Sprint(user)), agentrun.Or(agentrun.IDIn(runIDs...), agentrun.WorkflowExecutionIDIn(runIDs...), agentrun.SessionIDIn(sessions...))).Order(ent.Desc(agentrun.FieldCreatedAt)).All(ctx)
	if err != nil {
		return nil, 0, nil, err
	}
	for _, row := range rows {
		source := &biz.ArtifactSource{AgentName: names[row.AgentID]}
		for _, run := range runs {
			if run.AgentID == row.AgentID && (run.ID == row.RunID || run.WorkflowExecutionID != nil && *run.WorkflowExecutionID == row.RunID || run.SessionID == strings.Split(row.SessionID, "/multi/")[0]) {
				source.SourceSessionID = run.SessionID
				break
			}
		}
		sources[row.ID] = source
	}
	return rows, total, sources, nil
}
func artifactKindPredicate(kind string) predicate.Artifact {
	document := ea.Or(ea.MimeTypeHasPrefix("text/"), ea.MimeTypeEQ("application/pdf"), ea.MimeTypeContains("word"), ea.MimeTypeContains("document"))
	sheet := ea.Or(ea.MimeTypeContains("spreadsheet"), ea.MimeTypeContains("excel"), ea.MimeTypeEQ("text/csv"))
	presentation := ea.Or(ea.MimeTypeContains("presentation"), ea.MimeTypeContains("powerpoint"))
	switch kind {
	case "document":
		return ea.And(document, ea.Not(sheet))
	case "spreadsheet":
		return sheet
	case "presentation":
		return presentation
	case "image", "audio", "video":
		return ea.MimeTypeHasPrefix(kind + "/")
	default:
		return ea.Not(ea.Or(document, sheet, presentation, ea.MimeTypeHasPrefix("image/"), ea.MimeTypeHasPrefix("audio/"), ea.MimeTypeHasPrefix("video/")))
	}
}
func (r *artifactRepo) Find(ctx context.Context, tenant, user int64, lookup biz.ArtifactLookup) (*ent.Artifact, error) {
	q := r.data.db.Artifact.Query().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user))
	if lookup.ID > 0 {
		q.Where(ea.IDEQ(lookup.ID))
	} else {
		q.Where(ea.AppNameEQ(fmt.Sprintf("mindcore:%d", tenant)), ea.ScopeEQ(artifactScope(lookup.SessionID, lookup.Name)), ea.NameEQ(lookup.Name), ea.StorageStatusNEQ(ea.StorageStatusDeleted))
		if lookup.Version != nil {
			q.Where(ea.VersionEQ(*lookup.Version))
		}
	}
	row, err := q.Order(ent.Desc(ea.FieldVersion)).First(ctx)
	if ent.IsNotFound(err) {
		return nil, errors.NotFound("ARTIFACT", "制品不存在")
	}
	return row, err
}
func (r *artifactRepo) MarkMissing(ctx context.Context, tenant, user, id int64) error {
	_, err := r.data.db.Artifact.Update().Where(ea.IDEQ(id), ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.StorageStatusNEQ(ea.StorageStatusDeleted)).SetStorageStatus(ea.StorageStatusMissing).Save(ctx)
	return err
}

func (r *artifactRepo) Versions(ctx context.Context, tenant, user int64, row *ent.Artifact, offset, limit int) ([]*ent.Artifact, int, error) {
	q := r.data.db.Artifact.Query().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.AppNameEQ(row.AppName), ea.ScopeEQ(row.Scope), ea.NameEQ(row.Name))
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := q.Order(ent.Desc(ea.FieldVersion)).Offset(offset).Limit(limit).All(ctx)
	return rows, total, err
}
func (r *artifactRepo) Delete(ctx context.Context, tenant, user int64, row *ent.Artifact, all bool) (int, error) {
	// 保留底层版本和索引墓碑：删除对象后存储后端会重用版本号，使旧对话引用指向新文件。
	q := r.data.db.Artifact.Update().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.AppNameEQ(row.AppName), ea.ScopeEQ(row.Scope), ea.NameEQ(row.Name), ea.StorageStatusNEQ(ea.StorageStatusDeleted))
	if !all {
		q.Where(ea.IDEQ(row.ID))
	}
	return q.SetStorageStatus(ea.StorageStatusDeleted).Save(ctx)
}

// indexedArtifactService 保持 trpc 文件协议，只在保存成功后登记可检索元数据。
type indexedArtifactService struct {
	artifact.Service
	data *Data
}

func (s *indexedArtifactService) SaveArtifact(ctx context.Context, info artifact.SessionInfo, name string, file *artifact.Artifact) (int, error) {
	version, err := s.Service.SaveArtifact(ctx, info, name, file)
	if err != nil {
		return version, err
	}
	tenant, err := strconv.ParseInt(strings.TrimPrefix(info.AppName, "mindcore:"), 10, 64)
	if err != nil || !strings.HasPrefix(info.AppName, "mindcore:") {
		return version, nil
	}
	user, err := strconv.ParseInt(info.UserID, 10, 64)
	if err != nil || user <= 0 {
		return version, nil
	}
	row := &ent.Artifact{TenantID: tenant, UserID: user, AppName: info.AppName, SessionID: info.SessionID, Scope: artifactScope(info.SessionID, name), Name: name, Version: version, MimeType: file.MimeType, SizeBytes: int64(len(file.Data)), CreatedAt: time.Now()}
	if meta, ok := workflow.RunMetadataFromContext(ctx); ok {
		row.AgentID = meta.AgentID
		row.RunID = meta.RunID
	}
	if err := indexArtifact(ctx, s.data, row); err != nil {
		return version, fmt.Errorf("artifact saved but indexing failed: %w", err)
	}
	return version, nil
}
func (s *indexedArtifactService) deletedVersions(ctx context.Context, info artifact.SessionInfo, name string) (map[int]bool, error) {
	user, err := strconv.ParseInt(info.UserID, 10, 64)
	if err != nil {
		return map[int]bool{}, nil
	}
	q := s.data.db.Artifact.Query().Where(ea.UserIDEQ(user), ea.AppNameEQ(info.AppName), ea.ScopeEQ(artifactScope(info.SessionID, name)), ea.NameEQ(name), ea.StorageStatusEQ(ea.StorageStatusDeleted))
	if strings.HasPrefix(info.AppName, "mindcore:") {
		tenant, err := strconv.ParseInt(strings.TrimPrefix(info.AppName, "mindcore:"), 10, 64)
		if err != nil {
			return nil, err
		}
		q.Where(ea.TenantIDEQ(tenant))
	}
	// 旧 Workflow namespace 无租户段，索引由已验证的全局 execution ID 和 operator 回填。
	rows, err := q.All(ctx)
	if err != nil {
		return nil, err
	}
	out := map[int]bool{}
	for _, row := range rows {
		out[row.Version] = true
	}
	return out, nil
}
func (s *indexedArtifactService) ListVersions(ctx context.Context, info artifact.SessionInfo, name string) ([]int, error) {
	versions, err := s.Service.ListVersions(ctx, info, name)
	if err != nil {
		return nil, err
	}
	deleted, err := s.deletedVersions(ctx, info, name)
	if err != nil {
		return nil, err
	}
	out := []int{}
	for _, version := range versions {
		if !deleted[version] {
			out = append(out, version)
		}
	}
	return out, nil
}
func (s *indexedArtifactService) LoadArtifact(ctx context.Context, info artifact.SessionInfo, name string, version *int) (*artifact.Artifact, error) {
	if version == nil {
		versions, err := s.ListVersions(ctx, info, name)
		if err != nil {
			return nil, err
		}
		if len(versions) == 0 {
			return nil, nil
		}
		latest := versions[0]
		for _, candidate := range versions {
			if candidate > latest {
				latest = candidate
			}
		}
		version = &latest
	} else {
		deleted, err := s.deletedVersions(ctx, info, name)
		if err != nil {
			return nil, err
		}
		if deleted[*version] {
			return nil, nil
		}
	}
	return s.Service.LoadArtifact(ctx, info, name, version)
}
func (s *indexedArtifactService) ListArtifactKeys(ctx context.Context, info artifact.SessionInfo) ([]string, error) {
	keys, err := s.Service.ListArtifactKeys(ctx, info)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, name := range keys {
		versions, err := s.ListVersions(ctx, info, name)
		if err != nil {
			return nil, err
		}
		if len(versions) > 0 {
			out = append(out, name)
		}
	}
	return out, nil
}
func (s *indexedArtifactService) DeleteArtifact(ctx context.Context, info artifact.SessionInfo, name string) error {
	// 同一运行时入口也使用逻辑删除，避免绕过索引恢复已删除引用或重用版本号。
	user, err := strconv.ParseInt(info.UserID, 10, 64)
	if err != nil {
		return err
	}
	q := s.data.db.Artifact.Update().Where(ea.UserIDEQ(user), ea.AppNameEQ(info.AppName), ea.ScopeEQ(artifactScope(info.SessionID, name)), ea.NameEQ(name))
	if strings.HasPrefix(info.AppName, "mindcore:") {
		tenant, err := strconv.ParseInt(strings.TrimPrefix(info.AppName, "mindcore:"), 10, 64)
		if err != nil {
			return err
		}
		q.Where(ea.TenantIDEQ(tenant))
	}
	_, err = q.SetStorageStatus(ea.StorageStatusDeleted).Save(ctx)
	return err
}
func indexArtifact(ctx context.Context, data *Data, row *ent.Artifact) error {
	if row.MimeType == "" {
		row.MimeType = "application/octet-stream"
	}
	_, err := data.db.Artifact.Create().SetID(idgen.NextId()).SetTenantID(row.TenantID).SetUserID(row.UserID).SetAppName(row.AppName).SetSessionID(row.SessionID).SetScope(row.Scope).SetName(row.Name).SetVersion(row.Version).SetMimeType(row.MimeType).SetSizeBytes(row.SizeBytes).SetAgentID(row.AgentID).SetRunID(row.RunID).SetCreatedAt(row.CreatedAt).Save(ctx)
	if ent.IsConstraintError(err) {
		exists, checkErr := data.db.Artifact.Query().Where(ea.TenantIDEQ(row.TenantID), ea.UserIDEQ(row.UserID), ea.AppNameEQ(row.AppName), ea.ScopeEQ(row.Scope), ea.NameEQ(row.Name), ea.VersionEQ(row.Version)).Exist(ctx)
		if checkErr != nil {
			return checkErr
		}
		if exists {
			return nil
		}
	}
	return err
}
func (r *artifactRepo) Backfill(ctx context.Context, tenant, user int64) (int, error) {
	indexed, ok := r.storage.(*indexedArtifactService)
	if !ok {
		return 0, errors.ServiceUnavailable("ARTIFACT_BACKFILL", "制品索引服务不可用")
	}
	store, ok := indexed.Service.(*s3ArtifactService)
	if !ok {
		return 0, errors.BadRequest("ARTIFACT_BACKFILL", "内存制品无需历史同步")
	}
	runs, err := r.data.db.AgentRun.Query().Where(agentrun.TenantIDEQ(tenant), agentrun.UserIDEQ(fmt.Sprint(user))).All(ctx)
	if err != nil {
		return 0, err
	}
	// 精确引用确定来源运行；不能把同一会话最新运行猜成历史文件的来源。
	sources := map[string]*ent.AgentRun{}
	for _, run := range runs {
		for _, ref := range agentbiz.CollectAgentArtifactRefs(run.OutputJSON) {
			sources[fmt.Sprintf("%s/%s@%d", run.SessionID, ref.Name, ref.Version)] = run
		}
	}
	count := 0
	scan := func(appName, prefix string) error {
		objects, err := store.listObjects(ctx, prefix)
		if err != nil {
			return err
		}
		for _, key := range objects {
			relative := strings.TrimPrefix(key, prefix)
			parts := strings.Split(relative, "/")
			if len(parts) < 3 {
				continue
			}
			version, err := strconv.Atoi(parts[len(parts)-1])
			if err != nil || version < 0 {
				continue
			}
			head, err := store.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(key)})
			if err != nil {
				return err
			}
			session, name := head.Metadata["session_id"], head.Metadata["name"]
			if encoding := head.Metadata["identity_encoding"]; encoding != "" {
				if encoding != "base64url" {
					return fmt.Errorf("unsupported artifact identity encoding %q", encoding)
				}
				decodedSession, err := base64.RawURLEncoding.DecodeString(session)
				if err != nil {
					return fmt.Errorf("decode artifact session: %w", err)
				}
				decodedName, err := base64.RawURLEncoding.DecodeString(name)
				if err != nil {
					return fmt.Errorf("decode artifact name: %w", err)
				}
				session, name = string(decodedSession), string(decodedName)
			}
			if session == "" || name == "" {
				// 旧键没有 metadata；固定 session 段与 Multi-Agent 的分支段来自已有存储协议。
				session = parts[0]
				name = strings.Join(parts[1:len(parts)-1], "/")
				if len(parts) >= 5 && parts[1] == "multi" {
					session = strings.Join(parts[:3], "/")
					name = strings.Join(parts[3:len(parts)-1], "/")
				}
				// user 目录是已有用户级存储协议；恢复 user: 前缀才能维持跨会话身份。
				if session == "user" && !strings.HasPrefix(name, "user:") {
					name = "user:" + name
				}
			}
			scope := artifactScope(session, name)
			exists, err := r.data.db.Artifact.Query().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.AppNameEQ(appName), ea.ScopeEQ(scope), ea.NameEQ(name), ea.VersionEQ(version)).Exist(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			row := &ent.Artifact{TenantID: tenant, UserID: user, AppName: appName, SessionID: session, Scope: scope, Name: name, Version: version, MimeType: aws.ToString(head.ContentType), SizeBytes: aws.ToInt64(head.ContentLength), CreatedAt: aws.ToTime(head.LastModified)}
			if source := sources[fmt.Sprintf("%s/%s@%d", session, name, version)]; source != nil {
				row.AgentID = source.AgentID
				row.RunID = source.ID
			}
			if err := indexArtifact(ctx, r.data, row); err != nil {
				return err
			}
			count++
		}
		return nil
	}
	appName := fmt.Sprintf("mindcore:%d", tenant)
	if err := scan(appName, fmt.Sprintf("artifact/%s/%d/", appName, user)); err != nil {
		return count, err
	}
	// 旧 Workflow namespace 没有租户段，只有数据库证明属于当前租户/用户的执行前缀才能回填。
	executions, err := r.data.db.WorkflowExecution.Query().Where(workflowexecution.TenantIDEQ(tenant), workflowexecution.OperatorIDEQ(user)).All(ctx)
	if err != nil {
		return count, err
	}
	for _, execution := range executions {
		session := fmt.Sprintf("workflow-%d", execution.ID)
		prefix := fmt.Sprintf("artifact/mindcore-workflow/%d/%s/", user, session)
		objects, err := store.listObjects(ctx, prefix)
		if err != nil {
			return count, err
		}
		// 仅解析已证明执行前缀中的文件，不遍历缺少租户归属的 namespace。
		for _, key := range objects {
			name := artifactNameFromObjectKey(key, prefix)
			if name == "" {
				continue
			}
			version, err := strconv.Atoi(strings.TrimPrefix(key, prefix+name+"/"))
			if err != nil {
				return count, err
			}
			exists, err := r.data.db.Artifact.Query().Where(ea.TenantIDEQ(tenant), ea.UserIDEQ(user), ea.AppNameEQ("mindcore-workflow"), ea.ScopeEQ(artifactScope(session, name)), ea.NameEQ(name), ea.VersionEQ(version)).Exist(ctx)
			if err != nil {
				return count, err
			}
			if exists {
				continue
			}
			head, err := store.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(store.bucket), Key: aws.String(key)})
			if err != nil {
				return count, err
			}
			row := &ent.Artifact{TenantID: tenant, UserID: user, AppName: "mindcore-workflow", SessionID: session, Scope: artifactScope(session, name), Name: name, Version: version, MimeType: aws.ToString(head.ContentType), SizeBytes: aws.ToInt64(head.ContentLength), CreatedAt: aws.ToTime(head.LastModified), RunID: execution.ID}
			if execution.AgentID != nil {
				row.AgentID = *execution.AgentID
			}
			if err := indexArtifact(ctx, r.data, row); err != nil {
				return count, err
			}
			count++
		}
	}
	return count, nil
}
