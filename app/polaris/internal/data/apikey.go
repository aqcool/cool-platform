package data

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	entapikey "github.com/aqcool/cool-platform/app/polaris/internal/data/ent/apikey"
	pkgapikey "github.com/aqcool/cool-platform/pkg/authn/apikey"
	"github.com/go-kratos/kratos/v3/errors"
	"github.com/redis/go-redis/v9"
	"github.com/yitter/idgenerator-go/idgen"
	"golang.org/x/crypto/bcrypt"
)

// apiKeyRepo API Key 仓库
type redisAPIKeySessionStore struct {
	client *redis.Client
}

func (s *redisAPIKeySessionStore) Save(ctx context.Context, rawKey string, session *pkgapikey.Session) error {
	ttl := time.Duration(0)
	if session.ExpiresAt != nil {
		ttl = time.Until(*session.ExpiresAt)
		if ttl <= 0 {
			return s.Delete(ctx, rawKey)
		}
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("encode API key session: %w", err)
	}
	return s.client.Set(ctx, pkgapikey.SessionKeyPrefix+pkgapikey.SessionDigest(rawKey), payload, ttl).Err()
}

func (s *redisAPIKeySessionStore) Delete(ctx context.Context, rawKey string) error {
	return s.client.Del(ctx, pkgapikey.SessionKeyPrefix+pkgapikey.SessionDigest(rawKey)).Err()
}

type apiKeyMutationLocker interface {
	Lock(ctx context.Context, keyID int64) (func(context.Context) error, error)
}

type redisAPIKeyMutationLocker struct {
	client *redis.Client
}

const apiKeyMutationLockTTL = 30 * time.Second

