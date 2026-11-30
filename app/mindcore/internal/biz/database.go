package biz

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	v1 "github.com/aqcool/cool-platform/api/mindcore/v1"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/log"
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
	systemFieldID         int64 = -1
	systemFieldPlatform   int64 = -2
	systemFieldUUID       int64 = -3
	systemFieldCreateTime int64 = -4
)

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

type DatabaseRepo interface {
	Save(context.Context, *ent.Database) (*ent.Database, error)
	Update(context.Context, *ent.Database) (*ent.Database, error)
	FindByID(context.Context, int64) (*ent.Database, error)
	List(context.Context, ...ListOption) ([]*ent.Database, error)
	ListByAgentID(context.Context, int64) ([]*ent.Database, error)
	Count(context.Context, ListOptions) (int, error)
	Delete(context.Context, int64) error
	SaveDraftRecords(context.Context, int64, []*DatabaseRecord) (*ent.Database, error)
	LoadDraftRecords(context.Context, int64) ([]*DatabaseRecord, error)
	LoadOnlineRecords(context.Context, int64) ([]*DatabaseRecord, error)
	SaveOnlineRecords(context.Context, int64, []*DatabaseRecord) error
}

type DatabaseUsecase struct {
	repo DatabaseRepo
	log  *log.Helper
}

func NewDatabaseUsecase(repo DatabaseRepo, logger log.Logger) *DatabaseUsecase {
	return &DatabaseUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *DatabaseUsecase) normalizeDatabase(db *ent.Database) {
	if db.Type == "" {
		db.Type = "table"
	}
	if db.RwMode == 0 {
		db.RwMode = 3
	}
	fields := DecodeDatabaseFields(db.FieldListJSON)
	if len(fields) == 0 {
		fields = defaultDatabaseFields()
		db.FieldListJSON = EncodeDatabaseFields(fields)
		return
	}
	fields = normalizeDatabaseFields(fields)
	db.FieldListJSON = EncodeDatabaseFields(fields)
}

func defaultDatabaseFields() []*DatabaseField {
	fields := append(systemDatabaseFields(), []*DatabaseField{
		{ID: time.Now().UnixNano(), Name: "name", Desc: "书名", Type: DatabaseFieldTypeText, MustRequired: true},
		{ID: time.Now().UnixNano() + 1, Name: "section", Desc: "章节", Type: DatabaseFieldTypeNumber},
		{ID: time.Now().UnixNano() + 2, Name: "note", Desc: "笔记", Type: DatabaseFieldTypeText},
	}...)
	return fields
}

func systemDatabaseFields() []*DatabaseField {
	return []*DatabaseField{
		{ID: systemFieldID, Name: "id", Desc: "数据 ID", Type: DatabaseFieldTypeNumber, MustRequired: true, IsSystemField: true},
		{ID: systemFieldPlatform, Name: "sys_platform", Desc: "平台来源", Type: DatabaseFieldTypeText, MustRequired: true, IsSystemField: true},
		{ID: systemFieldUUID, Name: "uuid", Desc: "用户 ID", Type: DatabaseFieldTypeText, MustRequired: true, IsSystemField: true},
		{ID: systemFieldCreateTime, Name: "bstudio_create_time", Desc: "创建时间", Type: DatabaseFieldTypeDate, MustRequired: true, IsSystemField: true},
	}
}

