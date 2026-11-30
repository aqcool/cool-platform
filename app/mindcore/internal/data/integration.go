package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	integrationbiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/integration"
	querybiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/query"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent"
	entagent "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/agent"
	entcredential "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/credential"
	entintegration "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integration"
	entcapability "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationcapability"
	entusage "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/integrationusage"
	entknowledge "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/predicate"
	entworkflow "github.com/aqcool/cool-platform/app/mindcore/internal/data/ent/workflow"
	"github.com/aqcool/cool-platform/app/mindcore/internal/infra/crypto"
	infraintegration "github.com/aqcool/cool-platform/app/mindcore/internal/infra/integration"
	"github.com/yitter/idgenerator-go/idgen"
)

type integrationRepo struct {
	data *Data
	log  *slog.Logger
}

func NewIntegrationRepo(data *Data, logger *slog.Logger) *integrationRepo {
	return &integrationRepo{data: data, log: logger.With("module", "data/integration")}
}

func (r *integrationRepo) FindByID(ctx context.Context, id int64) (*ent.Integration, error) {
	query := r.data.db.Integration.Query().
		Where(entintegration.IDEQ(id), entintegration.DeletedAtIsNil()).
		WithCredential().
		WithCapabilities(func(q *ent.IntegrationCapabilityQuery) {
			q.Where(entcapability.DeletedAtIsNil()).Order(ent.Asc(entcapability.FieldPriority), ent.Asc(entcapability.FieldName))
		})
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(entintegration.TenantIDEQ(tenantID))
	}
	instance, err := query.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, integrationbiz.ErrIntegrationNotFound
	}
	return instance, err
}

func (r *integrationRepo) ListIntegrations(ctx context.Context, opts ...querybiz.ListOption) ([]*ent.Integration, int, error) {
	options := &querybiz.ListOptions{Limit: 20}
	for _, option := range opts {
		option(options)
	}
	conditions := []predicate.Integration{entintegration.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, entintegration.TenantIDEQ(tenantID))
	}
	if options.IntegrationStatus != nil {
		conditions = append(conditions, entintegration.StatusEQ(entintegration.Status(*options.IntegrationStatus)))
	}
	if options.HealthStatus != nil {
		conditions = append(conditions, entintegration.HealthStatusEQ(entintegration.HealthStatus(*options.HealthStatus)))
	}
	category := strings.TrimSpace(options.Category)
	if category == "" && options.IntegrationType != "" {
		category = options.IntegrationType
	}
	if category != "" {
		conditions = append(conditions, entintegration.HasCapabilitiesWith(entcapability.CategoryEQ(entcapability.Category(category)), entcapability.DeletedAtIsNil()))
	}
	if keyword := strings.TrimSpace(options.Keyword); keyword != "" {
		conditions = append(conditions, entintegration.Or(
			entintegration.NameContainsFold(keyword),
			entintegration.DescriptionContainsFold(keyword),
			entintegration.ProviderKeyContainsFold(keyword),
			entintegration.EndpointContainsFold(keyword),
		))
	}
	base := r.data.db.Integration.Query().Where(conditions...)
	total, err := base.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	query := base.WithCapabilities(func(q *ent.IntegrationCapabilityQuery) {
		q.Where(entcapability.DeletedAtIsNil()).Order(ent.Asc(entcapability.FieldPriority), ent.Asc(entcapability.FieldName))
	}).Order(ent.Desc(entintegration.FieldUpdatedAt))
	if options.Offset > 0 {
		query.Offset(options.Offset)
	}
	if options.Limit > 0 {
		query.Limit(options.Limit)
	}
	items, err := query.All(ctx)
	return items, total, err
}

func (r *integrationRepo) CreateIntegration(ctx context.Context, instance *ent.Integration, credential *integrationbiz.CredentialMutation, capabilities []*ent.IntegrationCapability) (*ent.Integration, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	var credentialID *int64
	if credential != nil {
		created, err := r.createCredential(ctx, tx, credential)
		if err != nil {
			_ = tx.Rollback()
			return nil, err
		}
		credentialID = &created.ID
	}
	created, err := tx.Integration.Create().
		SetID(idgen.NextId()).
		SetTenantID(instance.TenantID).
		SetCreatorID(instance.CreatorID).
		SetNillableCredentialID(credentialID).
		SetTemplateKey(instance.TemplateKey).
		SetProviderKey(instance.ProviderKey).
		SetDefinitionVersion(instance.DefinitionVersion).
		SetName(instance.Name).
		SetDescription(instance.Description).
		SetEndpoint(instance.Endpoint).
		SetRegion(instance.Region).
		SetConfig(nonNilMap(instance.Config)).
		SetStatus(instance.Status).
		SetHealthStatus(instance.HealthStatus).
		SetNillableLastTestAt(instance.LastTestAt).
		Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	for _, capability := range capabilities {
		capability.IntegrationID = created.ID
		if _, err := createCapabilityInTx(ctx, tx, capability); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, created.ID)
}

