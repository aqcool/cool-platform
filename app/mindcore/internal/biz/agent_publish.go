package biz

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/auth"
	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

// AgentPublishOrchestrator runs the Coze-style agent publish cascade in Biz.
type AgentPublishOrchestrator struct {
	agentRepo        AgentRepo
	versionRepo      AgentVersionRepo
	publishRepo      AgentPublishRepo
	toolPublish      AgentToolPublishRepo
	pluginPublisher  PluginPublisher
	shortcutRepo     ShortcutCommandRepo
	dbPublish        AgentDatabasePublishRepo
	varsPublisher    VariablesMetaPublisher
	validator        AgentResourceValidator
	publishInfoRepo  AgentPublishInfoRepo
	connectorCatalog ConnectorCatalogRepo
	log              *log.Helper
}

// NewAgentPublishOrchestrator wires publish cascade dependencies.
func NewAgentPublishOrchestrator(
	agentRepo AgentRepo,
	versionRepo AgentVersionRepo,
	publishRepo AgentPublishRepo,
	toolPublish AgentToolPublishRepo,
	pluginPublisher PluginPublisher,
	shortcutRepo ShortcutCommandRepo,
	dbPublish AgentDatabasePublishRepo,
	varsPublisher VariablesMetaPublisher,
	validator AgentResourceValidator,
	publishInfoRepo AgentPublishInfoRepo,
	connectorCatalog ConnectorCatalogRepo,
	logger log.Logger,
) *AgentPublishOrchestrator {
	return &AgentPublishOrchestrator{
		agentRepo:        agentRepo,
		versionRepo:      versionRepo,
		publishRepo:      publishRepo,
		toolPublish:      toolPublish,
		pluginPublisher:  pluginPublisher,
		shortcutRepo:     shortcutRepo,
		dbPublish:        dbPublish,
		varsPublisher:    varsPublisher,
		validator:        validator,
		publishInfoRepo:  publishInfoRepo,
		connectorCatalog: connectorCatalog,
		log:              log.NewHelper(logger),
	}
}

// AgentPublishRequest carries publish inputs.
type AgentPublishRequest struct {
	AgentID      int64
	VersionID    int64
	PublisherID  int64
	TenantID     int64
	ConnectorIDs []int64
}

// AgentPublishResult is the outcome of a full publish cascade.
type AgentPublishResult struct {
	Version       *ent.SingleAgentVersion
	PublishRecord *ent.SingleAgentPublish
	Agent         *ent.Agent
}

