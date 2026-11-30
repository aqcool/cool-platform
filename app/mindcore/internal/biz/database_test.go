package biz

import (
	"context"
	"net/http"
	"strings"
	"testing"

	v1 "github.com/aqcool/cool-platform/api/gen/mindcore/v1"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/pkg/authn"
	"github.com/go-kratos/kratos/v3/errors"
)

type stubDatabaseRepo struct {
	entity      *DatabaseEntity
	updated     *DatabaseEntity
	queryCalled bool
	loadCalled  bool
	audits      []*DatabaseQueryAudit
}

func (s *stubDatabaseRepo) Save(_ context.Context, db *DatabaseEntity) (*DatabaseEntity, error) {
	s.entity = db
	return db, nil
}
func (s *stubDatabaseRepo) Update(_ context.Context, db *DatabaseEntity) (*DatabaseEntity, error) {
	s.updated = db
	return db, nil
}
func (s *stubDatabaseRepo) FindByID(_ context.Context, _ int64) (*DatabaseEntity, error) {
	return s.entity, nil
}
func (s *stubDatabaseRepo) List(_ context.Context, _ ...querybiz.ListOption) ([]*DatabaseEntity, int, error) {
	return nil, 0, nil
}
func (s *stubDatabaseRepo) ListByAgentID(_ context.Context, _ int64) ([]*DatabaseEntity, error) {
	return nil, nil
}
func (s *stubDatabaseRepo) Delete(_ context.Context, _ int64) error { return nil }
func (s *stubDatabaseRepo) LoadRecords(_ context.Context, _ int64) ([]*DatabaseRecord, error) {
	s.loadCalled = true
	return nil, nil
}
func (s *stubDatabaseRepo) QueryRecords(_ context.Context, _ int64, _ DatabaseRecordQueryOptions) ([]*DatabaseRecord, int, error) {
	s.queryCalled = true
	return []*DatabaseRecord{{ID: "rec_1", Values: map[string]string{"name": "ok"}}}, 1, nil
}
func (s *stubDatabaseRepo) SaveRecords(_ context.Context, _ int64, _ []*DatabaseRecord) error {
	return nil
}
func (s *stubDatabaseRepo) ApplyRecordChanges(_ context.Context, _ int64, _ DatabaseRecordChanges) ([]*DatabaseRecord, error) {
	return nil, nil
}
func (s *stubDatabaseRepo) RecordQuery(_ context.Context, audit *DatabaseQueryAudit) (int64, error) {
	s.audits = append(s.audits, audit)
	return int64(len(s.audits)), nil
}

func TestConvertDatabaseToProto_MasksPassword(t *testing.T) {
	proto := convertDatabaseToProto(&DatabaseEntity{
		ID:       10,
		Name:     "ext-mysql",
		Type:     "mysql",
		Host:     "db.example.com",
		Port:     3306,
		Username: "admin",
		Password: "super-secret-password",
		Database: "prod",
	})
	if proto.Password != "" {
		t.Fatalf("expected password to be stripped in proto response, got %q", proto.Password)
	}
}

func TestExecuteDatabaseRuntimeOperation_ExternalReturns501(t *testing.T) {
	repo := &stubDatabaseRepo{
		entity: &DatabaseEntity{
			ID:       101,
			TableID:  201,
			Name:     "external-pg",
			Type:     "postgresql",
			Host:     "db.example.com",
			Port:     5432,
			Status:   1,
			RwMode:   1,
			Database: "analytics",
		},
	}

	_, _, err := ExecuteDatabaseRuntimeOperation(context.Background(), repo, nil, 101, "query", "", 10)
	if err == nil {
		t.Fatal("expected 501 error for external database runtime operation")
	}
	se := errors.FromError(err)
	if se == nil || se.Code != http.StatusNotImplemented {
		t.Fatalf("expected HTTP 501 error, got %v (code=%d)", err, se.GetCode())
	}
	if repo.loadCalled || repo.queryCalled {
		t.Fatal("external database runtime call must not fall back to local managed database_record table")
	}
}

func TestExecuteDatabaseRuntimeOperation_ManagedQueriesRecords(t *testing.T) {
	repo := &stubDatabaseRepo{
		entity: &DatabaseEntity{
			ID:      102,
			TableID: 202,
			Name:    "managed-table",
			Type:    "managed",
			Status:  1,
			RwMode:  1,
		},
	}

	rows, _, err := ExecuteDatabaseRuntimeOperation(context.Background(), repo, nil, 102, "query", "", 10)
	if err != nil {
		t.Fatalf("unexpected error for managed database: %v", err)
	}
	if !repo.queryCalled || len(rows) != 1 || rows[0].ID != "rec_1" {
		t.Fatalf("expected managed query to return 1 record via QueryRecords, got %d (queryCalled=%v)", len(rows), repo.queryCalled)
	}
}

func TestNormalizeDatabaseFields_Validation(t *testing.T) {
	valid, err := normalizeDatabaseFields([]*DatabaseField{
		{Name: "user_name", Type: DatabaseFieldTypeText},
		{Name: "_score_1", Type: DatabaseFieldTypeNumber},
	})
	if err != nil {
		t.Fatalf("expected valid fields to pass, got %v", err)
	}
	if len(valid) != 5 { // 3 system fields + 2 custom fields
		t.Fatalf("expected 5 normalized fields, got %d", len(valid))
	}

	invalidNames := []string{
		"",
		"   ",
		"1starts_with_digit",
		"bad name",
		"name; DROP TABLE users;--",
		strings.Repeat("a", maxDatabaseFieldNameLen+1),
	}
	for _, name := range invalidNames {
		if _, err := normalizeDatabaseFields([]*DatabaseField{{Name: name}}); err == nil {
			t.Fatalf("expected field name %q to be rejected", name)
		}
	}
}

func TestUpdateDatabase_PreservesPasswordWhenBlankOrMasked(t *testing.T) {
	repo := &stubDatabaseRepo{
		entity: &DatabaseEntity{
			ID:       55,
			Name:     "ext",
			Type:     "mysql",
			Host:     "db.example.com",
			Port:     3306,
			Password: "original-secret",
			Status:   1,
		},
	}
	uc := NewDatabaseUsecase(repo, nil, nil)
	ctx := authn.NewContext(context.Background(), authn.Claims{SubjectType: authn.SubjectUser, SubjectID: "1", UserID: 1, TenantID: 1})

	masked := databaseMaskedSecret
	if _, err := uc.UpdateDatabase(ctx, &v1.UpdateDatabaseRequest{Id: 55, Password: &masked}); err != nil {
		t.Fatalf("UpdateDatabase failed: %v", err)
	}
	if repo.updated == nil || repo.updated.Password != "" {
		t.Fatalf("expected empty password sent to repo so existing encrypted password is preserved, got %q", repo.updated.Password)
	}

	newPW := "rotated-secret"
	if _, err := uc.UpdateDatabase(ctx, &v1.UpdateDatabaseRequest{Id: 55, Password: &newPW}); err != nil {
		t.Fatalf("UpdateDatabase with new password failed: %v", err)
	}
	if repo.updated.Password != "rotated-secret" {
		t.Fatalf("expected rotated password to be passed to repo, got %q", repo.updated.Password)
	}
}