func (r *integrationRepo) UpdateIntegration(ctx context.Context, instance *ent.Integration, credential *integrationbiz.CredentialMutation) (*ent.Integration, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	credentialID := instance.CredentialID
	if credential != nil {
		if credential.ID > 0 {
			if err := r.updateCredential(ctx, tx, credential); err != nil {
				_ = tx.Rollback()
				return nil, err
			}
			credentialID = &credential.ID
		} else {
			created, err := r.createCredential(ctx, tx, credential)
			if err != nil {
				_ = tx.Rollback()
				return nil, err
			}
			credentialID = &created.ID
		}
	}
	update := tx.Integration.UpdateOneID(instance.ID).
		Where(entintegration.DeletedAtIsNil()).
		SetNillableCredentialID(credentialID).
		SetName(instance.Name).
		SetDescription(instance.Description).
		SetEndpoint(instance.Endpoint).
		SetRegion(instance.Region).
		SetConfig(nonNilMap(instance.Config)).
		SetStatus(instance.Status).
		SetHealthStatus(instance.HealthStatus).
		SetLastErrorCode(instance.LastErrorCode).
		SetLastErrorMessage(instance.LastErrorMessage)
	if instance.LastTestAt == nil {
		update.ClearLastTestAt()
	} else {
		update.SetLastTestAt(*instance.LastTestAt)
	}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entintegration.TenantIDEQ(tenantID))
	}
	if _, err := update.Save(ctx); err != nil {
		_ = tx.Rollback()
		if ent.IsNotFound(err) {
			return nil, integrationbiz.ErrIntegrationNotFound
		}
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, instance.ID)
}

func (r *integrationRepo) DeleteIntegration(ctx context.Context, id int64) error {
	instance, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}
	now := time.Now()
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return err
	}
	capConditions := []predicate.IntegrationCapability{entcapability.IntegrationIDEQ(id), entcapability.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		capConditions = append(capConditions, entcapability.TenantIDEQ(tenantID))
	}
	if _, err := tx.IntegrationCapability.Update().Where(capConditions...).SetDeletedAt(now).Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	update := tx.Integration.UpdateOneID(id).Where(entintegration.DeletedAtIsNil()).SetDeletedAt(now)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entintegration.TenantIDEQ(tenantID))
	}
	if _, err := update.Save(ctx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if instance.CredentialID != nil {
		credentialUpdate := tx.Credential.UpdateOneID(*instance.CredentialID).Where(entcredential.DeletedAtIsNil()).SetDeletedAt(now)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			credentialUpdate.Where(entcredential.TenantIDEQ(tenantID))
		}
		if _, err := credentialUpdate.Save(ctx); err != nil && !ent.IsNotFound(err) {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *integrationRepo) SetIntegrationStatus(ctx context.Context, id int64, status string) (*ent.Integration, error) {
	update := r.data.db.Integration.UpdateOneID(id).Where(entintegration.DeletedAtIsNil()).SetStatus(entintegration.Status(status))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entintegration.TenantIDEQ(tenantID))
	}
	if _, err := update.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return nil, integrationbiz.ErrIntegrationNotFound
		}
		return nil, err
	}
	return r.FindByID(ctx, id)
}

