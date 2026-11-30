package biz

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	workflowruntime "github.com/aqcool/cool-platform/app/mindcore/internal/infra/workflow/runtime"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DatabaseFieldType int32

const (
	DatabaseFieldTypeText    DatabaseFieldType = 1
	DatabaseFieldTypeNumber  DatabaseFieldType = 2
	DatabaseFieldTypeDate    DatabaseFieldType = 3
	DatabaseFieldTypeFloat   DatabaseFieldType = 4
	DatabaseFieldTypeBoolean DatabaseFieldType = 5
)

const (
	systemFieldID           int64 = -1
	systemFieldUUID         int64 = -3
	systemFieldCreateTime   int64 = -4
	maxDatabaseFieldNameLen       = 64
	databaseMaskedSecret          = "********"
)

var databaseFieldNamePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// DatabaseRecordQueryOptions controls filtered and paginated queries on managed database records.
type DatabaseRecordQueryOptions struct {
	Filter string
	Offset int
	Limit  int
}

type DatabaseField struct {
	ID            int64             `json:"id"`
	Name          string            `json:"name"`
	Desc          string            `json:"desc"`
	Type          DatabaseFieldType `json:"type"`
	MustRequired  bool              `json:"must_required"`
	IsSystemField bool              `json:"is_system_field"`
}

type DatabaseRecord struct {
	ID     string            `json:"id"`
	Values map[string]string `json:"values"`
}

// DatabaseRecordChanges describes one atomic patch to a managed database table.
// Data implementations apply the complete patch in one transaction.
type DatabaseRecordChanges struct {
	Add              []*DatabaseRecord
	Alter            []*DatabaseRecord
	Delete           []*DatabaseRecord
	MergeAlterValues bool
}

