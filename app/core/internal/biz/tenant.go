package biz

import (
	"context"
	"time"

	v1 "github.com/aqcool/cool-platform/api/core/v1"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/database"
	"github.com/go-kratos/kratos/v2/errors"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	// ErrTenantNotFound 租户不存在
	ErrTenantNotFound = errors.NotFound("TENANT_NOT_FOUND", "tenant not found")
	// ErrTenantSlugExists 租户标识已存在
	ErrTenantSlugExists = errors.Conflict("TENANT_SLUG_EXISTS", "tenant slug already exists")
	// ErrTenantNameExists 租户名称已存在
	ErrTenantNameExists = errors.Conflict("TENANT_NAME_EXISTS", "tenant name already exists")
	// ErrTenantSuspended 租户已暂停
	ErrTenantSuspended = errors.Forbidden("TENANT_SUSPENDED", "tenant is suspended")
	// ErrTenantDeleted 租户已删除
	ErrTenantDeleted = errors.Forbidden("TENANT_DELETED", "tenant has been deleted")
	// ErrTenantAlreadyDedicated 租户已是独立数据库
	ErrTenantAlreadyDedicated = errors.Conflict("TENANT_ALREADY_DEDICATED", "tenant already has dedicated database")
	// ErrDatabaseConfigInvalid 数据库配置无效
	ErrDatabaseConfigInvalid = errors.BadRequest("DATABASE_CONFIG_INVALID", "database configuration is invalid")
	// ErrMigrationFailed 迁移失败
	ErrMigrationFailed = errors.New(500, "MIGRATION_FAILED", "migration failed")
)

// TenantDBConfigUpdate 租户数据库配置更新
type TenantDBConfigUpdate struct {
	Driver      *string
	Host        *string
	Port        *int32
	Name        *string
	User        *string
	Password    *string
	SSLMode     *string
	PoolMaxOpen *int32
	PoolMaxIdle *int32
}

// MigrationResult 迁移结果
type MigrationResult struct {
	TenantID int64
	Tables   []string
	Records  map[string]int64
	Duration time.Duration
	Success  bool
	Error    string
}

// TenantRepo 租户仓库接口
type TenantRepo interface {
	// Create 创建租户
	Create(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error)
	// GetByID 根据 ID 获取租户
	GetByID(ctx context.Context, id int64) (*ent.Tenant, error)
	// GetBySlug 根据 Slug 获取租户
	GetBySlug(ctx context.Context, slug string) (*ent.Tenant, error)
	// List 列出租户
	List(ctx context.Context, opts ...ListOption) ([]*ent.Tenant, int64, error)
	// Update 更新租户
	Update(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error)
	// UpdateStatus 更新租户状态
	UpdateStatus(ctx context.Context, id int64, status int32) error
	// UpdateDatabase 更新租户数据库配置
	UpdateDatabase(ctx context.Context, id int64, dbConfig *TenantDBConfigUpdate) error
	// Delete 删除租户
	Delete(ctx context.Context, id int64) error
	// Count 统计租户数量
	Count(ctx context.Context, opts ...ListOption) (int64, error)
	// ResolveBySlug 通过 slug 解析租户ID（实现 middleware.TenantResolver 接口）
	ResolveBySlug(ctx context.Context, slug string) (tenantID int64, status int, err error)
	// GetTenant 获取租户信息（实现 middleware.TenantResolver 接口）
	GetTenant(ctx context.Context, tenantID int64) (*ent.Tenant, error)
}

// DBManager 数据库管理器接口
type DBManager interface {
	GetClient(ctx context.Context, tenantID int64, dbConfig *database.TenantDBConfig) (interface{}, error)
	CloseDedicated(tenantID int64) error
}

// TenantMigrator 租户迁移器接口
type TenantMigrator interface {
	MigrateToDedicated(ctx context.Context, tenantID int64, dbConfig *database.TenantDBConfig, progressChan chan<- interface{}) (*MigrationResult, error)
	RollbackMigration(ctx context.Context, tenantID int64) error
}