func (r *integrationRepo) SetIntegrationTestResult(ctx context.Context, id int64, status string, health string, result *infraintegration.TestResult, testedAt time.Time) (*ent.Integration, error) {
	instance, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	lastErrorCode, lastErrorMessage := result.ErrorCode, result.Message
	if result.Success {
		lastErrorCode, lastErrorMessage = "", ""
	}
	update := tx.Integration.UpdateOneID(id).
		Where(entintegration.DeletedAtIsNil()).
		SetStatus(entintegration.Status(status)).
		SetHealthStatus(entintegration.HealthStatus(health)).
		SetLastTestAt(testedAt).
		SetLastErrorCode(lastErrorCode).
		SetLastErrorMessage(lastErrorMessage)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entintegration.TenantIDEQ(tenantID))
	}
	if _, err := update.Save(ctx); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if instance.CredentialID != nil {
		credentialStatus := entcredential.StatusInvalid
		if result.Success {
			credentialStatus = entcredential.StatusValid
		}
		credentialUpdate := tx.Credential.UpdateOneID(*instance.CredentialID).
			Where(entcredential.DeletedAtIsNil()).
			SetStatus(credentialStatus).
			SetLastValidatedAt(testedAt)
		if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
			credentialUpdate.Where(entcredential.TenantIDEQ(tenantID))
		}
		if _, err := credentialUpdate.Save(ctx); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

func (r *integrationRepo) LoadCredential(ctx context.Context, integrationID int64) (map[string]any, *ent.Credential, error) {
	query := r.data.db.Integration.Query().Where(entintegration.IDEQ(integrationID), entintegration.DeletedAtIsNil()).WithCredential()
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		query.Where(entintegration.TenantIDEQ(tenantID))
	}
	instance, err := query.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil, integrationbiz.ErrIntegrationNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	credential := instance.Edges.Credential
	if credential == nil {
		return map[string]any{}, nil, nil
	}
	plain, err := crypto.Decrypt(credential.EncryptedPayload, r.data.encryptionKey)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypt credential %d: %w", credential.ID, err)
	}
	payload := map[string]any{}
	if err := json.Unmarshal([]byte(plain), &payload); err != nil {
		return nil, nil, fmt.Errorf("decode credential %d: %w", credential.ID, err)
	}
	return payload, credential, nil
}

func (r *integrationRepo) ListCapabilities(ctx context.Context, integrationID int64) ([]*ent.IntegrationCapability, error) {
	conditions := []predicate.IntegrationCapability{entcapability.IntegrationIDEQ(integrationID), entcapability.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, entcapability.TenantIDEQ(tenantID))
	}
	return r.data.db.IntegrationCapability.Query().Where(conditions...).Order(ent.Asc(entcapability.FieldPriority), ent.Asc(entcapability.FieldName)).All(ctx)
}

func (r *integrationRepo) FindCapabilityByID(ctx context.Context, id int64) (*ent.IntegrationCapability, error) {
	conditions := []predicate.IntegrationCapability{entcapability.IDEQ(id), entcapability.DeletedAtIsNil()}
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		conditions = append(conditions, entcapability.TenantIDEQ(tenantID))
	}
	item, err := r.data.db.IntegrationCapability.Query().Where(conditions...).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, integrationbiz.ErrIntegrationCapabilityNotFound
	}
	return item, err
}