type DatabaseEntity struct {
	ID                    int64
	TenantID              int64
	TableID               int64
	Name                  string
	Type                  string
	Host                  string
	Port                  int
	Username              string
	Password              string
	Database              string
	Status                int
	TableDesc             string
	IconURI               string
	FieldList             []*DatabaseField
	RwMode                int
	RuntimeAccessDisabled bool
	RecordCount           int
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

type DatabaseQueryAudit struct {
	ID           int64
	SourceID     int64
	TableID      int64
	AgentID      int64
	WorkflowID   int64
	ExecutionID  int64
	Operation    string
	Query        string
	InputJSON    string
	OutputJSON   string
	Status       int
	ErrorCode    string
	ErrorMessage string
	DurationMs   int64
}

type DatabaseRepo interface {
	Save(context.Context, *DatabaseEntity) (*DatabaseEntity, error)
	Update(context.Context, *DatabaseEntity) (*DatabaseEntity, error)
	FindByID(context.Context, int64) (*DatabaseEntity, error)
	List(context.Context, ...querybiz.ListOption) ([]*DatabaseEntity, int, error)
	ListByAgentID(context.Context, int64) ([]*DatabaseEntity, error)
	Delete(context.Context, int64) error
	LoadRecords(context.Context, int64) ([]*DatabaseRecord, error)
	QueryRecords(context.Context, int64, DatabaseRecordQueryOptions) ([]*DatabaseRecord, int, error)
	SaveRecords(context.Context, int64, []*DatabaseRecord) error
	ApplyRecordChanges(context.Context, int64, DatabaseRecordChanges) ([]*DatabaseRecord, error)
	RecordQuery(context.Context, *DatabaseQueryAudit) (int64, error)
}

// DatabaseConnectionTester owns external database driver and network details.
type DatabaseConnectionTester interface {
	TestConnection(context.Context, *DatabaseEntity) (*TestConnectionResult, error)
}

type DatabaseUsecase struct {
	repo             DatabaseRepo
	connectionTester DatabaseConnectionTester
	log              *slog.Logger
}

func NewDatabaseUsecase(repo DatabaseRepo, connectionTester DatabaseConnectionTester, logger *slog.Logger) *DatabaseUsecase {
	return &DatabaseUsecase{repo: repo, connectionTester: connectionTester, log: logger}
}

func (uc *DatabaseUsecase) normalizeDatabase(db *DatabaseEntity) error {
	if db.Type == "" {
		db.Type = "managed"
	}
	if db.RwMode == 0 {
		db.RwMode = 1
	}
	fields, err := normalizeDatabaseFields(db.FieldList)
	if err != nil {
		return err
	}
	if len(fields) == 0 {
		fields = defaultDatabaseFields()
	}
	db.FieldList = fields
	return nil
}

func defaultDatabaseFields() []*DatabaseField {
	return append(systemDatabaseFields(), []*DatabaseField{
		{ID: time.Now().UnixNano(), Name: "name", Desc: "名称", Type: DatabaseFieldTypeText, MustRequired: true},
	}...)
}

func systemDatabaseFields() []*DatabaseField {
	return []*DatabaseField{
		{ID: systemFieldID, Name: "id", Desc: "数据 ID", Type: DatabaseFieldTypeNumber, MustRequired: true, IsSystemField: true},
		{ID: systemFieldUUID, Name: "uuid", Desc: "用户 ID", Type: DatabaseFieldTypeText, MustRequired: true, IsSystemField: true},
		{ID: systemFieldCreateTime, Name: "bstudio_create_time", Desc: "创建时间", Type: DatabaseFieldTypeDate, MustRequired: true, IsSystemField: true},
	}
}

func normalizeDatabaseFields(fields []*DatabaseField) ([]*DatabaseField, error) {
	normalized := systemDatabaseFields()
	seen := map[string]struct{}{
		"id": {}, "uuid": {}, "bstudio_create_time": {},
	}
	for _, field := range fields {
		if field == nil {
			continue
		}
		name := strings.TrimSpace(field.Name)
		if name == "" {
			return nil, errors.BadRequest("DATABASE_FIELD_INVALID", "字段名不能为空")
		}
		if len(name) > maxDatabaseFieldNameLen {
			return nil, errors.BadRequest("DATABASE_FIELD_INVALID", fmt.Sprintf("字段名 %q 长度不能超过 %d 个字符", name, maxDatabaseFieldNameLen))
		}
		if !databaseFieldNamePattern.MatchString(name) {
			return nil, errors.BadRequest("DATABASE_FIELD_INVALID", fmt.Sprintf("字段名 %q 包含非法字符，仅允许字母、数字和下划线且不能以数字开头", name))
		}
		field.Name = name
		if isSystemDatabaseFieldName(field.Name) {
			continue
		}
		if _, exists := seen[field.Name]; exists {
			continue
		}
		if field.ID == 0 {
			field.ID = time.Now().UnixNano()
		}
		if field.Type == 0 {
			field.Type = DatabaseFieldTypeText
		}
		field.IsSystemField = false
		normalized = append(normalized, field)
		seen[field.Name] = struct{}{}
	}
	return normalized, nil
}

func isExternalDatabase(db *DatabaseEntity) bool {
	if db == nil {
		return false
	}
	dbType := strings.ToLower(strings.TrimSpace(db.Type))
	if dbType != "" && dbType != "managed" {
		return true
	}
	return strings.TrimSpace(db.Host) != ""
}

func isSystemDatabaseFieldName(name string) bool {
	switch name {
	case "id", "uuid", "bstudio_create_time":
		return true
	default:
		return false
	}
}

type TestConnectionResult struct {
	Success   bool
	Message   string
	Version   string
	LatencyMs int
}

func ExecuteDatabaseRuntimeOperation(ctx context.Context, repo DatabaseRepo, audit *DatabaseQueryAudit, databaseID int64, operation, filter string, limit int) (rows []*DatabaseRecord, durationMs int64, err error) {
	start := time.Now()
	operation = normalizeDatabaseRuntimeOperation(operation)
	if limit <= 0 {
		limit = 50
	}
	if audit == nil {
		audit = &DatabaseQueryAudit{}
	}
	audit.SourceID = databaseID
	audit.Operation = operation
	audit.Query = filter
	audit.InputJSON = EncodeDatabaseAuditJSON(map[string]any{"operation": operation, "filter": filter, "limit": limit})
	defer func() {
		durationMs = time.Since(start).Milliseconds()
		audit.OutputJSON = EncodeDatabaseAuditJSON(rows)
		audit.Status = databaseAuditStatus(err)
		audit.ErrorMessage = databaseAuditError(err)
		audit.DurationMs = durationMs
		auditID, recordErr := repo.RecordQuery(ctx, audit)
		if auditID > 0 {
			audit.ID = auditID
		}
		if recordErr != nil && err == nil {
			err = recordErr
		}
	}()

	db, err := repo.FindByID(ctx, databaseID)
	if err != nil {
		return nil, 0, err
	}
	if db != nil {
		audit.TableID = db.TableID
	}
	if db != nil && db.Status != 1 {
		return nil, 0, fmt.Errorf("database %d is disabled for runtime calls", databaseID)
	}
	if db != nil && db.RuntimeAccessDisabled {
		return nil, 0, fmt.Errorf("database %d is disabled for runtime calls", databaseID)
	}
	// 外部数据库尚未实现直连查询引擎，明确返回 501，避免误查本地托管表 database_record。
	if db != nil && isExternalDatabase(db) {
		return nil, 0, errors.New(http.StatusNotImplemented, "EXTERNAL_DATABASE_NOT_IMPLEMENTED", "外部数据库直查功能规划中，暂不支持运行时查询或变更")
	}
	if db != nil && db.RwMode == 2 && isDatabaseRuntimeMutation(operation) {
		return nil, 0, fmt.Errorf("database %d is read-only for runtime operation %s", databaseID, operation)
	}
	if isDatabaseRuntimeMutation(operation) {
		params, parseErr := parseDatabaseRuntimeParams(filter, limit)
		if parseErr != nil {
			return nil, 0, parseErr
		}
		rows, err = applyDatabaseRuntimeMutation(ctx, repo, databaseID, operation, params)
		return rows, 0, err
	}

	records, _, err := repo.QueryRecords(ctx, databaseID, DatabaseRecordQueryOptions{
		Filter: strings.TrimSpace(filter),
		Offset: 0,
		Limit:  limit,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]*DatabaseRecord, 0, len(records))
	for _, r := range records {
		if r == nil {
			continue
		}
		out = append(out, &DatabaseRecord{ID: r.ID, Values: r.Values})
	}
	return out, 0, nil
}

func normalizeDatabaseRuntimeOperation(operation string) string {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "insert", "update", "delete":
		return strings.ToLower(strings.TrimSpace(operation))
	default:
		return "query"
	}
}

