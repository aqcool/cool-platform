package biz

import (
	"context"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/go-kratos/kratos/v2/errors"
)

type mockAgentRepo struct {
	agent *ent.Agent
}

func (m *mockAgentRepo) FindByID(ctx context.Context, id int64) (*ent.Agent, error) {
	return m.agent, nil
}
func (m *mockAgentRepo) ListAgents(ctx context.Context, opts ...ListOption) ([]*ent.Agent, error) {
	return nil, nil
}
func (m *mockAgentRepo) CountAgents(ctx context.Context, opts ListOptions) (int, error) {
	return 0, nil
}
func (m *mockAgentRepo) CreateAgent(ctx context.Context, agent *ent.Agent) (*ent.Agent, error) {
	return agent, nil
}
func (m *mockAgentRepo) UpdateAgent(ctx context.Context, agent *ent.Agent) (*ent.Agent, error) {
	m.agent = agent
	return agent, nil
}
func (m *mockAgentRepo) DeleteAgent(ctx context.Context, id int64) error { return nil }
func (m *mockAgentRepo) ListByAppID(ctx context.Context, appID int64, limit int) ([]*ent.Agent, error) {
	return nil, nil
}
func (m *mockAgentRepo) ListByFolderID(ctx context.Context, folderID int64, status int, name string, page, pageSize int32, orderBy string) ([]*ent.Agent, error) {
	return nil, nil
}

type mockVersionRepo struct {
	version *ent.SingleAgentVersion
}

func (m *mockVersionRepo) FindByID(ctx context.Context, id int64) (*ent.SingleAgentVersion, error) {
	return m.version, nil
}
func (m *mockVersionRepo) Update(ctx context.Context, version *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	m.version = version
	return version, nil
}
func (m *mockVersionRepo) ListByAgentID(ctx context.Context, agentID int64, opts ...ListOption) ([]*ent.SingleAgentVersion, error) {
	return nil, nil
}
func (m *mockVersionRepo) CountByAgentID(ctx context.Context, agentID int64) (int, error) {
	return 0, nil
}
func (m *mockVersionRepo) Create(ctx context.Context, version *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	return version, nil
}
func (m *mockVersionRepo) GetLatestVersionNumber(ctx context.Context, agentID int64) (int, error) {
	return 0, nil
}
func (m *mockVersionRepo) FindLatestPublishedByAgentID(ctx context.Context, agentID int64) (*ent.SingleAgentVersion, error) {
	return m.version, nil
}
func (m *mockVersionRepo) FindByAgentIDAndVersionName(ctx context.Context, agentID int64, versionName string) (*ent.SingleAgentVersion, error) {
	return nil, ErrAgentVersionNotFound
}
func (m *mockVersionRepo) FindByAgentConnectorAndVersionName(ctx context.Context, agentID, connectorID int64, versionName string) (*ent.SingleAgentVersion, error) {
	return m.version, nil
}
func (m *mockVersionRepo) FindLatestPublishedByConnector(ctx context.Context, agentID, connectorID int64) (*ent.SingleAgentVersion, error) {
	return m.version, nil
}
func (m *mockVersionRepo) UpsertConnectorPublishedVersion(ctx context.Context, agentID, connectorID int64, versionKey string, source *ent.SingleAgentVersion) (*ent.SingleAgentVersion, error) {
	return source, nil
}

type mockPublishRepo struct {
	created *ent.SingleAgentPublish
}

func (m *mockPublishRepo) FindByID(ctx context.Context, id int64) (*ent.SingleAgentPublish, error) {
	return m.created, nil
}
func (m *mockPublishRepo) ListByAgentID(ctx context.Context, agentID int64, opts ...ListOption) ([]*ent.SingleAgentPublish, error) {
	return nil, nil
}
func (m *mockPublishRepo) CountByAgentID(ctx context.Context, agentID int64) (int, error) {
	return 0, nil
}
func (m *mockPublishRepo) Create(ctx context.Context, publish *ent.SingleAgentPublish) (*ent.SingleAgentPublish, error) {
	publish.ID = 99
	m.created = publish
	return publish, nil
}

type mockValidator struct{}

func (mockValidator) ValidateAgentResourceRefs(ctx context.Context, tenantID int64, refs AgentResourceRefs) error {
	return nil
}

type mockToolPublish struct{}

func (mockToolPublish) ListDraftsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToolDraft, error) {
	return nil, nil
}
func (mockToolPublish) ReplaceToolDrafts(ctx context.Context, agentID int64, bindings []AgentToolBinding) error {
	return nil
}
func (mockToolPublish) BatchCreateVersions(ctx context.Context, agentID int64, agentVersion string, drafts []*ent.AgentToolDraft) error {
	return nil
}

type mockShortcutRepo struct{}