func (r *integrationRepo) CreateCapability(ctx context.Context, item *ent.IntegrationCapability) (*ent.IntegrationCapability, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	if item.IsDefault {
		if err := clearCapabilityDefault(ctx, tx, item.TenantID, item.IntegrationID, item.CapabilityType, 0); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	created, err := createCapabilityInTx(ctx, tx, item)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return created, nil
}

func createCapabilityInTx(ctx context.Context, tx *ent.Tx, item *ent.IntegrationCapability) (*ent.IntegrationCapability, error) {
	return tx.IntegrationCapability.Create().
		SetID(idgen.NextId()).
		SetTenantID(item.TenantID).
		SetIntegrationID(item.IntegrationID).
		SetCategory(item.Category).
		SetCapabilityType(item.CapabilityType).
		SetAdapterKey(item.AdapterKey).
		SetExternalID(item.ExternalID).
		SetName(item.Name).
		SetDescription(item.Description).
		SetExecutionMode(item.ExecutionMode).
		SetStatus(item.Status).
		SetIsDefault(item.IsDefault).
		SetPriority(item.Priority).
		SetNillableContextWindow(item.ContextWindow).
		SetNillableMaxOutputTokens(item.MaxOutputTokens).
		SetNillableDimensions(item.Dimensions).
		SetFeatures(nonNilStrings(item.Features)).
		SetInputModalities(nonNilStrings(item.InputModalities)).
		SetOutputModalities(nonNilStrings(item.OutputModalities)).
		SetSupportedFormats(nonNilStrings(item.SupportedFormats)).
		SetBillingRates(nonNilBillingRates(item.BillingRates)).
		SetMetadataAvailable(item.MetadataAvailable).
		Save(ctx)
}

func (r *integrationRepo) UpdateCapability(ctx context.Context, item *ent.IntegrationCapability) (*ent.IntegrationCapability, error) {
	tx, err := r.data.db.Tx(ctx)
	if err != nil {
		return nil, err
	}
	if item.IsDefault {
		if err := clearCapabilityDefault(ctx, tx, item.TenantID, item.IntegrationID, item.CapabilityType, item.ID); err != nil {
			_ = tx.Rollback()
			return nil, err
		}
	}
	update := tx.IntegrationCapability.UpdateOneID(item.ID).
		Where(entcapability.DeletedAtIsNil()).
		SetAdapterKey(item.AdapterKey).
		SetExternalID(item.ExternalID).
		SetName(item.Name).
		SetDescription(item.Description).
		SetExecutionMode(item.ExecutionMode).
		SetIsDefault(item.IsDefault).
		SetPriority(item.Priority).
		SetNillableContextWindow(item.ContextWindow).
		SetNillableMaxOutputTokens(item.MaxOutputTokens).
		SetNillableDimensions(item.Dimensions).
		SetFeatures(nonNilStrings(item.Features)).
		SetInputModalities(nonNilStrings(item.InputModalities)).
		SetOutputModalities(nonNilStrings(item.OutputModalities)).
		SetSupportedFormats(nonNilStrings(item.SupportedFormats)).
		SetBillingRates(nonNilBillingRates(item.BillingRates)).
		SetMetadataAvailable(item.MetadataAvailable)
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entcapability.TenantIDEQ(tenantID))
	}
	updated, err := update.Save(ctx)
	if err != nil {
		_ = tx.Rollback()
		if ent.IsNotFound(err) {
			return nil, integrationbiz.ErrIntegrationCapabilityNotFound
		}
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return updated, nil
}

func (r *integrationRepo) DeleteCapability(ctx context.Context, id int64) error {
	update := r.data.db.IntegrationCapability.UpdateOneID(id).Where(entcapability.DeletedAtIsNil()).SetDeletedAt(time.Now())
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entcapability.TenantIDEQ(tenantID))
	}
	_, err := update.Save(ctx)
	if ent.IsNotFound(err) {
		return integrationbiz.ErrIntegrationCapabilityNotFound
	}
	return err
}

func (r *integrationRepo) SetCapabilityStatus(ctx context.Context, id int64, status string) (*ent.IntegrationCapability, error) {
	update := r.data.db.IntegrationCapability.UpdateOneID(id).Where(entcapability.DeletedAtIsNil()).SetStatus(entcapability.Status(status))
	if tenantID := TenantIDFromCtx(ctx); tenantID > 0 {
		update.Where(entcapability.TenantIDEQ(tenantID))
	}
	item, err := update.Save(ctx)
	if ent.IsNotFound(err) {
		return nil, integrationbiz.ErrIntegrationCapabilityNotFound
	}
	return item, err
}