func isDatabaseRuntimeMutation(operation string) bool {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "insert", "update", "delete":
		return true
	default:
		return false
	}
}

func databaseRecordMatchesFilter(r *DatabaseRecord, filter string) bool {
	if r == nil {
		return false
	}
	for _, v := range r.Values {
		if strings.Contains(strings.ToLower(v), filter) {
			return true
		}
	}
	return strings.Contains(strings.ToLower(r.ID), filter)
}

func parseDatabaseRuntimeParams(filter string, limit int) (map[string]string, error) {
	params := map[string]string{}
	filter = strings.TrimSpace(filter)
	if filter != "" && strings.HasPrefix(filter, "{") {
		if err := json.Unmarshal([]byte(filter), &params); err != nil {
			return nil, errors.BadRequest("DATABASE_RUNTIME", "变更参数无效")
		}
		return params, nil
	}
	if filter != "" {
		params["filter"] = filter
	}
	if limit > 0 {
		params["limit"] = fmt.Sprintf("%d", limit)
	}
	return params, nil
}

func applyDatabaseRuntimeMutation(ctx context.Context, repo DatabaseRepo, databaseID int64, operation string, params map[string]string) ([]*DatabaseRecord, error) {
	switch normalizeDatabaseRuntimeOperation(operation) {
	case "insert":
		values := parseDatabaseRuntimeRecordValues(params)
		id := strings.TrimSpace(params["id"])
		if id == "" {
			if metadata, ok := workflowruntime.CallMetadataFromContext(ctx); ok && metadata.IdempotencyKey != "" {
				// A replay of the same logical trpc task overwrites the same
				// managed record instead of inserting a duplicate row.
				id = "rec_" + strings.TrimPrefix(metadata.IdempotencyKey, "mindcore-wf-")
			} else {
				id = fmt.Sprintf("rec_%d", time.Now().UnixNano())
			}
		}
		record := &DatabaseRecord{ID: id, Values: values}
		if _, err := repo.ApplyRecordChanges(ctx, databaseID, DatabaseRecordChanges{Add: []*DatabaseRecord{record}}); err != nil {
			return nil, err
		}
		return []*DatabaseRecord{record}, nil
	case "update":
		id := strings.TrimSpace(params["id"])
		if id == "" {
			return nil, fmt.Errorf("database update requires id")
		}
		values := parseDatabaseRuntimeRecordValues(params)
		record := &DatabaseRecord{ID: id, Values: values}
		merged, err := repo.ApplyRecordChanges(ctx, databaseID, DatabaseRecordChanges{
			Alter: []*DatabaseRecord{record}, MergeAlterValues: true,
		})
		if err != nil {
			return nil, err
		}
		for _, item := range merged {
			if item != nil && item.ID == id {
				return []*DatabaseRecord{item}, nil
			}
		}
		return nil, fmt.Errorf("record %q not found after update", id)
	case "delete":
		id := strings.TrimSpace(params["id"])
		if id == "" {
			return nil, fmt.Errorf("database delete requires id")
		}
		if _, err := repo.ApplyRecordChanges(ctx, databaseID, DatabaseRecordChanges{Delete: []*DatabaseRecord{{ID: id}}}); err != nil {
			return nil, err
		}
		return []*DatabaseRecord{{ID: id, Values: map[string]string{"id": id, "deleted": "true"}}}, nil
	default:
		return nil, fmt.Errorf("unsupported database operation %q", operation)
	}
}

