package openfga

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/pkg/config"
	openfga "github.com/openfga/go-sdk"
	"github.com/openfga/go-sdk/client"
)

const (
	defaultOpenFGAURL   = "http://127.0.0.1:8082"
	defaultStoreName    = "cool-platform"
	writeBatchChunkSize = 50
)

// Client 封装 OpenFGA SDK 客户端、Store/Model 初始化及批量读写能力。
type Client struct {
	sdk     *client.OpenFgaClient
	storeID string
	modelID string
	log     *slog.Logger
}

// NewClient 初始化 OpenFGA 客户端，并自动确保 Store 与授权模型就绪。
func NewClient(ctx context.Context, cfg *config.OpenFGA, logger *slog.Logger) (*Client, error) {
	apiURL := ""
	storeName := defaultStoreName
	storeID := ""
	modelID := ""
	if cfg != nil {
		apiURL = strings.TrimSpace(cfg.APIURL)
		if strings.TrimSpace(cfg.StoreName) != "" {
			storeName = strings.TrimSpace(cfg.StoreName)
		}
		storeID = strings.TrimSpace(cfg.StoreID)
		modelID = strings.TrimSpace(cfg.ModelID)
	}
	if apiURL == "" {
		apiURL = strings.TrimSpace(os.Getenv("OPENFGA_API_URL"))
	}
	if apiURL == "" {
		apiURL = defaultOpenFGAURL
	}

	sdk, err := client.NewSdkClient(&client.ClientConfiguration{
		ApiUrl:               apiURL,
		StoreId:              storeID,
		AuthorizationModelId: modelID,
	})
	if err != nil {
		return nil, fmt.Errorf("create openfga sdk client: %w", err)
	}

	if storeID == "" {
		storeID, err = ensureStore(ctx, sdk, storeName)
		if err != nil {
			return nil, fmt.Errorf("ensure openfga store %q: %w", storeName, err)
		}
		sdk.SetStoreId(storeID)
	}

	if modelID == "" {
		modelID, err = ensureAuthorizationModel(ctx, sdk, storeID, logger)
		if err != nil {
			return nil, fmt.Errorf("ensure openfga authorization model: %w", err)
		}
		sdk.SetAuthorizationModelId(modelID)
	}

	return &Client{
		sdk:     sdk,
		storeID: storeID,
		modelID: modelID,
		log:     logger,
	}, nil
}

// StoreID 返回当前使用的 OpenFGA Store ID。
func (c *Client) StoreID() string {
	return c.storeID
}

// ModelID 返回当前使用的 OpenFGA Authorization Model ID。
func (c *Client) ModelID() string {
	return c.modelID
}

func ensureStore(ctx context.Context, sdk *client.OpenFgaClient, storeName string) (string, error) {
	var continuationToken string
	for {
		opts := client.ClientListStoresOptions{
			Name: openfga.PtrString(storeName),
		}
		if continuationToken != "" {
			opts.ContinuationToken = openfga.PtrString(continuationToken)
		}
		resp, err := sdk.ListStores(ctx).Options(opts).Execute()
		if err != nil {
			return "", err
		}
		for _, store := range resp.Stores {
			if store.Name == storeName {
				return store.Id, nil
			}
		}
		if resp.ContinuationToken == "" {
			break
		}
		continuationToken = resp.ContinuationToken
	}

	created, err := sdk.CreateStore(ctx).Body(client.ClientCreateStoreRequest{
		Name: storeName,
	}).Execute()
	if err != nil {
		return "", err
	}
	return created.Id, nil
}

func ensureAuthorizationModel(ctx context.Context, sdk *client.OpenFgaClient, storeID string, logger *slog.Logger) (string, error) {
	resp, err := sdk.ReadAuthorizationModels(ctx).Options(client.ClientReadAuthorizationModelsOptions{
		StoreId: openfga.PtrString(storeID),
	}).Execute()
	if err != nil {
		return "", err
	}

	if len(resp.AuthorizationModels) > 0 {
		latest := resp.AuthorizationModels[0]
		if hasExpectedModelShape(latest) {
			return latest.Id, nil
		}
	}

	written, err := sdk.WriteAuthorizationModel(ctx).
		Body(AuthorizationModelRequest()).
		Options(client.ClientWriteAuthorizationModelOptions{
			StoreId: openfga.PtrString(storeID),
		}).
		Execute()
	if err != nil {
		return "", err
	}
	if logger != nil {
		logger.Info("initialized openfga authorization model", "store_id", storeID, "model_id", written.AuthorizationModelId)
	}
	return written.AuthorizationModelId, nil
}