// Publish runs validate → variables → tools → shortcuts → databases → audit record → status.
func (o *AgentPublishOrchestrator) Publish(ctx context.Context, req AgentPublishRequest) (*AgentPublishResult, error) {
	version, err := o.versionRepo.FindByID(ctx, req.VersionID)
	if err != nil {
		return nil, err
	}
	if version.AgentID != req.AgentID {
		return nil, errors.BadRequest("Agent", "version does not belong to agent")
	}
	if version.Status == 2 {
		return nil, errors.BadRequest("Agent", "version is already published")
	}

	agent, err := o.agentRepo.FindByID(ctx, req.AgentID)
	if err != nil {
		return nil, err
	}
	if req.TenantID > 0 && agent.TenantID != req.TenantID {
		return nil, auth.ErrForbidden
	}

	cfg, err := decodeAgentVersionConfig(version.ConfigJSON)
	if err != nil {
		return nil, errors.BadRequest("Agent", "invalid version config_json")
	}
	// Draft rows must match the version being published, not only the latest agent row edits.
	if syncErr := o.SyncResourceDrafts(ctx, req.AgentID, cfg); syncErr != nil {
		return nil, syncErr
	}
	refs := parseAgentResourceRefs(cfg)
	if err := o.validator.ValidateAgentResourceRefs(ctx, agent.TenantID, refs); err != nil {
		return nil, err
	}

	versionKey := publishVersionKey(version)

	if refs.VariablesMetaID > 0 && o.varsPublisher != nil {
		newMetaID, pubErr := o.varsPublisher.PublishMeta(ctx, refs.VariablesMetaID, versionKey)
		if pubErr != nil {
			return nil, pubErr
		}
		refs.VariablesMetaID = newMetaID
		cfg = applyVariablesMetaID(cfg, newMetaID)
		version.ConfigJSON = mustMarshalAgentConfig(cfg)
	}

	if o.pluginPublisher != nil && len(refs.PluginIDs) > 0 {
		if pubErr := o.pluginPublisher.PublishAgentPlugins(ctx, refs.PluginIDs, versionKey, "agent publish"); pubErr != nil {
			return nil, pubErr
		}
	}

	if o.toolPublish != nil {
		drafts, listErr := o.toolPublish.ListDraftsByAgentID(ctx, req.AgentID)
		if listErr != nil {
			return nil, listErr
		}
		if len(drafts) > 0 {
			if err := o.toolPublish.BatchCreateVersions(ctx, req.AgentID, versionKey, drafts); err != nil {
				return nil, err
			}
		}
	}

	if o.shortcutRepo != nil {
		cmdIDs := refs.ShortcutCommandIDs
		if len(cmdIDs) == 0 {
			drafts, listErr := o.shortcutRepo.ListDraftByAgentID(ctx, req.AgentID)
			if listErr != nil {
				return nil, listErr
			}
			for _, d := range drafts {
				if d.CommandID > 0 {
					cmdIDs = append(cmdIDs, d.CommandID)
				}
			}
			cmdIDs = appendUniqueInt64(nil, cmdIDs...)
		}
		objectID := req.AgentID
		if pubErr := o.shortcutRepo.PublishCommands(ctx, objectID, cmdIDs); pubErr != nil {
			return nil, pubErr
		}
	}

	if o.dbPublish != nil {
		if _, pubErr := o.dbPublish.PublishDatabasesForAgent(ctx, req.AgentID); pubErr != nil {
			return nil, pubErr
		}
	}

	now := time.Now()
	version.Status = 2
	version.PublishedBy = req.PublisherID
	version.PublishedAt = now
	version.UpdatedAt = now

	updatedVersion, err := o.versionRepo.Update(ctx, version)
	if err != nil {
		return nil, err
	}

	applyAgentVersionConfigToEntity(agent, cfg)
	agent.Status = 2
	agent.PublishedVersion = int32(version.VersionNumber)
	updatedAgent, err := o.agentRepo.UpdateAgent(ctx, agent)
	if err != nil {
		return nil, err
	}

	// Coze application/singleagent/publish.go: SavePublishRecord before CreateSingleAgent per connector.
	createdRecord, err := o.publishRepo.Create(ctx, &ent.SingleAgentPublish{
		AgentID:     req.AgentID,
		VersionID:   updatedVersion.ID,
		PublishedBy: req.PublisherID,
		PublishedAt: now,
		Status:      1,
		TenantID:    agent.TenantID,
	})
	if err != nil {
		return nil, err
	}

	if len(req.ConnectorIDs) > 0 {
		for _, connectorID := range req.ConnectorIDs {
			if !PublishConnectorIDWhitelist[connectorID] {
				return nil, errors.BadRequest("Agent", "connector not allowed")
			}
			if _, err := o.versionRepo.UpsertConnectorPublishedVersion(ctx, req.AgentID, connectorID, versionKey, updatedVersion); err != nil {
				return nil, err
			}
		}
		if err := o.recordConnectorPublish(ctx, req.AgentID, req.ConnectorIDs, versionKey); err != nil {
			return nil, err
		}
	}

	return &AgentPublishResult{
		Version:       updatedVersion,
		PublishRecord: createdRecord,
		Agent:         updatedAgent,
	}, nil
}