func parseDatabaseRuntimeRecordValues(params map[string]string) map[string]string {
	if raw := strings.TrimSpace(params["values_json"]); raw != "" {
		out := map[string]string{}
		if err := json.Unmarshal([]byte(raw), &out); err == nil {
			return out
		}
	}
	out := map[string]string{}
	for k, v := range params {
		if k == "id" || k == "values_json" || k == "filter" {
			continue
		}
		out[k] = v
	}
	return out
}

func EncodeDatabaseAuditJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(data)
}

func databaseAuditStatus(err error) int {
	if err != nil {
		return 2
	}
	return 1
}

func databaseAuditError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (uc *DatabaseUsecase) TestDatabaseConnection(ctx context.Context, db *DatabaseEntity) (*TestConnectionResult, error) {
	if uc.connectionTester == nil {
		return nil, fmt.Errorf("database connection tester is not configured")
	}
	return uc.connectionTester.TestConnection(ctx, db)
}

func (uc *DatabaseUsecase) CreateDatabase(ctx context.Context, req *v1.CreateDatabaseRequest) (*v1.Database, error) {
	claims, ok := authn.FromContext(ctx)
	if !ok {
		return nil, authn.ErrUnauthorized
	}
	tenantID := claims.TenantID
	entity := &DatabaseEntity{
		Name:                  req.Name,
		Type:                  req.Type,
		Host:                  req.Host,
		Port:                  int(req.Port),
		Username:              req.Username,
		Password:              req.Password,
		Database:              req.Database,
		TenantID:              tenantID,
		Status:                1,
		TableDesc:             req.TableDesc,
		IconURI:               req.IconUri,
		FieldList:             protoFieldsToBiz(req.FieldList),
		RwMode:                int(req.RwMode),
		RuntimeAccessDisabled: req.RuntimeAccessDisabled,
	}
	if err := uc.normalizeDatabase(entity); err != nil {
		return nil, err
	}
	created, err := uc.repo.Save(ctx, entity)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(created), nil
}