func hasExpectedModelShape(model openfga.AuthorizationModel) bool {
	if model.SchemaVersion != modelSchemaVersion || len(model.TypeDefinitions) < expectedTypeCount {
		return false
	}
	if model.Conditions == nil {
		return false
	}
	_, hasTimeWindow := (*model.Conditions)[ConditionTimeWindow]
	if !hasTimeWindow {
		return false
	}
	typeSet := make(map[string]openfga.TypeDefinition, len(model.TypeDefinitions))
	for _, td := range model.TypeDefinitions {
		typeSet[td.Type] = td
	}
	if _, hasLegacyDept := typeSet["department"]; hasLegacyDept {
		return false
	}
	for _, required := range []string{"user", "tenant", "group", "application", "role", "permission"} {
		if _, ok := typeSet[required]; !ok {
			return false
		}
	}
	// 用户组需支持层级嵌套（child 与 member_or_sub）。
	groupDef, ok := typeSet["group"]
	if !ok || groupDef.Relations == nil {
		return false
	}
	if _, hasChild := (*groupDef.Relations)["child"]; !hasChild {
		return false
	}
	if _, hasMemberOrSub := (*groupDef.Relations)["member_or_sub"]; !hasMemberOrSub {
		return false
	}
	// 角色已拍平，不允许继续保留旧模型中的 role.child 层级继承关系；同时需包含复合角色关系 role.included_by。
	roleDef, ok := typeSet["role"]
	if !ok || roleDef.Relations == nil {
		return false
	}
	if _, hasChild := (*roleDef.Relations)["child"]; hasChild {
		return false
	}
	if _, hasIncludedBy := (*roleDef.Relations)["included_by"]; !hasIncludedBy {
		return false
	}
	return true
}

// Check 执行关系判定。
func (c *Client) Check(ctx context.Context, user, relation, object string, evalCtx *map[string]any) (bool, error) {
	resp, err := c.sdk.Check(ctx).
		Body(client.ClientCheckRequest{
			User:     user,
			Relation: relation,
			Object:   object,
			Context:  evalCtx,
		}).
		Options(client.ClientCheckOptions{
			StoreId:              openfga.PtrString(c.storeID),
			AuthorizationModelId: openfga.PtrString(c.modelID),
		}).
		Execute()
	if err != nil {
		return false, err
	}
	return resp.GetAllowed(), nil
}

// ListObjects 查询主体拥有指定关系的所有目标对象。
func (c *Client) ListObjects(ctx context.Context, user, relation, objType string, evalCtx *map[string]any) ([]string, error) {
	resp, err := c.sdk.ListObjects(ctx).
		Body(client.ClientListObjectsRequest{
			User:     user,
			Relation: relation,
			Type:     objType,
			Context:  evalCtx,
		}).
		Options(client.ClientListObjectsOptions{
			StoreId:              openfga.PtrString(c.storeID),
			AuthorizationModelId: openfga.PtrString(c.modelID),
		}).
		Execute()
	if err != nil {
		return nil, err
	}
	return resp.GetObjects(), nil
}

// ReadTuples 分页拉取匹配的原始 Tuple（过滤参数传 nil 表示通配）。
func (c *Client) ReadTuples(ctx context.Context, user, relation, object *string) ([]openfga.Tuple, error) {
	var all []openfga.Tuple
	var token string
	pageSize := int32(100)
	for {
		opts := client.ClientReadOptions{
			StoreId:  openfga.PtrString(c.storeID),
			PageSize: &pageSize,
		}
		if token != "" {
			opts.ContinuationToken = openfga.PtrString(token)
		}
		resp, err := c.sdk.Read(ctx).
			Body(client.ClientReadRequest{
				User:     user,
				Relation: relation,
				Object:   object,
			}).
			Options(opts).
			Execute()
		if err != nil {
			return nil, err
		}
		all = append(all, resp.Tuples...)
		if resp.ContinuationToken == "" {
			break
		}
		token = resp.ContinuationToken
	}
	return all, nil
}