func (r *integrationRepo) FindCapabilityReferences(ctx context.Context, integrationID, capabilityID int64) ([]integrationbiz.IntegrationReference, error) {
	tenantID := TenantIDFromCtx(ctx)
	capabilityIDs := map[int64]struct{}{}
	if capabilityID > 0 {
		capabilityIDs[capabilityID] = struct{}{}
	} else {
		capabilities, err := r.ListCapabilities(ctx, integrationID)
		if err != nil {
			return nil, err
		}
		for _, capability := range capabilities {
			capabilityIDs[capability.ID] = struct{}{}
		}
	}
	agentConditions := []predicate.Agent{entagent.DeletedAtIsNil()}
	workflowConditions := []predicate.Workflow{entworkflow.DeletedAtIsNil()}
	knowledgeConditions := []predicate.Knowledge{entknowledge.DeletedAtIsNil()}
	if tenantID > 0 {
		agentConditions = append(agentConditions, entagent.TenantIDEQ(tenantID))
		workflowConditions = append(workflowConditions, entworkflow.TenantIDEQ(tenantID))
		knowledgeConditions = append(knowledgeConditions, entknowledge.TenantIDEQ(tenantID))
	}
	agents, err := r.data.db.Agent.Query().Where(agentConditions...).All(ctx)
	if err != nil {
		return nil, err
	}
	workflows, err := r.data.db.Workflow.Query().Where(workflowConditions...).All(ctx)
	if err != nil {
		return nil, err
	}
	knowledges, err := r.data.db.Knowledge.Query().Where(knowledgeConditions...).All(ctx)
	if err != nil {
		return nil, err
	}
	refs := make([]integrationbiz.IntegrationReference, 0)
	for _, agent := range agents {
		if containsCapabilityReference(agent.ModelConfig, integrationID, capabilityIDs) || containsCapabilityReference(agent.BotExtInfo, integrationID, capabilityIDs) {
			refs = append(refs, integrationbiz.IntegrationReference{ResourceType: "agent", ResourceID: agent.ID, ResourceName: agent.Name})
		}
	}
	for _, workflow := range workflows {
		if containsCapabilityReference(workflow.Canvas, integrationID, capabilityIDs) {
			refs = append(refs, integrationbiz.IntegrationReference{ResourceType: "workflow", ResourceID: workflow.ID, ResourceName: workflow.Name})
		}
	}
	for _, kb := range knowledges {
		if containsCapabilityReferenceValue(kb.ModelBindings, integrationID, capabilityIDs) {
			refs = append(refs, integrationbiz.IntegrationReference{ResourceType: "knowledge", ResourceID: kb.ID, ResourceName: kb.Name})
		}
	}
	return refs, nil
}

func (r *integrationRepo) CreateIntegrationUsage(ctx context.Context, usage *ent.IntegrationUsage) error {
	now := time.Now().UTC()
	_, err := r.data.db.IntegrationUsage.Create().
		SetID(idgen.NextId()).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		SetTenantID(usage.TenantID).
		SetIntegrationID(usage.IntegrationID).
		SetCapabilityID(usage.CapabilityID).
		SetSourceType(usage.SourceType).
		SetSourceID(usage.SourceID).
		SetUserID(usage.UserID).
		SetOperationKey(usage.OperationKey).
		SetRequestID(usage.RequestID).
		SetAttempt(usage.Attempt).
		SetProviderRequestID(usage.ProviderRequestID).
		SetTraceID(usage.TraceID).
		SetSpanID(usage.SpanID).
		SetStatus(usage.Status).
		SetUsageSource(usage.UsageSource).
		SetDurationMs(usage.DurationMs).
		SetInputTokens(usage.InputTokens).
		SetOutputTokens(usage.OutputTokens).
		SetCachedInputTokens(usage.CachedInputTokens).
		SetReasoningTokens(usage.ReasoningTokens).
		SetTotalTokens(usage.TotalTokens).
		SetImageCount(usage.ImageCount).
		SetVideoCount(usage.VideoCount).
		SetAudioDurationMs(usage.AudioDurationMs).
		SetCharacterCount(usage.CharacterCount).
		SetDocumentPageCount(usage.DocumentPageCount).
		SetCostMicros(usage.CostMicros).
		SetCurrency(usage.Currency).
		SetErrorCode(usage.ErrorCode).
		SetMetadata(nonNilMap(usage.Metadata)).
		Save(ctx)
	return err
}

const defaultMaxIntegrationUsageRows = 50000

func (r *integrationRepo) ListIntegrationUsage(ctx context.Context, query integrationbiz.IntegrationUsageQuery) ([]*ent.IntegrationUsage, error) {
	conditions := []predicate.IntegrationUsage{
		entusage.TenantIDEQ(query.TenantID),
		entusage.IntegrationIDEQ(query.IntegrationID),
		entusage.CreatedAtGTE(query.StartAt),
		entusage.CreatedAtLT(query.EndAt),
	}
	if query.CapabilityID > 0 {
		conditions = append(conditions, entusage.CapabilityIDEQ(query.CapabilityID))
	}
	return r.data.db.IntegrationUsage.Query().
		Where(conditions...).
		Order(ent.Asc(entusage.FieldCreatedAt)).
		Limit(defaultMaxIntegrationUsageRows).
		All(ctx)
}