func (uc *DatabaseUsecase) UpdateDatabase(ctx context.Context, req *v1.UpdateDatabaseRequest) (*v1.Database, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		existing.Name = *req.Name
	}
	if req.Type != nil {
		existing.Type = *req.Type
	}
	if req.Host != nil {
		existing.Host = *req.Host
	}
	if req.Port != nil {
		existing.Port = int(*req.Port)
	}
	if req.Username != nil {
		existing.Username = *req.Username
	}
	if req.Password != nil {
		pw := strings.TrimSpace(*req.Password)
		if pw != "" && pw != databaseMaskedSecret {
			existing.Password = *req.Password
		} else {
			// 留空或传入脱敏占位符时置空，由数据层保留原有已加密密码。
			existing.Password = ""
		}
	} else {
		existing.Password = ""
	}
	if req.Database != nil {
		existing.Database = *req.Database
	}
	if req.Status != nil {
		existing.Status = int(*req.Status)
	}
	if req.TableDesc != nil {
		existing.TableDesc = *req.TableDesc
	}
	if req.IconUri != nil {
		existing.IconURI = *req.IconUri
	}
	if len(req.FieldList) > 0 {
		existing.FieldList = protoFieldsToBiz(req.FieldList)
	}
	if req.RwMode != nil {
		existing.RwMode = int(*req.RwMode)
	}
	if req.RuntimeAccessDisabled != nil {
		existing.RuntimeAccessDisabled = *req.RuntimeAccessDisabled
	}
	if err := uc.normalizeDatabase(existing); err != nil {
		return nil, err
	}
	updated, err := uc.repo.Update(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(updated), nil
}

func (uc *DatabaseUsecase) DeleteDatabase(ctx context.Context, req *v1.DeleteDatabaseRequest) (*v1.Database, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	existing, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if err := uc.repo.Delete(ctx, req.Id); err != nil {
		return nil, err
	}
	existing.Status = 3
	return convertDatabaseToProto(existing), nil
}

func (uc *DatabaseUsecase) GetDatabase(ctx context.Context, req *v1.GetDatabaseRequest) (*v1.Database, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	entity, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(entity), nil
}

func (uc *DatabaseUsecase) ListDatabases(ctx context.Context, req *v1.ListDatabasesRequest) (*v1.ListDatabasesResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	items, total, err := uc.repo.List(ctx, querybiz.WithPage(int(page), int(pageSize)), querybiz.ListFilterByKeyword(req.Filter), querybiz.WithOrderBy(req.OrderBy))
	if err != nil {
		return nil, err
	}
	resp := make([]*v1.Database, 0, len(items))
	for _, item := range items {
		resp = append(resp, convertDatabaseToProto(item))
	}
	return &v1.ListDatabasesResponse{Items: resp, Total: int32(total)}, nil
}

func protoRecordToBiz(r *v1.DatabaseRecord) *DatabaseRecord {
	if r == nil {
		return nil
	}
	values := r.Values
	if values == nil {
		values = map[string]string{}
	}
	return &DatabaseRecord{ID: r.Id, Values: values}
}

func recordToProto(r *DatabaseRecord) *v1.DatabaseRecord {
	if r == nil {
		return nil
	}
	values := r.Values
	if values == nil {
		values = map[string]string{}
	}
	return &v1.DatabaseRecord{Id: r.ID, Values: values}
}