// TenantUsecase 租户业务逻辑
type TenantUsecase struct {
	repo      TenantRepo
	dbManager DBManager
	migrator  TenantMigrator
}

// NewTenantUsecase 创建租户业务逻辑
func NewTenantUsecase(repo TenantRepo, dbManager DBManager, migrator TenantMigrator) *TenantUsecase {
	return &TenantUsecase{
		repo:      repo,
		dbManager: dbManager,
		migrator:  migrator,
	}
}

// SetDBManager 设置数据库管理器
func (uc *TenantUsecase) SetDBManager(dbManager DBManager) {
	uc.dbManager = dbManager
}

// SetMigrator 设置迁移器
func (uc *TenantUsecase) SetMigrator(migrator TenantMigrator) {
	uc.migrator = migrator
}

// IsTenantDedicated 是否使用独立数据库
func IsTenantDedicated(t *ent.Tenant) bool {
	return t.DbHost != "" && t.DbName != ""
}

// GetTenantDBConfig 获取租户数据库配置
func GetTenantDBConfig(t *ent.Tenant) *database.TenantDBConfig {
	if !IsTenantDedicated(t) {
		return nil
	}
	return &database.TenantDBConfig{
		Driver:   t.DbDriver,
		Host:     t.DbHost,
		Port:     t.DbPort,
		Database: t.DbName,
		User:     t.DbUser,
		Password: t.DbPassword,
		SSLMode:  t.DbSslMode,
		Pool: database.PoolConfig{
			MaxOpenConns:    t.DbPoolMaxOpen,
			MaxIdleConns:    t.DbPoolMaxIdle,
			ConnMaxLifetime: 30 * time.Minute,
			ConnMaxIdleTime: 10 * time.Minute,
		},
	}
}

// CreateTenant 创建租户
func (uc *TenantUsecase) CreateTenant(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	// 设置默认值
	if t.Type == 0 {
		t.Type = 1 // 默认企业类型
	}
	if t.Status == 0 {
		t.Status = 1 // 默认正常状态
	}
	if t.MaxUsers == 0 {
		t.MaxUsers = 100 // 默认最大用户数
	}
	if t.MaxStorage == 0 {
		t.MaxStorage = 10 // 默认最大存储空间 10GB
	}

	return uc.repo.Create(ctx, t)
}

// CreateDedicatedTenant 创建独立数据库租户
func (uc *TenantUsecase) CreateDedicatedTenant(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	// 验证数据库配置
	if t.DbHost == "" || t.DbName == "" {
		return nil, ErrDatabaseConfigInvalid
	}

	// 设置默认值
	if t.Type == 0 {
		t.Type = 1
	}
	if t.Status == 0 {
		t.Status = 1
	}
	if t.MaxUsers == 0 {
		t.MaxUsers = 100
	}
	if t.MaxStorage == 0 {
		t.MaxStorage = 10
	}
	if t.DbDriver == "" {
		t.DbDriver = "mysql"
	}
	if t.DbPort == 0 {
		if t.DbDriver == "mysql" {
			t.DbPort = 3306
		} else {
			t.DbPort = 5432
		}
	}
	if t.DbPoolMaxOpen == 0 {
		t.DbPoolMaxOpen = 50
	}
	if t.DbPoolMaxIdle == 0 {
		t.DbPoolMaxIdle = 10
	}

	// 验证数据库连接
	dbConfig := GetTenantDBConfig(t)
	if err := dbConfig.Validate(); err != nil {
		return nil, errors.BadRequest("DATABASE_CONFIG_INVALID", err.Error())
	}

	// 创建租户
	tenant, err := uc.repo.Create(ctx, t)
	if err != nil {
		return nil, err
	}

	// 初始化独立数据库连接（会自动创建表结构）
	if uc.dbManager != nil {
		_, err = uc.dbManager.GetClient(ctx, tenant.ID, dbConfig)
		if err != nil {
			// 数据库初始化失败，回滚租户
			uc.repo.Delete(ctx, tenant.ID)
			return nil, errors.New(500, "DATABASE_INIT_FAILED", err.Error())
		}
	}

	return tenant, nil
}