func (mockShortcutRepo) ListDraftByAgentID(ctx context.Context, agentID int64) ([]*ent.ShortcutCommand, error) {
	return nil, nil
}
func (mockShortcutRepo) ListDraftByObjectAndCommandIDs(ctx context.Context, objectID int64, commandIDs []int64) ([]*ent.ShortcutCommand, error) {
	return nil, nil
}
func (mockShortcutRepo) PublishCommands(ctx context.Context, objectID int64, commandIDs []int64) error {
	return nil
}
func (mockShortcutRepo) Create(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error) {
	return cmd, nil
}
func (mockShortcutRepo) Update(ctx context.Context, cmd *ent.ShortcutCommand) (*ent.ShortcutCommand, error) {
	return cmd, nil
}
func (mockShortcutRepo) FindByID(ctx context.Context, id int64) (*ent.ShortcutCommand, error) {
	return nil, errors.NotFound("ShortcutCommand", "not found")
}
func (mockShortcutRepo) Delete(ctx context.Context, id int64) error { return nil }
func (mockShortcutRepo) ListByAgentID(ctx context.Context, agentID int64, isOnline int32, opts ...ListOption) ([]*ent.ShortcutCommand, error) {
	return nil, nil
}
func (mockShortcutRepo) CountByAgentID(ctx context.Context, agentID int64, isOnline int32) (int, error) {
	return 0, nil
}
func (mockShortcutRepo) FindByCommandID(ctx context.Context, commandID int64) (*ent.ShortcutCommand, error) {
	return nil, errors.NotFound("ShortcutCommand", "not found")
}
func (mockShortcutRepo) BindDraftCommandsToAgent(ctx context.Context, agentID int64, commandIDs []int64) error {
	return nil
}

type mockDBPublish struct{}

func (mockDBPublish) ListDraftRelationsByAgentID(ctx context.Context, agentID int64) ([]*ent.AgentToDatabase, error) {
	return nil, nil
}
func (mockDBPublish) ReplaceDraftBindings(ctx context.Context, agentID int64, databaseIDs []int64) error {
	return nil
}
func (mockDBPublish) PublishDatabasesForAgent(ctx context.Context, agentID int64) ([]*ent.OnlineDatabase, error) {
	return nil, nil
}

type mockVarsPublisher struct{}

func (mockVarsPublisher) PublishMeta(ctx context.Context, variableMetaID int64, version string) (int64, error) {
	return variableMetaID + 1, nil
}

type mockPublishInfo struct {
	info *AgentPublishInfo
}

func (m *mockPublishInfo) Get(ctx context.Context, agentID int64) (*AgentPublishInfo, error) {
	if m.info == nil {
		return &AgentPublishInfo{AgentID: agentID, ConnectorID2PublishTime: map[int64]int64{}}, nil
	}
	return m.info, nil
}
func (m *mockPublishInfo) Save(ctx context.Context, info *AgentPublishInfo) error {
	m.info = info
	return nil
}

type mockConnectorCatalog struct{}

func (mockConnectorCatalog) ListPublishConnectors(ctx context.Context) ([]PublishConnectorCatalogEntry, error) {
	return PublishConnectorCatalog, nil
}

func TestAgentPublishOrchestrator_PublishCreatesRecord(t *testing.T) {
	agent := &ent.Agent{ID: 1, TenantID: 10, Status: 1}
	version := &ent.SingleAgentVersion{
		ID:            5,
		AgentID:       1,
		VersionNumber: 1,
		VersionName:   "1.0.0",
		ConfigJSON:    `{"system_prompt":"hi","model":"gpt"}`,
		Status:        1,
	}
	orch := NewAgentPublishOrchestrator(
		&mockAgentRepo{agent: agent},
		&mockVersionRepo{version: version},
		&mockPublishRepo{},
		mockToolPublish{},
		nil,
		mockShortcutRepo{},
		mockDBPublish{},
		mockVarsPublisher{},
		mockValidator{},
		&mockPublishInfo{},
		mockConnectorCatalog{},
		nil,
	)
	result, err := orch.Publish(context.Background(), AgentPublishRequest{
		AgentID:     1,
		VersionID:   5,
		PublisherID: 42,
		TenantID:    10,
	})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if result.PublishRecord == nil || result.PublishRecord.ID != 99 {
		t.Fatalf("expected publish record created")
	}
	if result.Version.Status != 2 {
		t.Fatalf("expected published version status")
	}
	if agent.Status != 2 {
		t.Fatalf("expected agent status published")
	}
}

func TestAgentPublishOrchestrator_ListPublishConnectors(t *testing.T) {
	info := &AgentPublishInfo{
		AgentID:                 1,
		LastPublishTimeMS:       time.Now().UnixMilli(),
		ConnectorID2PublishTime: map[int64]int64{ConnectorIDAPI: time.Now().UnixMilli()},
		ConnectorType2Version:   map[string]string{"api": "1.0.0"},
	}
	orch := NewAgentPublishOrchestrator(nil, nil, nil, nil, nil, nil, nil, nil, nil, &mockPublishInfo{info: info}, mockConnectorCatalog{}, nil)
	items, err := orch.ListPublishConnectors(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != len(PublishConnectorCatalog) {
		t.Fatalf("expected %d connectors, got %d", len(PublishConnectorCatalog), len(items))
	}
}