func (uc *DatabaseUsecase) ListDatabaseRecords(ctx context.Context, req *v1.ListDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	pageItems, total, err := uc.repo.QueryRecords(ctx, req.DatabaseId, DatabaseRecordQueryOptions{
		Offset: offset,
		Limit:  pageSize,
	})
	if err != nil {
		return nil, err
	}
	items := make([]*v1.DatabaseRecord, 0, len(pageItems))
	for _, r := range pageItems {
		items = append(items, recordToProto(r))
	}
	return &v1.ListDatabaseRecordsResponse{
		Items:   items,
		Total:   int32(total),
		HasMore: offset+len(items) < total,
	}, nil
}

func (uc *DatabaseUsecase) UpdateDatabaseRecords(ctx context.Context, req *v1.UpdateDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	add := make([]*DatabaseRecord, 0, len(req.RecordDataAdd))
	for _, r := range req.RecordDataAdd {
		br := protoRecordToBiz(r)
		if br == nil {
			continue
		}
		if br.ID == "" {
			br.ID = fmt.Sprintf("rec_%d", time.Now().UnixNano())
		}
		add = append(add, br)
	}
	alter := make([]*DatabaseRecord, 0, len(req.RecordDataAlter))
	for _, r := range req.RecordDataAlter {
		if br := protoRecordToBiz(r); br != nil {
			alter = append(alter, br)
		}
	}
	del := make([]*DatabaseRecord, 0, len(req.RecordDataDelete))
	for _, r := range req.RecordDataDelete {
		if br := protoRecordToBiz(r); br != nil {
			del = append(del, br)
		}
	}
	merged, err := uc.repo.ApplyRecordChanges(ctx, req.DatabaseId, DatabaseRecordChanges{Add: add, Alter: alter, Delete: del})
	if err != nil {
		return nil, err
	}
	items := make([]*v1.DatabaseRecord, 0, len(merged))
	for _, r := range merged {
		items = append(items, recordToProto(r))
	}
	return &v1.ListDatabaseRecordsResponse{Items: items, Total: int32(len(items))}, nil
}

func (uc *DatabaseUsecase) ResetDatabaseRecords(ctx context.Context, req *v1.ResetDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	if err := uc.repo.SaveRecords(ctx, req.DatabaseId, []*DatabaseRecord{}); err != nil {
		return nil, err
	}
	return &v1.ListDatabaseRecordsResponse{Items: []*v1.DatabaseRecord{}, Total: 0}, nil
}

func (uc *DatabaseUsecase) RunDatabaseValidation(ctx context.Context, req *v1.RunDatabaseValidationRequest) (*v1.RunDatabaseValidationResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	operation := normalizeDatabaseRuntimeOperation(req.Operation)
	limit := int(req.Limit)
	if limit <= 0 {
		limit = 50
	}
	filter := req.Filter
	if isDatabaseRuntimeMutation(operation) {
		params, parseErr := parseDatabaseRuntimeParams(filter, limit)
		if parseErr == nil {
			if strings.TrimSpace(req.RecordId) != "" {
				params["id"] = strings.TrimSpace(req.RecordId)
			}
			if strings.TrimSpace(req.ValuesJson) != "" {
				params["values_json"] = req.ValuesJson
			}
			filter = EncodeDatabaseAuditJSON(params)
		}
	}
	audit := &DatabaseQueryAudit{}
	rows, durationMs, runErr := ExecuteDatabaseRuntimeOperation(ctx, uc.repo, audit, req.DatabaseId, operation, filter, limit)
	items := make([]*v1.DatabaseRecord, 0, len(rows))
	for _, row := range rows {
		items = append(items, recordToProto(row))
	}
	resp := &v1.RunDatabaseValidationResponse{
		Success:       runErr == nil,
		Operation:     operation,
		DurationMs:    durationMs,
		AffectedCount: int32(len(items)),
		Items:         items,
		AuditTable:    "database_query_log",
		AuditId:       audit.ID,
	}
	if runErr != nil {
		resp.Message = runErr.Error()
		return resp, nil
	}
	resp.Message = fmt.Sprintf("%s completed, %d record(s) affected", operation, len(items))
	return resp, nil
}