// GetTenant 获取租户
func (uc *TenantUsecase) GetTenant(ctx context.Context, id int64) (*ent.Tenant, error) {
	return uc.repo.GetByID(ctx, id)
}

// GetTenantBySlug 通过 Slug 获取租户
func (uc *TenantUsecase) GetTenantBySlug(ctx context.Context, slug string) (*ent.Tenant, error) {
	return uc.repo.GetBySlug(ctx, slug)
}

// UpdateTenant 更新租户
func (uc *TenantUsecase) UpdateTenant(ctx context.Context, t *ent.Tenant) (*ent.Tenant, error) {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, t.ID)
	if err != nil {
		return nil, err
	}

	return uc.repo.Update(ctx, t)
}

// UpdateTenantStatus 更新租户状态
func (uc *TenantUsecase) UpdateTenantStatus(ctx context.Context, id int64, status int32) error {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 验证状态值
	if status < 1 || status > 3 {
		return errors.BadRequest("INVALID_STATUS", "status must be 1, 2 or 3")
	}

	return uc.repo.UpdateStatus(ctx, id, status)
}

// UpdateTenantDatabase 更新租户数据库配置
func (uc *TenantUsecase) UpdateTenantDatabase(ctx context.Context, id int64, dbConfig *TenantDBConfigUpdate) (*ent.Tenant, error) {
	// 检查租户是否存在
	_, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 更新数据库配置
	if err := uc.repo.UpdateDatabase(ctx, id, dbConfig); err != nil {
		return nil, err
	}

	// 重新获取租户
	return uc.repo.GetByID(ctx, id)
}