func (r *integrationRepo) createCredential(ctx context.Context, tx *ent.Tx, mutation *integrationbiz.CredentialMutation) (*ent.Credential, error) {
	encrypted, err := r.encryptCredential(mutation.Payload)
	if err != nil {
		return nil, err
	}
	return tx.Credential.Create().
		SetID(idgen.NextId()).
		SetTenantID(mutation.TenantID).
		SetCreatorID(mutation.CreatorID).
		SetName(mutation.Name).
		SetCredentialType(mutation.CredentialType).
		SetSchemaKey(mutation.SchemaKey).
		SetSchemaVersion(mutation.SchemaVersion).
		SetEncryptedPayload(encrypted).
		SetDisplayHint(mutation.DisplayHint).
		SetStatus(entcredential.Status(mutation.Status)).
		SetEncryptionKeyVersion(1).
		Save(ctx)
}

func (r *integrationRepo) updateCredential(ctx context.Context, tx *ent.Tx, mutation *integrationbiz.CredentialMutation) error {
	encrypted, err := r.encryptCredential(mutation.Payload)
	if err != nil {
		return err
	}
	update := tx.Credential.UpdateOneID(mutation.ID).
		Where(entcredential.DeletedAtIsNil()).
		SetName(mutation.Name).
		SetCredentialType(mutation.CredentialType).
		SetSchemaKey(mutation.SchemaKey).
		SetSchemaVersion(mutation.SchemaVersion).
		SetEncryptedPayload(encrypted).
		SetDisplayHint(mutation.DisplayHint).
		SetStatus(entcredential.Status(mutation.Status)).
		ClearLastValidatedAt()
	if mutation.TenantID > 0 {
		update.Where(entcredential.TenantIDEQ(mutation.TenantID))
	}
	_, err = update.Save(ctx)
	return err
}

func (r *integrationRepo) encryptCredential(payload map[string]any) (string, error) {
	raw, err := json.Marshal(nonNilMap(payload))
	if err != nil {
		return "", err
	}
	if len(r.data.encryptionKey) != 32 {
		return "", integrationbiz.ErrSecretEncryptionRequired
	}
	return crypto.Encrypt(string(raw), r.data.encryptionKey)
}

func clearCapabilityDefault(ctx context.Context, tx *ent.Tx, tenantID, integrationID int64, capabilityType string, exceptID int64) error {
	conditions := []predicate.IntegrationCapability{
		entcapability.TenantIDEQ(tenantID),
		entcapability.IntegrationIDEQ(integrationID),
		entcapability.CapabilityTypeEQ(capabilityType),
		entcapability.DeletedAtIsNil(),
	}
	if exceptID > 0 {
		conditions = append(conditions, entcapability.IDNEQ(exceptID))
	}
	_, err := tx.IntegrationCapability.Update().Where(conditions...).SetIsDefault(false).Save(ctx)
	return err
}

func containsCapabilityReference(raw string, integrationID int64, capabilityIDs map[int64]struct{}) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return false
	}
	return containsCapabilityReferenceValue(value, integrationID, capabilityIDs)
}

func containsCapabilityReferenceValue(value any, integrationID int64, capabilityIDs map[int64]struct{}) bool {
	switch current := value.(type) {
	case map[string]any:
		refIntegrationID := referenceID(current["integration_id"])
		refCapabilityID := referenceID(current["capability_id"])
		if _, ok := capabilityIDs[refCapabilityID]; ok && (refIntegrationID == 0 || refIntegrationID == integrationID) {
			return true
		}
		for _, nested := range current {
			if containsCapabilityReferenceValue(nested, integrationID, capabilityIDs) {
				return true
			}
		}
	case []any:
		for _, nested := range current {
			if containsCapabilityReferenceValue(nested, integrationID, capabilityIDs) {
				return true
			}
		}
	case string:
		return containsCapabilityReference(current, integrationID, capabilityIDs)
	}
	return false
}

func referenceID(value any) int64 {
	switch current := value.(type) {
	case json.Number:
		id, _ := current.Int64()
		return id
	case int64:
		return current
	case int:
		return int64(current)
	case float64:
		return int64(current)
	case string:
		id, _ := strconv.ParseInt(strings.TrimSpace(current), 10, 64)
		return id
	}
	return 0
}

func nonNilMap(value map[string]any) map[string]any {
	if value == nil {
		return map[string]any{}
	}
	return value
}

func nonNilStrings(value []string) []string {
	if value == nil {
		return []string{}
	}
	return value
}

func nonNilBillingRates(value []map[string]interface{}) []map[string]interface{} {
	if value == nil {
		return []map[string]interface{}{}
	}
	return value
}