func (o *AgentPublishOrchestrator) recordConnectorPublish(ctx context.Context, agentID int64, connectorIDs []int64, versionKey string) error {
	for _, id := range connectorIDs {
		if !PublishConnectorIDWhitelist[id] {
			return errors.BadRequest("Agent", "connector not allowed")
		}
	}
	info, err := o.publishInfoRepo.Get(ctx, agentID)
	if err != nil {
		return err
	}
	nowMS := time.Now().UnixMilli()
	info.LastPublishTimeMS = nowMS
	if info.ConnectorID2PublishTime == nil {
		info.ConnectorID2PublishTime = map[int64]int64{}
	}
	if info.ConnectorType2Version == nil {
		info.ConnectorType2Version = map[string]string{}
	}
	for _, id := range connectorIDs {
		info.ConnectorID2PublishTime[id] = nowMS
		if t := connectorTypeByID(id); t != "" {
			info.ConnectorType2Version[t] = versionKey
		}
	}
	return o.publishInfoRepo.Save(ctx, info)
}

// ListPublishConnectors returns connector list with publish state from KV + catalog.
func (o *AgentPublishOrchestrator) ListPublishConnectors(ctx context.Context, agentID int64) ([]PublishConnectorListItem, error) {
	catalog, err := o.connectorCatalog.ListPublishConnectors(ctx)
	if err != nil {
		return nil, err
	}
	info, err := o.publishInfoRepo.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}
	items := make([]PublishConnectorListItem, 0, len(catalog))
	for _, c := range catalog {
		publishMS, _ := info.ConnectorID2PublishTime[c.ID]
		isPublished := publishMS > 0
		isLast := info.LastPublishTimeMS > 0 && info.LastPublishTimeMS == publishMS
		items = append(items, PublishConnectorListItem{
			ConnectorType:     c.Type,
			ConnectorName:     c.Name,
			ConnectorIcon:     c.Icon,
			IsPublished:       isPublished,
			PublishedAt:       publishMS,
			PublishedVersion:  info.ConnectorType2Version[c.Type],
			IsLastPublished:   isLast,
		})
	}
	return items, nil
}

// GetPublishedConnector returns one connector's publish state.
func (o *AgentPublishOrchestrator) GetPublishedConnector(ctx context.Context, agentID int64, connectorType string) (*PublishConnectorListItem, error) {
	items, err := o.ListPublishConnectors(ctx, agentID)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.ConnectorType == connectorType {
			if item.IsPublished && item.PublishedVersion != "" {
				if connectorID, ok := connectorIDByType(connectorType); ok {
					if v, verr := o.versionRepo.FindByAgentConnectorAndVersionName(ctx, agentID, connectorID, item.PublishedVersion); verr == nil && v != nil {
						item.Config = v.ConfigJSON
					}
				}
			}
			return &item, nil
		}
	}
	return nil, errors.NotFound("Connector", "connector type not found")
}

// ResolveOnlineVersion returns the published snapshot for a connector channel (Coze GetOnlineAgent).
func (o *AgentPublishOrchestrator) ResolveOnlineVersion(ctx context.Context, agentID int64, connectorType, version string) (*ent.SingleAgentVersion, error) {
	if connectorType == "" {
		if version != "" {
			return o.versionRepo.FindByAgentIDAndVersionName(ctx, agentID, version)
		}
		return o.versionRepo.FindLatestPublishedByAgentID(ctx, agentID)
	}
	connectorID, ok := connectorIDByType(connectorType)
	if !ok {
		return nil, errors.BadRequest("Agent", "invalid connector type")
	}
	versionKey := version
	if versionKey == "" {
		info, err := o.publishInfoRepo.Get(ctx, agentID)
		if err != nil {
			return nil, err
		}
		versionKey = info.ConnectorType2Version[connectorType]
		if versionKey == "" {
			return nil, errors.NotFound("Agent", "connector not published")
		}
	}
	v, err := o.versionRepo.FindByAgentConnectorAndVersionName(ctx, agentID, connectorID, versionKey)
	if err != nil {
		if errors.IsNotFound(err) {
			return o.versionRepo.FindLatestPublishedByConnector(ctx, agentID, connectorID)
		}
		return nil, err
	}
	return v, nil
}