// Write 幂等地分批执行删除与写入（先删后写，避免同请求内出现同一 Tuple 冲突）。
func (c *Client) Write(ctx context.Context, writes []client.ClientTupleKey, deletes []client.ClientTupleKeyWithoutCondition) error {
	conflictOpts := client.ClientWriteConflictOptions{
		OnDuplicateWrites: client.CLIENT_WRITE_REQUEST_ON_DUPLICATE_WRITES_IGNORE,
		OnMissingDeletes:  client.CLIENT_WRITE_REQUEST_ON_MISSING_DELETES_IGNORE,
	}
	opts := client.ClientWriteOptions{
		StoreId:              openfga.PtrString(c.storeID),
		AuthorizationModelId: openfga.PtrString(c.modelID),
		Conflict:             conflictOpts,
	}

	for start := 0; start < len(deletes); start += writeBatchChunkSize {
		end := start + writeBatchChunkSize
		if end > len(deletes) {
			end = len(deletes)
		}
		chunk := deletes[start:end]
		if _, err := c.sdk.Write(ctx).Body(client.ClientWriteRequest{
			Deletes: chunk,
		}).Options(opts).Execute(); err != nil {
			if !isTupleConflictErr(err) {
				return err
			}
			// 兼容 OpenFGA v1.8.x（服务端未实现 on_missing=ignore）：逐条执行并忽略不存在的删除项。
			for _, item := range chunk {
				if _, itemErr := c.sdk.Write(ctx).Body(client.ClientWriteRequest{
					Deletes: []client.ClientTupleKeyWithoutCondition{item},
				}).Options(opts).Execute(); itemErr != nil && !isTupleConflictErr(itemErr) {
					return itemErr
				}
			}
		}
	}

	for start := 0; start < len(writes); start += writeBatchChunkSize {
		end := start + writeBatchChunkSize
		if end > len(writes) {
			end = len(writes)
		}
		chunk := writes[start:end]
		if _, err := c.sdk.Write(ctx).Body(client.ClientWriteRequest{
			Writes: chunk,
		}).Options(opts).Execute(); err != nil {
			if !isTupleConflictErr(err) {
				return err
			}
			// 兼容 OpenFGA v1.8.x（服务端未实现 on_duplicate=ignore）：逐条执行并忽略已存在的相同元组。
			for _, item := range chunk {
				if _, itemErr := c.sdk.Write(ctx).Body(client.ClientWriteRequest{
					Writes: []client.ClientTupleKey{item},
				}).Options(opts).Execute(); itemErr != nil && !isTupleConflictErr(itemErr) {
					return itemErr
				}
			}
		}
	}

	return nil
}

func isTupleConflictErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "already existed") ||
		strings.Contains(msg, "already exists") ||
		strings.Contains(msg, "did not exist") ||
		strings.Contains(msg, "does not exist")
}

// BuildTimeWindowContext 构造 time_window 条件评估所需上下文。
func BuildTimeWindowContext(now time.Time) *map[string]any {
	ctxMap := map[string]any{
		"current_time": now.UTC().Format(time.RFC3339),
	}
	return &ctxMap
}

// BuildTimeWindowCondition 依据可选起止时间构造 OpenFGA 条件；起止均为空时返回 nil（长期有效）。
func BuildTimeWindowCondition(validFrom, validUntil *time.Time) *openfga.RelationshipCondition {
	if validFrom == nil && validUntil == nil {
		return nil
	}
	fromStr := EpochZero
	if validFrom != nil {
		fromStr = validFrom.UTC().Format(time.RFC3339)
	}
	untilStr := EpochZero
	if validUntil != nil {
		untilStr = validUntil.UTC().Format(time.RFC3339)
	}
	return &openfga.RelationshipCondition{
		Name: ConditionTimeWindow,
		Context: &map[string]any{
			"valid_from":  fromStr,
			"valid_until": untilStr,
		},
	}
}