var releaseAPIKeyMutationLock = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
end
return 0
`)

func (l *redisAPIKeyMutationLocker) Lock(ctx context.Context, keyID int64) (func(context.Context) error, error) {
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return nil, fmt.Errorf("generate API key lock token: %w", err)
	}
	token := hex.EncodeToString(tokenBytes)
	lockKey := "apikey:mutation-lock:v1:" + strconv.FormatInt(keyID, 10)
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	for {
		locked, err := l.client.SetNX(ctx, lockKey, token, apiKeyMutationLockTTL).Result()
		if err != nil {
			return nil, fmt.Errorf("acquire API key mutation lock: %w", err)
		}
		if locked {
			return func(releaseCtx context.Context) error {
				return releaseAPIKeyMutationLock.Run(releaseCtx, l.client, []string{lockKey}, token).Err()
			}, nil
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

type apiKeyRepo struct {
	data     *Data
	sessions *redisAPIKeySessionStore
	locks    apiKeyMutationLocker
	logger   *slog.Logger
}

// NewAPIKeyRepo 创建 API Key 仓库
func NewAPIKeyRepo(data *Data, logger *slog.Logger) biz.APIKeyRepo {
	return &apiKeyRepo{
		data:     data,
		sessions: &redisAPIKeySessionStore{client: data.redis},
		locks:    &redisAPIKeyMutationLocker{client: data.redis},
		logger:   logger,
	}
}

func (r *apiKeyRepo) lockMutation(ctx context.Context, keyID int64) (func(), error) {
	unlock, err := r.locks.Lock(ctx, keyID)
	if err != nil {
		return nil, r.runtimeSyncError("lock", err)
	}
	return func() {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := unlock(releaseCtx); err != nil {
			r.logger.Error("failed to release API key mutation lock", "api_key_id", keyID, "err", err)
		}
	}, nil
}

func apiKeySession(key *ent.Apikey) *pkgapikey.Session {
	return &pkgapikey.Session{
		KeyID:          key.ID,
		TenantID:       key.TenantID,
		SecretHash:     key.Secret,
		Scopes:         key.Scopes,
		RateLimit:      key.RateLimit,
		AllowedIPs:     key.AllowedIps,
		AllowedOrigins: key.AllowedOrigins,
		ExpiresAt:      key.ExpiresAt,
		Status:         key.Status,
	}
}

func (r *apiKeyRepo) saveSession(ctx context.Context, key *ent.Apikey) error {
	return r.sessions.Save(ctx, key.Key, apiKeySession(key))
}

func (r *apiKeyRepo) restoreSession(ctx context.Context, key *ent.Apikey) error {
	if key == nil {
		return nil
	}
	return r.saveSession(ctx, key)
}

func (r *apiKeyRepo) restoreRecord(ctx context.Context, key *ent.Apikey) error {
	update := r.data.db.Apikey.UpdateOneID(key.ID).
		SetTenantID(key.TenantID).
		SetName(key.Name).
		SetKey(key.Key).
		SetSecret(key.Secret).
		SetRateLimit(key.RateLimit).
		SetStatus(key.Status).
		SetUpdatedAt(key.UpdatedAt)
	if key.Scopes == nil {
		update.ClearScopes()
	} else {
		update.SetScopes(key.Scopes)
	}
	if key.AllowedIps == nil {
		update.ClearAllowedIps()
	} else {
		update.SetAllowedIps(key.AllowedIps)
	}
	if key.AllowedOrigins == nil {
		update.ClearAllowedOrigins()
	} else {
		update.SetAllowedOrigins(key.AllowedOrigins)
	}
	if key.ExpiresAt == nil {
		update.ClearExpiresAt()
	} else {
		update.SetExpiresAt(*key.ExpiresAt)
	}
	_, err := update.Save(ctx)
	return err
}

func (r *apiKeyRepo) compensateMutation(key *ent.Apikey, restoreDB bool) {
	compensationCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if restoreDB {
		if err := r.restoreRecord(compensationCtx, key); err != nil {
			r.logger.Error("failed to restore API key database record", "api_key_id", key.ID, "err", err)
			r.reconcileMutation(compensationCtx, key.ID, key.Key)
			return
		}
	}
	if err := r.restoreSession(compensationCtx, key); err != nil {
		r.logger.Error("failed to restore API key session", "api_key_id", key.ID, "err", err)
	}
}

// reconcileMutation 只在持有单 key 变更锁时调用。SQL 返回错误不代表服务端一定
// 没有提交；因此必须回读权威记录，不能根据变更前快照恢复旧凭据。
func (r *apiKeyRepo) reconcileMutation(ctx context.Context, keyID int64, staleRawKey string) {
	current, err := r.data.db.Apikey.Query().Where(entapikey.IDEQ(keyID)).Only(ctx)
	if ent.IsNotFound(err) {
		if deleteErr := r.sessions.Delete(ctx, staleRawKey); deleteErr != nil {
			r.logger.Error("failed to remove deleted API key session during reconciliation", "api_key_id", keyID, "err", deleteErr)
		}
		return
	}
	if err != nil {
		r.logger.Error("failed to read API key after uncertain database mutation", "api_key_id", keyID, "err", err)
		if deleteErr := r.sessions.Delete(ctx, staleRawKey); deleteErr != nil {
			r.logger.Error("failed to keep API key session revoked after uncertain database mutation", "api_key_id", keyID, "err", deleteErr)
		}
		return
	}
	if current.Key != staleRawKey {
		if err := r.sessions.Delete(ctx, staleRawKey); err != nil {
			r.logger.Error("failed to remove stale API key session during reconciliation", "api_key_id", keyID, "err", err)
			return
		}
	}
	if err := r.saveSession(ctx, current); err != nil {
		r.logger.Error("failed to restore authoritative API key session", "api_key_id", keyID, "err", err)
		if deleteErr := r.sessions.Delete(ctx, current.Key); deleteErr != nil {
			r.logger.Error("failed to keep API key session revoked after reconciliation error", "api_key_id", keyID, "err", deleteErr)
		}
	}
}

func (r *apiKeyRepo) runtimeSyncError(operation string, err error) error {
	r.logger.Error("failed to synchronize API key session", "operation", operation, "err", err)
	return errors.New(500, "APIKEY_RUNTIME_SYNC_FAILED", "同步 API Key 运行时失败")
}

// Create 创建 API Key
func (r *apiKeyRepo) Create(ctx context.Context, key *ent.Apikey) (*ent.Apikey, string, error) {
	// 生成 Key 和 Secret
	apiKey, err := generateAPIKeyCredential("ak_", 32)
	if err != nil {
		return nil, "", err
	}
	secret, err := generateAPIKeyCredential("sk_", 48)
	if err != nil {
		return nil, "", err
	}
	secretHashBytes, err := bcrypt.GenerateFromPassword([]byte(secret), 12)
	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to generate key pair: %v", err))
		return nil, "", err
	}
	secretHash := string(secretHashBytes)

	// 创建数据库记录
	create := r.data.db.Apikey.Create().
		SetID(idgen.NextId()).
		SetTenantID(key.TenantID).
		SetName(key.Name).
		SetKey(apiKey).
		SetSecret(secretHash).
		SetRateLimit(key.RateLimit).
		SetStatus(1) // 默认启用

	if key.Scopes != nil {
		create.SetScopes(key.Scopes)
	}
	if key.AllowedIps != nil {
		create.SetAllowedIps(key.AllowedIps)
	}
	if key.AllowedOrigins != nil {
		create.SetAllowedOrigins(key.AllowedOrigins)
	}
	if key.ExpiresAt != nil {
		create.SetExpiresAt(*key.ExpiresAt)
	}

	po, err := create.Save(ctx)
	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to create api key: %v", err))
		return nil, "", errors.New(500, "APIKEY_CREATE_FAILED", "创建 API Key 失败")
	}

	if err := r.saveSession(ctx, po); err != nil {
		if cleanupErr := r.sessions.Delete(ctx, po.Key); cleanupErr != nil {
			r.logger.Error("failed to clean up API key session", "api_key_id", po.ID, "err", cleanupErr)
		}
		if cleanupErr := r.data.db.Apikey.DeleteOneID(po.ID).Exec(ctx); cleanupErr != nil {
			r.logger.Error("failed to roll back API key creation", "api_key_id", po.ID, "err", cleanupErr)
		}
		return nil, "", r.runtimeSyncError("create", err)
	}

	return po, secret, nil
}

// Update 更新 API Key
func (r *apiKeyRepo) Update(ctx context.Context, tenantID int64, key *ent.Apikey) (*ent.Apikey, error) {
	unlock, err := r.lockMutation(ctx, key.ID)
	if err != nil {
		return nil, err
	}
	defer unlock()

	previous, err := r.FindByID(ctx, tenantID, key.ID)
	if err != nil {
		return nil, err
	}
	if err := r.sessions.Delete(ctx, previous.Key); err != nil {
		return nil, r.runtimeSyncError("revoke_before_update", err)
	}

	update := r.data.db.Apikey.UpdateOneID(key.ID)

	if key.Name != "" {
		update.SetName(key.Name)
	}
	if key.Scopes != nil {
		update.SetScopes(key.Scopes)
	}
	if key.RateLimit > 0 {
		update.SetRateLimit(key.RateLimit)
	}
	if key.AllowedIps != nil {
		update.SetAllowedIps(key.AllowedIps)
	}
	if key.AllowedOrigins != nil {
		update.SetAllowedOrigins(key.AllowedOrigins)
	}
	if key.ExpiresAt != nil {
		update.SetExpiresAt(*key.ExpiresAt)
	}
	if key.Status > 0 {
		update.SetStatus(key.Status)
	}

	po, err := update.Save(ctx)
	if err != nil {
		reconcileCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r.reconcileMutation(reconcileCtx, previous.ID, previous.Key)
		cancel()
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Error(fmt.Sprintf("failed to update api key: %v", err))
		return nil, errors.New(500, "APIKEY_UPDATE_FAILED", "更新 API Key 失败")
	}

	if err := r.saveSession(ctx, po); err != nil {
		r.compensateMutation(previous, true)
		return nil, r.runtimeSyncError("update", err)
	}

	return po, nil
}

// Delete 删除 API Key
func (r *apiKeyRepo) Delete(ctx context.Context, tenantID, id int64) error {
	unlock, err := r.lockMutation(ctx, id)
	if err != nil {
		return err
	}
	defer unlock()

	previous, err := r.FindByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	if err := r.sessions.Delete(ctx, previous.Key); err != nil {
		return r.runtimeSyncError("revoke_before_delete", err)
	}

	deleted, err := r.data.db.Apikey.Delete().
		Where(entapikey.IDEQ(id), entapikey.TenantIDEQ(tenantID)).
		Exec(ctx)
	if err != nil {
		reconcileCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r.reconcileMutation(reconcileCtx, previous.ID, previous.Key)
		cancel()
		if ent.IsNotFound(err) {
			return biz.ErrAPIKeyNotFound
		}
		r.logger.Error(fmt.Sprintf("failed to delete api key: %v", err))
		return errors.New(500, "APIKEY_DELETE_FAILED", "删除 API Key 失败")
	}
	if deleted == 0 {
		return biz.ErrAPIKeyNotFound
	}
	return nil
}

// FindByID 根据 ID 查询 API Key
func (r *apiKeyRepo) FindByID(ctx context.Context, tenantID, id int64) (*ent.Apikey, error) {
	po, err := r.data.db.Apikey.Query().
		Where(entapikey.IDEQ(id), entapikey.TenantIDEQ(tenantID)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Error(fmt.Sprintf("failed to find api key by id: %v", err))
		return nil, errors.New(500, "APIKEY_QUERY_FAILED", "查询 API Key 失败")
	}

	return po, nil
}

// FindByKey 根据 Key 查询 API Key
func (r *apiKeyRepo) FindByKey(ctx context.Context, key string) (*ent.Apikey, error) {
	po, err := r.data.db.Apikey.Query().
		Where(entapikey.KeyEQ(key)).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrAPIKeyNotFound
		}
		r.logger.Error(fmt.Sprintf("failed to find api key by key: %v", err))
		return nil, errors.New(500, "APIKEY_QUERY_FAILED", "查询 API Key 失败")
	}

	return po, nil
}

// List 列出 API Key
func (r *apiKeyRepo) List(ctx context.Context, tenantID int64, opts ...biz.ListOption) ([]*ent.Apikey, int, error) {
	o := biz.ListOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	query := r.data.db.Apikey.Query().
		Where(entapikey.TenantIDEQ(tenantID))

	// 状态过滤
	query.Where(entapikey.StatusNEQ(0)) // 过滤已删除的

	// 计算总数
	total, err := query.Count(ctx)
	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to count api keys: %v", err))
		return nil, 0, errors.New(500, "APIKEY_COUNT_FAILED", "统计 API Key 失败")
	}

	// 分页查询
	offset := o.Offset

	pos, err := query.
		Order(ent.Desc(entapikey.FieldCreatedAt)).
		Offset(offset).
		Limit(o.Limit).
		All(ctx)

	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to list api keys: %v", err))
		return nil, 0, errors.New(500, "APIKEY_QUERY_FAILED", "查询 API Key 列表失败")
	}

	return pos, total, nil
}

// RegenerateSecret 重新生成 Secret
func (r *apiKeyRepo) RegenerateSecret(ctx context.Context, tenantID, id int64) (string, error) {
	unlock, err := r.lockMutation(ctx, id)
	if err != nil {
		return "", err
	}
	defer unlock()

	// 生成新的 Secret
	secret, err := generateAPIKeyCredential("sk_", 48)
	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to generate secret: %v", err))
		return "", errors.New(500, "SECRET_GENERATE_FAILED", "生成密钥失败")
	}

	// 哈希 Secret
	secretHashBytes, err := bcrypt.GenerateFromPassword([]byte(secret), 12)
	if err != nil {
		r.logger.Error(fmt.Sprintf("failed to hash secret: %v", err))
		return "", errors.New(500, "SECRET_HASH_FAILED", "密钥哈希失败")
	}
	secretHash := string(secretHashBytes)

	previous, err := r.FindByID(ctx, tenantID, id)
	if err != nil {
		return "", err
	}
	if err := r.sessions.Delete(ctx, previous.Key); err != nil {
		return "", r.runtimeSyncError("revoke_before_regenerate_secret", err)
	}

	// 更新数据库
	updated, err := r.data.db.Apikey.UpdateOneID(id).
		SetSecret(secretHash).
		Save(ctx)

	if err != nil {
		reconcileCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		r.reconcileMutation(reconcileCtx, previous.ID, previous.Key)
		cancel()
		if ent.IsNotFound(err) {
			return "", biz.ErrAPIKeyNotFound
		}
		r.logger.Error(fmt.Sprintf("failed to update secret: %v", err))
		return "", errors.New(500, "APIKEY_UPDATE_FAILED", "更新密钥失败")
	}
	if err := r.saveSession(ctx, updated); err != nil {
		r.compensateMutation(previous, true)
		return "", r.runtimeSyncError("regenerate_secret", err)
	}

	return secret, nil
}

func generateAPIKeyCredential(prefix string, byteLength int) (string, error) {
	randomBytes := make([]byte, byteLength)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate API key credential: %w", err)
	}
	return prefix + strings.TrimRight(base64.URLEncoding.EncodeToString(randomBytes), "="), nil
}

// SyncSessions 在服务监听前把数据库中的现有 API Key 投影到 Redis。
func (r *apiKeyRepo) SyncSessions(ctx context.Context) (int, error) {
	keys, err := r.data.db.Apikey.Query().
		Where(entapikey.StatusNEQ(0)).
		All(ctx)
	if err != nil {
		r.logger.Error("failed to list API keys for runtime synchronization", "err", err)
		return 0, errors.New(500, "APIKEY_RUNTIME_SYNC_FAILED", "同步 API Key 运行时失败")
	}

	synced := 0
	for _, snapshot := range keys {
		current, err := r.syncRuntimeSession(ctx, snapshot.ID, snapshot.Key)
		if err != nil {
			return 0, r.runtimeSyncError("startup", err)
		}
		if current {
			synced++
		}
	}

	// Redis 可能残留已删除记录或旧 key 的快照。逐条按 session 内的 ID
	// 获取同一把变更锁并回读数据库，避免滚动启动覆盖并发更新/密钥轮换。
	iterator := r.data.redis.Scan(ctx, 0, pkgapikey.SessionKeyPrefix+"*", 100).Iterator()
	for iterator.Next(ctx) {
		sessionKey := iterator.Val()
		payload, err := r.data.redis.Get(ctx, sessionKey).Bytes()
		if err == redis.Nil {
			continue
		}
		if err != nil {
			return 0, r.runtimeSyncError("reconcile_read", err)
		}
		var session pkgapikey.Session
		if err := json.Unmarshal(payload, &session); err != nil || session.KeyID <= 0 {
			if err := r.data.redis.Del(ctx, sessionKey).Err(); err != nil {
				return 0, r.runtimeSyncError("reconcile_corrupt", err)
			}
			continue
		}
		if err := r.reconcileRuntimeSession(ctx, sessionKey, session.KeyID); err != nil {
			return 0, r.runtimeSyncError("reconcile", err)
		}
	}
	if err := iterator.Err(); err != nil {
		return 0, r.runtimeSyncError("reconcile_scan", err)
	}
	return synced, nil
}

func (r *apiKeyRepo) syncRuntimeSession(ctx context.Context, keyID int64, staleRawKey string) (bool, error) {
	unlock, err := r.lockMutation(ctx, keyID)
	if err != nil {
		return false, err
	}
	defer unlock()

	current, err := r.data.db.Apikey.Query().Where(entapikey.IDEQ(keyID)).Only(ctx)
	if ent.IsNotFound(err) {
		if staleRawKey != "" {
			return false, r.sessions.Delete(ctx, staleRawKey)
		}
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := r.saveSession(ctx, current); err != nil {
		return false, err
	}
	return true, nil
}

func (r *apiKeyRepo) reconcileRuntimeSession(ctx context.Context, sessionKey string, keyID int64) error {
	unlock, err := r.lockMutation(ctx, keyID)
	if err != nil {
		return err
	}
	defer unlock()

	current, err := r.data.db.Apikey.Query().Where(entapikey.IDEQ(keyID)).Only(ctx)
	if ent.IsNotFound(err) {
		return r.data.redis.Del(ctx, sessionKey).Err()
	}
	if err != nil {
		return err
	}
	expectedKey := pkgapikey.SessionKeyPrefix + pkgapikey.SessionDigest(current.Key)
	if sessionKey != expectedKey {
		if err := r.data.redis.Del(ctx, sessionKey).Err(); err != nil {
			return err
		}
	}
	return r.saveSession(ctx, current)
}