func (uc *DatabaseUsecase) ListDatabasesByAgent(ctx context.Context, req *v1.ListDatabasesByAgentRequest) (*v1.ListDatabasesByAgentResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	items, err := uc.repo.ListByAgentID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	resp := make([]*v1.Database, 0, len(items))
	for _, item := range items {
		resp = append(resp, convertDatabaseToProto(item))
	}
	return &v1.ListDatabasesByAgentResponse{Items: resp}, nil
}

func (uc *DatabaseUsecase) TestDatabaseConnectionForService(ctx context.Context, req *v1.TestDatabaseConnectionRequest) (*v1.TestConnectionResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	entity, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return testConnectionToProto(uc.TestDatabaseConnection(ctx, entity))
}

func (uc *DatabaseUsecase) TestDatabaseConfig(ctx context.Context, req *v1.TestDatabaseConfigRequest) (*v1.TestConnectionResponse, error) {
	if _, ok := authn.FromContext(ctx); !ok {
		return nil, authn.ErrUnauthorized
	}
	return testConnectionToProto(uc.TestDatabaseConnection(ctx, &DatabaseEntity{
		Name:     req.Name,
		Type:     req.Type,
		Host:     req.Host,
		Port:     int(req.Port),
		Username: req.Username,
		Password: req.Password,
		Database: req.Database,
	}))
}

func testConnectionToProto(result *TestConnectionResult, err error) (*v1.TestConnectionResponse, error) {
	if err != nil {
		return nil, err
	}
	return &v1.TestConnectionResponse{
		Success:   result.Success,
		Message:   result.Message,
		Version:   result.Version,
		LatencyMs: int32(result.LatencyMs),
	}, nil
}

func protoFieldsToBiz(fields []*v1.DatabaseField) []*DatabaseField {
	out := make([]*DatabaseField, 0, len(fields))
	for _, f := range fields {
		if f == nil {
			continue
		}
		out = append(out, &DatabaseField{
			ID:            f.Id,
			Name:          f.Name,
			Desc:          f.Desc,
			Type:          DatabaseFieldType(f.Type),
			MustRequired:  f.MustRequired,
			IsSystemField: f.IsSystemField,
		})
	}
	return out
}

func convertDatabaseToProto(m *DatabaseEntity) *v1.Database {
	fields := make([]*v1.DatabaseField, 0, len(m.FieldList))
	for _, f := range m.FieldList {
		if f == nil {
			continue
		}
		fields = append(fields, &v1.DatabaseField{
			Id:            f.ID,
			Name:          f.Name,
			Desc:          f.Desc,
			Type:          v1.DatabaseFieldType(f.Type),
			MustRequired:  f.MustRequired,
			IsSystemField: f.IsSystemField,
		})
	}
	return &v1.Database{
		Id:                    m.ID,
		TenantId:              m.TenantID,
		Name:                  m.Name,
		Type:                  m.Type,
		Host:                  m.Host,
		Port:                  int32(m.Port),
		Username:              m.Username,
		Password:              "",
		Database:              m.Database,
		Status:                int32(m.Status),
		TableDesc:             m.TableDesc,
		IconUri:               m.IconURI,
		FieldList:             fields,
		RwMode:                int32(m.RwMode),
		RuntimeAccessDisabled: m.RuntimeAccessDisabled,
		RecordCount:           int32(m.RecordCount),
		CreatedAt:             timestamppb.New(m.CreatedAt),
		UpdatedAt:             timestamppb.New(m.UpdatedAt),
	}
}