func normalizeDatabaseFields(fields []*DatabaseField) []*DatabaseField {
	systemByName := make(map[string]*DatabaseField)
	for _, field := range systemDatabaseFields() {
		systemByName[field.Name] = field
	}
	normalized := systemDatabaseFields()
	seen := map[string]struct{}{
		"id":                  {},
		"sys_platform":        {},
		"uuid":                {},
		"bstudio_create_time": {},
	}
	for _, field := range fields {
		if field == nil {
			continue
		}
		if systemField, ok := systemByName[field.Name]; ok {
			*field = *systemField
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
	return normalized
}

func (uc *DatabaseUsecase) normalizeRecordValues(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	return values
}

func (uc *DatabaseUsecase) normalizeRecord(id string, values map[string]string, isNew bool) map[string]string {
	normalized := uc.normalizeRecordValues(values)
	normalized["id"] = id
	if normalized["sys_platform"] == "" {
		normalized["sys_platform"] = "mindcore"
	}
	if normalized["uuid"] == "" {
		normalized["uuid"] = "0"
	}
	if isNew || normalized["bstudio_create_time"] == "" {
		normalized["bstudio_create_time"] = time.Now().Format(time.RFC3339)
	}
	return normalized
}

func isSystemDatabaseFieldName(name string) bool {
	switch name {
	case "id", "sys_platform", "uuid", "bstudio_create_time":
		return true
	default:
		return false
	}
}

func EncodeDatabaseFields(fields []*DatabaseField) string {
	if len(fields) == 0 {
		return "[]"
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func DecodeDatabaseFields(raw string) []*DatabaseField {
	if raw == "" {
		return []*DatabaseField{}
	}
	var fields []*DatabaseField
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return []*DatabaseField{}
	}
	return fields
}

func EncodeDatabaseRecords(records []*DatabaseRecord) string {
	if len(records) == 0 {
		return "[]"
	}
	data, err := json.Marshal(records)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func DecodeDatabaseRecords(raw string) []*DatabaseRecord {
	if raw == "" {
		return []*DatabaseRecord{}
	}
	var records []*DatabaseRecord
	if err := json.Unmarshal([]byte(raw), &records); err != nil {
		return []*DatabaseRecord{}
	}
	return records
}

// TestConnectionResult 连接测试结果
type TestConnectionResult struct {
	Success   bool
	Message   string
	Version   string
	LatencyMs int
}

// TestDatabaseConnection 测试数据库连接
func (uc *DatabaseUsecase) TestDatabaseConnection(ctx context.Context, db *ent.Database) (*TestConnectionResult, error) {
	start := time.Now()

	// 根据数据库类型选择驱动
	var driverName string
	switch db.Type {
	case "mysql":
		driverName = "mysql"
	case "postgresql":
		driverName = "postgres"
	default:
		return &TestConnectionResult{
			Success: false,
			Message: "unsupported database type: " + db.Type,
		}, nil
	}

	// 构建连接字符串
	var dsn string
	switch db.Type {
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?timeout=5s",
			db.Username, db.Password, db.Host, db.Port, db.Database)
	case "postgresql":
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable connect_timeout=5",
			db.Host, db.Port, db.Username, db.Password, db.Database)
	}

	// 尝试连接
	dbConn, err := sql.Open(driverName, dsn)
	if err != nil {
		return &TestConnectionResult{
			Success: false,
			Message: "failed to open connection: " + err.Error(),
		}, nil
	}
	defer dbConn.Close()

	// 测试连接
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = dbConn.PingContext(ctx)
	if err != nil {
		return &TestConnectionResult{
			Success: false,
			Message: "failed to ping database: " + err.Error(),
		}, nil
	}

	// 获取数据库版本
	var version string
	switch db.Type {
	case "mysql":
		row := dbConn.QueryRowContext(ctx, "SELECT VERSION()")
		if err := row.Scan(&version); err != nil {
			version = "unknown"
		}
	case "postgresql":
		row := dbConn.QueryRowContext(ctx, "SELECT version()")
		if err := row.Scan(&version); err != nil {
			version = "unknown"
		}
	}

	latency := int(time.Since(start).Milliseconds())

	return &TestConnectionResult{
		Success:   true,
		Message:   "connection successful",
		Version:   version,
		LatencyMs: latency,
	}, nil
}

// Service layer methods

func (uc *DatabaseUsecase) CreateDatabase(ctx context.Context, req *v1.CreateDatabaseRequest) (*v1.Database, error) {
	actor, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	po := &ent.Database{
		Name:     req.Name,
		Type:     req.Type,
		Host:     req.Host,
		Port:     int(req.Port),
		Username: req.Username,
		Password: req.Password,
		Database: req.Database,
		TenantID: actor.TenantID,
		Status:   1,
	}

	uc.normalizeDatabase(po)
	created, err := uc.repo.Save(ctx, po)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(created), nil
}

func (uc *DatabaseUsecase) UpdateDatabase(ctx context.Context, req *v1.UpdateDatabaseRequest) (*v1.Database, error) {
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
		existing.Password = *req.Password
	}
	if req.Database != nil {
		existing.Database = *req.Database
	}
	if req.Status != nil {
		existing.Status = int(*req.Status)
	}

	uc.normalizeDatabase(existing)
	updated, err := uc.repo.Update(ctx, existing)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(updated), nil
}

func (uc *DatabaseUsecase) DeleteDatabase(ctx context.Context, req *v1.DeleteDatabaseRequest) (*v1.Database, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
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
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	po, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertDatabaseToProto(po), nil
}

func (uc *DatabaseUsecase) ListDatabases(ctx context.Context, req *v1.ListDatabasesRequest) (*v1.ListDatabasesResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	pos, err := uc.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	total, err := uc.repo.Count(ctx, ListOptions{})
	if err != nil {
		return nil, err
	}

	items := make([]*v1.Database, 0, len(pos))
	for _, po := range pos {
		items = append(items, convertDatabaseToProto(po))
	}
	return &v1.ListDatabasesResponse{Items: items, Total: int32(total)}, nil
}

func protoRecordToBiz(r *v1.DatabaseRecord) *DatabaseRecord {
	if r == nil {
		return nil
	}
	vals := r.Values
	if vals == nil {
		vals = map[string]string{}
	}
	return &DatabaseRecord{ID: r.Id, Values: vals}
}

func recordToProto(r *DatabaseRecord) *v1.DatabaseRecord {
	if r == nil {
		return nil
	}
	vals := r.Values
	if vals == nil {
		vals = map[string]string{}
	}
	return &v1.DatabaseRecord{Id: r.ID, Values: vals}
}

func (uc *DatabaseUsecase) loadTableRecords(ctx context.Context, databaseID int64, online bool) ([]*DatabaseRecord, error) {
	if online {
		return uc.repo.LoadOnlineRecords(ctx, databaseID)
	}
	return uc.repo.LoadDraftRecords(ctx, databaseID)
}

func (uc *DatabaseUsecase) saveTableRecords(ctx context.Context, databaseID int64, online bool, records []*DatabaseRecord) error {
	if online {
		return uc.repo.SaveOnlineRecords(ctx, databaseID, records)
	}
	_, err := uc.repo.SaveDraftRecords(ctx, databaseID, records)
	return err
}

func (uc *DatabaseUsecase) ListDatabaseRecords(ctx context.Context, req *v1.ListDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	if _, err := uc.repo.FindByID(ctx, req.DatabaseId); err != nil {
		return nil, err
	}
	all, err := uc.loadTableRecords(ctx, req.DatabaseId, IsOnlineTableType(int32(req.TableType)))
	if err != nil {
		return nil, err
	}
	total := len(all)
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	pageSize := int(req.PageSize)
	if pageSize <= 0 {
		pageSize = 50
	}
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := make([]*v1.DatabaseRecord, 0, end-start)
	for _, r := range all[start:end] {
		items = append(items, recordToProto(r))
	}
	return &v1.ListDatabaseRecordsResponse{
		Items:   items,
		Total:   int32(total),
		HasMore: end < total,
	}, nil
}

func (uc *DatabaseUsecase) UpdateDatabaseRecords(ctx context.Context, req *v1.UpdateDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	if _, err := uc.repo.FindByID(ctx, req.DatabaseId); err != nil {
		return nil, err
	}
	online := IsOnlineTableType(int32(req.TableType))
	existing, err := uc.loadTableRecords(ctx, req.DatabaseId, online)
	if err != nil {
		return nil, err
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
	merged := MergeDatabaseRecords(existing, add, alter, del)
	if err := uc.saveTableRecords(ctx, req.DatabaseId, online, merged); err != nil {
		return nil, err
	}
	final := merged
	items := make([]*v1.DatabaseRecord, 0, len(final))
	for _, r := range final {
		items = append(items, recordToProto(r))
	}
	return &v1.ListDatabaseRecordsResponse{Items: items, Total: int32(len(final))}, nil
}

func (uc *DatabaseUsecase) ResetDatabaseRecords(ctx context.Context, req *v1.ResetDatabaseRecordsRequest) (*v1.ListDatabaseRecordsResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	if _, err := uc.repo.FindByID(ctx, req.DatabaseId); err != nil {
		return nil, err
	}
	online := IsOnlineTableType(int32(req.TableType))
	if err := uc.saveTableRecords(ctx, req.DatabaseId, online, []*DatabaseRecord{}); err != nil {
		return nil, err
	}
	return &v1.ListDatabaseRecordsResponse{Items: []*v1.DatabaseRecord{}, Total: 0}, nil
}

func (uc *DatabaseUsecase) ListDatabasesByAgent(ctx context.Context, req *v1.ListDatabasesByAgentRequest) (*v1.ListDatabasesByAgentResponse, error) {
	if _, ok := auth.FromContext(ctx); !ok {
		return nil, auth.ErrUnauthorized
	}
	pos, err := uc.repo.ListByAgentID(ctx, req.AgentId)
	if err != nil {
		return nil, err
	}
	items := make([]*v1.Database, 0, len(pos))
	for _, po := range pos {
		items = append(items, convertDatabaseToProto(po))
	}
	return &v1.ListDatabasesByAgentResponse{Items: items}, nil
}

func (uc *DatabaseUsecase) TestDatabaseConnectionForService(ctx context.Context, req *v1.TestDatabaseConnectionRequest) (*v1.TestConnectionResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	db, err := uc.repo.FindByID(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	result, err := uc.TestDatabaseConnection(ctx, db)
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

func (uc *DatabaseUsecase) TestDatabaseConfig(ctx context.Context, req *v1.TestDatabaseConfigRequest) (*v1.TestConnectionResponse, error) {
	_, ok := auth.FromContext(ctx)
	if !ok {
		return nil, auth.ErrUnauthorized
	}

	db := &ent.Database{
		Name:     req.Name,
		Type:     req.Type,
		Host:     req.Host,
		Port:     int(req.Port),
		Username: req.Username,
		Password: req.Password,
		Database: req.Database,
	}

	result, err := uc.TestDatabaseConnection(ctx, db)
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

// Type conversion functions

func convertDatabaseToProto(m *ent.Database) *v1.Database {
	fields := DecodeDatabaseFields(m.FieldListJSON)
	pbFields := make([]*v1.DatabaseField, 0, len(fields))
	for _, f := range fields {
		if f == nil {
			continue
		}
		pbFields = append(pbFields, &v1.DatabaseField{
			Id:            f.ID,
			Name:          f.Name,
			Desc:          f.Desc,
			Type:          v1.DatabaseFieldType(f.Type),
			MustRequired:  f.MustRequired,
			IsSystemField: f.IsSystemField,
		})
	}
	return &v1.Database{
		Id:              m.ID,
		TenantId:        m.TenantID,
		Name:            m.Name,
		Type:            m.Type,
		Host:            m.Host,
		Port:            int32(m.Port),
		Username:        m.Username,
		Password:        m.Password,
		Database:        m.Database,
		Status:          int32(m.Status),
		TableDesc:       m.TableDesc,
		IconUri:         m.IconURI,
		FieldList:       pbFields,
		RwMode:          int32(m.RwMode),
		PromptDisabled:  m.PromptDisabled,
		RecordCount:     int32(len(DecodeDatabaseRecords(m.RecordsJSON))),
		CreatedAt:       timestamppb.New(m.CreatedAt),
		UpdatedAt:       timestamppb.New(m.UpdatedAt),
	}
}