// UnpublishConnector clears publish metadata for a connector channel.
func (o *AgentPublishOrchestrator) UnpublishConnector(ctx context.Context, agentID int64, connectorType string) error {
	id, ok := connectorIDByType(connectorType)
	if !ok {
		return errors.BadRequest("Agent", "invalid connector type")
	}
	info, err := o.publishInfoRepo.Get(ctx, agentID)
	if err != nil {
		return err
	}
	delete(info.ConnectorID2PublishTime, id)
	delete(info.ConnectorType2Version, connectorType)
	return o.publishInfoRepo.Save(ctx, info)
}

// PublishConnector binds a published agent snapshot to a connector channel.
func (o *AgentPublishOrchestrator) PublishConnector(ctx context.Context, agentID int64, connectorType, versionKey string) error {
	id, ok := connectorIDByType(connectorType)
	if !ok || !PublishConnectorIDWhitelist[id] {
		return errors.BadRequest("Agent", "invalid connector type")
	}
	agent, err := o.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return err
	}
	if agent.Status != 2 {
		return errors.BadRequest("Agent", "agent must be published before connector bind")
	}
	if versionKey == "" {
		versionKey = strconv.Itoa(int(agent.PublishedVersion))
	}
	var source *ent.SingleAgentVersion
	if versionKey != "" {
		source, _ = o.versionRepo.FindByAgentIDAndVersionName(ctx, agentID, versionKey)
	}
	if source == nil {
		source, err = o.versionRepo.FindLatestPublishedByAgentID(ctx, agentID)
		if err != nil {
			return err
		}
	}
	if _, err := o.versionRepo.UpsertConnectorPublishedVersion(ctx, agentID, id, versionKey, source); err != nil {
		return err
	}
	return o.recordConnectorPublish(ctx, agentID, []int64{id}, versionKey)
}

// PublishConnectorListItem is the biz view for API mapping.
type PublishConnectorListItem struct {
	ConnectorType    string
	ConnectorName    string
	ConnectorIcon    string
	IsPublished      bool
	PublishedAt      int64
	PublishedVersion string
	IsLastPublished  bool
	Config           string
}

func publishVersionKey(v *ent.SingleAgentVersion) string {
	if v.VersionName != "" {
		return v.VersionName
	}
	return strconv.Itoa(v.VersionNumber)
}

func connectorTypeByID(id int64) string {
	for _, c := range PublishConnectorCatalog {
		if c.ID == id {
			return c.Type
		}
	}
	return ""
}

func connectorIDByType(connectorType string) (int64, bool) {
	for _, c := range PublishConnectorCatalog {
		if c.Type == connectorType {
			return c.ID, true
		}
	}
	return 0, false
}

func decodeAgentVersionConfig(raw string) (*AgentVersionConfig, error) {
	if raw == "" {
		return &AgentVersionConfig{}, nil
	}
	var cfg AgentVersionConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func mustMarshalAgentConfig(cfg *AgentVersionConfig) string {
	b, err := json.Marshal(cfg)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func applyVariablesMetaID(cfg *AgentVersionConfig, metaID int64) *AgentVersionConfig {
	if cfg == nil {
		cfg = &AgentVersionConfig{}
	}
	var tools map[string]any
	if cfg.ToolsConfig == "" {
		tools = map[string]any{}
	} else if err := json.Unmarshal([]byte(cfg.ToolsConfig), &tools); err != nil {
		tools = map[string]any{}
	}
	tools["variables_meta_id"] = metaID
	b, _ := json.Marshal(tools)
	cfg.ToolsConfig = string(b)
	return cfg
}