// MigrateToDedicated 迁移租户到独立数据库
func (uc *TenantUsecase) MigrateToDedicated(ctx context.Context, tenantID int64, dbConfig *database.TenantDBConfig) (*MigrationResult, error) {
	// 检查租户是否存在
	tenant, err := uc.repo.GetByID(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	// 检查是否已是独立数据库
	if IsTenantDedicated(tenant) {
		return nil, ErrTenantAlreadyDedicated
	}

	// 验证数据库配置
	if err := dbConfig.Validate(); err != nil {
		return nil, errors.BadRequest("DATABASE_CONFIG_INVALID", err.Error())
	}

	// 执行迁移
	if uc.migrator == nil {
		return nil, errors.New(500, "MIGRATOR_NOT_INITIALIZED", "migrator not initialized")
	}

	result, err := uc.migrator.MigrateToDedicated(ctx, tenantID, dbConfig, nil)
	if err != nil {
		return nil, err
	}

	// 更新租户数据库配置
	driver := dbConfig.Driver
	host := dbConfig.Host
	port := int32(dbConfig.Port)
	name := dbConfig.Database
	user := dbConfig.User
	password := dbConfig.Password
	sslMode := dbConfig.SSLMode
	poolMaxOpen := int32(dbConfig.Pool.MaxOpenConns)
	poolMaxIdle := int32(dbConfig.Pool.MaxIdleConns)

	dbConfigUpdate := &TenantDBConfigUpdate{
		Driver:      &driver,
		Host:        &host,
		Port:        &port,
		Name:        &name,
		User:        &user,
		Password:    &password,
		SSLMode:     &sslMode,
		PoolMaxOpen: &poolMaxOpen,
		PoolMaxIdle: &poolMaxIdle,
	}

	if err := uc.repo.UpdateDatabase(ctx, tenantID, dbConfigUpdate); err != nil {
		// 回滚迁移
		uc.migrator.RollbackMigration(ctx, tenantID)
		return nil, err
	}

	return result, nil
}

// DeleteTenant 删除租户
func (uc *TenantUsecase) DeleteTenant(ctx context.Context, id int64) error {
	// 检查租户是否存在
	tenant, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// 如果是独立数据库，关闭连接
	if IsTenantDedicated(tenant) && uc.dbManager != nil {
		uc.dbManager.CloseDedicated(id)
	}

	return uc.repo.Delete(ctx, id)
}

// ValidateTenantStatus 验证租户状态
func (uc *TenantUsecase) ValidateTenantStatus(ctx context.Context, tenantID int64) error {
	tenant, err := uc.repo.GetByID(ctx, tenantID)
	if err != nil {
		return err
	}

	switch tenant.Status {
	case 2:
		return ErrTenantSuspended
	case 3:
		return ErrTenantDeleted
	}

	// 检查是否过期
	if tenant.ExpireAt != nil && tenant.ExpireAt.Before(time.Now()) {
		return errors.Forbidden("TENANT_EXPIRED", "tenant has expired")
	}

	return nil
}

// GetDBClient 获取租户数据库客户端
func (uc *TenantUsecase) GetDBClient(ctx context.Context, tenantID int64) (DBManager, error) {
	if uc.dbManager == nil {
		return nil, errors.New(500, "DB_MANAGER_NOT_INITIALIZED", "database manager not initialized")
	}
	return uc.dbManager, nil
}

// ========== WithAuth 方法（接收 proto 类型，返回 proto 类型）==========

// CreateTenantWithAuth 创建租户
func (uc *TenantUsecase) CreateTenantWithAuth(ctx context.Context, req *v1.CreateTenantRequest) (*v1.Tenant, error) {
	// 构建租户对象
	tenant := &ent.Tenant{
		Name:       req.Name,
		Slug:       req.Slug,
		Logo:       req.Logo,
		Type:       int(req.Type),
		MaxUsers:   int(req.MaxUsers),
		MaxStorage: int(req.MaxStorage),
	}

	// 设置过期时间
	if req.ExpireAt != nil {
		t := req.ExpireAt.AsTime()
		tenant.ExpireAt = &t
	}

	// 创建租户
	result, err := uc.CreateTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	return convertTenant(result), nil
}

// CreateDedicatedTenantWithAuth 创建独立数据库租户
func (uc *TenantUsecase) CreateDedicatedTenantWithAuth(ctx context.Context, req *v1.CreateDedicatedTenantRequest) (*v1.Tenant, error) {
	// 构建租户对象
	tenant := &ent.Tenant{
		Name:          req.Name,
		Slug:          req.Slug,
		Logo:          req.Logo,
		Type:          int(req.Type),
		MaxUsers:      int(req.MaxUsers),
		MaxStorage:    int(req.MaxStorage),
		DbDriver:      req.DbDriver,
		DbHost:        req.DbHost,
		DbPort:        int(req.DbPort),
		DbName:        req.DbName,
		DbUser:        req.DbUser,
		DbPassword:    req.DbPassword,
		DbSslMode:     req.DbSslMode,
		DbPoolMaxOpen: int(req.DbPoolMaxOpen),
		DbPoolMaxIdle: int(req.DbPoolMaxIdle),
	}

	// 设置过期时间
	if req.ExpireAt != nil {
		t := req.ExpireAt.AsTime()
		tenant.ExpireAt = &t
	}

	// 创建独立数据库租户
	result, err := uc.CreateDedicatedTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	return convertTenant(result), nil
}

// GetTenantWithAuth 获取租户
func (uc *TenantUsecase) GetTenantWithAuth(ctx context.Context, req *v1.GetTenantRequest) (*v1.Tenant, error) {
	tenant, err := uc.GetTenant(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return convertTenant(tenant), nil
}

// GetTenantBySlugWithAuth 通过 Slug 获取租户
func (uc *TenantUsecase) GetTenantBySlugWithAuth(ctx context.Context, req *v1.GetTenantBySlugRequest) (*v1.Tenant, error) {
	tenant, err := uc.GetTenantBySlug(ctx, req.Slug)
	if err != nil {
		return nil, err
	}
	return convertTenant(tenant), nil
}

// ListTenantsWithAuth 列出租户
func (uc *TenantUsecase) ListTenantsWithAuth(ctx context.Context, req *v1.ListTenantsRequest) (*v1.ListTenantsResponse, error) {
	// 声明支持的过滤字段
	declarations, err := filtering.NewDeclarations(
		filtering.DeclareStandardFunctions(),
		filtering.DeclareIdent("status", filtering.TypeInt),
		filtering.DeclareIdent("name", filtering.TypeString),
		filtering.DeclareIdent("slug", filtering.TypeString),
		filtering.DeclareIdent("created_at", filtering.TypeTimestamp),
		filtering.DeclareIdent("updated_at", filtering.TypeTimestamp),
	)
	if err != nil {
		return nil, err
	}

	// 解析 filter
	filter, err := filtering.ParseFilter(req, declarations)
	if err != nil {
		return nil, err
	}

	// 解析 order_by
	orderBy, err := ordering.ParseOrderBy(req)
	if err != nil {
		return nil, err
	}

	// 传统分页处理
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	offset := int((page - 1) * pageSize)

	// 查询列表（使用传统分页）
	items, total, err := uc.repo.List(ctx,
		ListFilter(filter),
		ListOrderBy(orderBy),
		ListOffset(offset),
		ListLimit(int(pageSize)),
	)
	if err != nil {
		return nil, err
	}

	// 转换为 Proto
	protoItems := make([]*v1.Tenant, 0, len(items))
	for _, item := range items {
		protoItems = append(protoItems, convertTenant(item))
	}

	return &v1.ListTenantsResponse{
		Items: protoItems,
		Total: int32(total),
	}, nil
}

// UpdateTenantWithAuth 更新租户
func (uc *TenantUsecase) UpdateTenantWithAuth(ctx context.Context, req *v1.UpdateTenantRequest) (*v1.Tenant, error) {
	// 构建租户对象
	tenant := &ent.Tenant{
		ID:         req.Id,
		Name:       req.Name,
		Logo:       req.Logo,
		MaxUsers:   int(req.MaxUsers),
		MaxStorage: int(req.MaxStorage),
	}

	// 设置过期时间
	if req.ExpireAt != nil {
		t := req.ExpireAt.AsTime()
		tenant.ExpireAt = &t
	}

	// 更新租户
	result, err := uc.UpdateTenant(ctx, tenant)
	if err != nil {
		return nil, err
	}

	return convertTenant(result), nil
}

// UpdateTenantStatusWithAuth 更新租户状态
func (uc *TenantUsecase) UpdateTenantStatusWithAuth(ctx context.Context, req *v1.UpdateTenantStatusRequest) (*v1.Tenant, error) {
	// 更新状态
	if err := uc.UpdateTenantStatus(ctx, req.Id, req.Status); err != nil {
		return nil, err
	}

	// 返回更新后的租户
	tenant, err := uc.GetTenant(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return convertTenant(tenant), nil
}

// UpdateTenantDatabaseWithAuth 更新租户数据库配置
func (uc *TenantUsecase) UpdateTenantDatabaseWithAuth(ctx context.Context, req *v1.UpdateTenantDatabaseRequest) (*v1.Tenant, error) {
	// 构建数据库配置更新
	dbConfig := &TenantDBConfigUpdate{}
	if req.DbDriver != "" {
		dbConfig.Driver = &req.DbDriver
	}
	if req.DbHost != "" {
		dbConfig.Host = &req.DbHost
	}
	if req.DbPort > 0 {
		dbConfig.Port = &req.DbPort
	}
	if req.DbName != "" {
		dbConfig.Name = &req.DbName
	}
	if req.DbUser != "" {
		dbConfig.User = &req.DbUser
	}
	if req.DbPassword != "" {
		dbConfig.Password = &req.DbPassword
	}
	if req.DbSslMode != "" {
		dbConfig.SSLMode = &req.DbSslMode
	}
	if req.DbPoolMaxOpen > 0 {
		dbConfig.PoolMaxOpen = &req.DbPoolMaxOpen
	}
	if req.DbPoolMaxIdle > 0 {
		dbConfig.PoolMaxIdle = &req.DbPoolMaxIdle
	}

	// 更新数据库配置
	result, err := uc.UpdateTenantDatabase(ctx, req.TenantId, dbConfig)
	if err != nil {
		return nil, err
	}

	return convertTenant(result), nil
}

// MigrateToDedicatedWithAuth 迁移到独立数据库
func (uc *TenantUsecase) MigrateToDedicatedWithAuth(ctx context.Context, req *v1.MigrateToDedicatedRequest) (*v1.MigrateToDedicatedResponse, error) {
	// 构建数据库配置
	dbConfig := &database.TenantDBConfig{
		Driver:   req.DbDriver,
		Host:     req.DbHost,
		Port:     int(req.DbPort),
		Database: req.DbName,
		User:     req.DbUser,
		Password: req.DbPassword,
		SSLMode:  req.DbSslMode,
		Pool: database.PoolConfig{
			MaxOpenConns: int(req.DbPoolMaxOpen),
			MaxIdleConns: int(req.DbPoolMaxIdle),
		},
	}

	// 设置默认值
	if dbConfig.Pool.MaxOpenConns == 0 {
		dbConfig.Pool.MaxOpenConns = 50
	}
	if dbConfig.Pool.MaxIdleConns == 0 {
		dbConfig.Pool.MaxIdleConns = 10
	}

	// 执行迁移
	result, err := uc.MigrateToDedicated(ctx, req.TenantId, dbConfig)
	if err != nil {
		return &v1.MigrateToDedicatedResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &v1.MigrateToDedicatedResponse{
		Success:    true,
		Message:    "Migration completed successfully",
		DurationMs: result.Duration.Milliseconds(),
		Records:    result.Records,
	}, nil
}

// DeleteTenantWithAuth 删除租户
func (uc *TenantUsecase) DeleteTenantWithAuth(ctx context.Context, req *v1.DeleteTenantRequest) (*emptypb.Empty, error) {
	// 删除租户
	if err := uc.DeleteTenant(ctx, req.Id); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// convertTenant 转换租户对象为 Proto
func convertTenant(t *ent.Tenant) *v1.Tenant {
	proto := &v1.Tenant{
		Id:            t.ID,
		Name:          t.Name,
		Slug:          t.Slug,
		Logo:          t.Logo,
		Type:          int32(t.Type),
		Status:        int32(t.Status),
		MaxUsers:      int32(t.MaxUsers),
		MaxStorage:    int32(t.MaxStorage),
		DbDriver:      t.DbDriver,
		DbHost:        t.DbHost,
		DbPort:        int32(t.DbPort),
		DbName:        t.DbName,
		DbUser:        t.DbUser,
		DbPassword:    "", // 敏感字段脱敏，不返回明文密码
		DbSslMode:     t.DbSslMode,
		DbPoolMaxOpen: int32(t.DbPoolMaxOpen),
		DbPoolMaxIdle: int32(t.DbPoolMaxIdle),
		IsDedicated:   IsTenantDedicated(t),
		CreatedAt:     timestamppb.New(t.CreatedAt),
		UpdatedAt:     timestamppb.New(t.UpdatedAt),
	}

	if t.ExpireAt != nil {
		proto.ExpireAt = timestamppb.New(*t.ExpireAt)
	}

	return proto
}
