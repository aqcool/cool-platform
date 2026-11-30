package migration

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/biz"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/account"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/apikey"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/dept"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/loginsession"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/menu"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/oauthclient"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/post"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/role"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlbinding"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent/samlprovider"
	"github.com/aqcool/cool-platform/app/core/internal/infra/database"
	"github.com/go-kratos/kratos/v2/log"
)

// TenantMigrator 租户数据迁移器
// 用于将租户数据从共享数据库迁移到独立数据库
type TenantMigrator struct {
	manager *database.DBManager[*ent.Client]
	logger  *log.Helper
}

// MigrateToDedicated 迁移租户数据到独立数据库
func (m *TenantMigrator) MigrateToDedicated(ctx context.Context, tenantID int64, dbConfig *database.TenantDBConfig, progressChan chan<- any) (*biz.MigrationResult, error) {
	startTime := time.Now()
	result := &biz.MigrationResult{
		TenantID: tenantID,
		Tables:   []string{},
		Records:  make(map[string]int64),
	}

	// 验证配置
	if err := dbConfig.Validate(); err != nil {
		result.Error = fmt.Sprintf("invalid database config: %v", err)
		return result, fmt.Errorf("invalid database config: %w", err)
	}

	// 获取共享数据库客户端
	sharedDB := m.manager.GetSharedClient()

	// 创建独立数据库客户端（会自动创建表结构）
	dedicatedDB, err := m.manager.CreateDedicatedClient(tenantID, dbConfig)
	if err != nil {
		result.Error = fmt.Sprintf("failed to create dedicated database: %v", err)
		return result, fmt.Errorf("failed to create dedicated database: %w", err)
	}

	// 定义需要迁移的表
	tables := []string{
		"account", "role", "menu", "dept", "post",
		"dict_type", "dict_data", "configuration",
		"apikey", "oauth_client", "login_session",
		"saml_provider", "saml_binding",
	}
	result.Tables = tables

	m.logger.Infof("Starting migration for tenant %d, total %d tables", tenantID, len(tables))

	// 逐个表迁移
	for i, tableName := range tables {
		// 发送进度
		if progressChan != nil {
			progressChan <- struct {
				TenantID        int64
				CurrentTable    string
				TotalTables     int
				ProcessedTables int
				Status          string
			}{
				TenantID:        tenantID,
				CurrentTable:    tableName,
				TotalTables:     len(tables),
				ProcessedTables: i,
				Status:          "migrating",
			}
		}

		m.logger.Infof("Migrating table: %s (%d/%d)", tableName, i+1, len(tables))

		// 迁移单个表
		count, err := m.migrateTable(ctx, sharedDB, dedicatedDB, tenantID, tableName)
		if err != nil {
			result.Error = fmt.Sprintf("failed to migrate table %s: %v", tableName, err)
			result.Success = false
			m.logger.Errorf("Migration failed for table %s: %v", tableName, err)
			return result, fmt.Errorf("failed to migrate table %s: %w", tableName, err)
		}

		result.Records[tableName] = count
		m.logger.Infof("Table %s migrated: %d records", tableName, count)

		// 发送进度
		if progressChan != nil {
			progressChan <- struct {
				TenantID        int64
				CurrentTable    string
				TotalTables     int
				ProcessedTables int
				CurrentRecords  int64
				TotalRecords    int64
				Status          string
			}{
				TenantID:        tenantID,
				CurrentTable:    tableName,
				TotalTables:     len(tables),
				ProcessedTables: i + 1,
				CurrentRecords:  count,
				TotalRecords:    count,
				Status:          "completed",
			}
		}
	}

	result.Success = true
	result.Duration = time.Since(startTime)
	m.logger.Infof("Migration completed for tenant %d in %v", tenantID, result.Duration)

	return result, nil
}

// migrateEntities 通用实体迁移框架
func migrateEntities[T any](
	ctx context.Context,
	tableName string,
	query func(ctx context.Context) ([]*T, error),
	createEntity func(ctx context.Context, e *T) error,
) (int64, error) {
	entities, err := query(ctx)
	if err != nil {
		return 0, fmt.Errorf("query %s failed: %w", tableName, err)
	}
	if len(entities) == 0 {
		return 0, nil
	}
	for _, e := range entities {
		if err := createEntity(ctx, e); err != nil {
			return 0, err
		}
	}
	return int64(len(entities)), nil
}

// migrateTable 迁移单个表
func (m *TenantMigrator) migrateTable(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64, tableName string) (int64, error) {
	switch tableName {
	case "account":
		return m.migrateAccount(ctx, sharedDB, dedicatedDB, tenantID)
	case "role":
		return m.migrateRole(ctx, sharedDB, dedicatedDB, tenantID)
	case "menu":
		return m.migrateMenu(ctx, sharedDB, dedicatedDB, tenantID)
	case "dept":
		return m.migrateDept(ctx, sharedDB, dedicatedDB, tenantID)
	case "post":
		return m.migratePost(ctx, sharedDB, dedicatedDB, tenantID)
	case "dict_type":
		return m.migrateDictType(ctx, sharedDB, dedicatedDB, tenantID)
	case "dict_data":
		return m.migrateDictData(ctx, sharedDB, dedicatedDB, tenantID)
	case "configuration":
		return m.migrateConfiguration(ctx, sharedDB, dedicatedDB, tenantID)
	case "apikey":
		return m.migrateAPIKey(ctx, sharedDB, dedicatedDB, tenantID)
	case "oauth_client":
		return m.migrateOAuthClient(ctx, sharedDB, dedicatedDB, tenantID)
	case "login_session":
		return m.migrateLoginSession(ctx, sharedDB, dedicatedDB, tenantID)
	case "saml_provider":
		return m.migrateSAMLProvider(ctx, sharedDB, dedicatedDB, tenantID)
	case "saml_binding":
		return m.migrateSAMLBinding(ctx, sharedDB, dedicatedDB, tenantID)
	default:
		return 0, fmt.Errorf("unknown table: %s", tableName)
	}
}

// migrateAccount 迁移 Account 表
func (m *TenantMigrator) migrateAccount(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "accounts",
		func(ctx context.Context) ([]*ent.Account, error) {
			return sharedDB.Account.Query().Where(account.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, acc *ent.Account) error {
			create := dedicatedDB.Account.Create().
				SetID(acc.ID).SetTenantID(acc.TenantID).SetDeptID(acc.DeptID).
				SetRealName(acc.RealName).SetUsername(acc.Username).SetPasswordHash(acc.PasswordHash).
				SetSalt(acc.Salt).SetAvatar(acc.Avatar).SetSex(acc.Sex).
				SetEmail(acc.Email).SetMobile(acc.Mobile).SetRemark(acc.Remark).
				SetStatus(acc.Status).SetName(acc.Name).SetAccess(acc.Access).
				SetCreatedAt(acc.CreatedAt).SetUpdatedAt(acc.UpdatedAt)
			if acc.LastActiveAt != nil {
				create.SetLastActiveAt(*acc.LastActiveAt)
			}
			if acc.PasswordResetToken != nil {
				create.SetPasswordResetToken(*acc.PasswordResetToken)
			}
			_, err := create.Save(ctx)
			if err != nil {
				return fmt.Errorf("create account %d failed: %w", acc.ID, err)
			}
			return nil
		},
	)
}

// migrateRole 迁移 Role 表
func (m *TenantMigrator) migrateRole(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "roles",
		func(ctx context.Context) ([]*ent.Role, error) {
			return sharedDB.Role.Query().Where(role.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, r *ent.Role) error {
			create := dedicatedDB.Role.Create().
				SetID(r.ID).SetTenantID(r.TenantID).SetName(r.Name).SetKey(r.Key).
				SetDataScope(r.DataScope).SetPid(r.Pid).SetLevel(r.Level).SetTree(r.Tree).
				SetRemark(r.Remark).SetSort(r.Sort).SetStatus(r.Status).
				SetCreatedAt(r.CreatedAt).SetUpdatedAt(r.UpdatedAt)
			if r.CustomDept != nil {
				create.SetCustomDept(r.CustomDept)
			}
			_, err := create.Save(ctx)
			if err != nil {
				return fmt.Errorf("create role %d failed: %w", r.ID, err)
			}
			return nil
		},
	)
}

// migrateMenu 迁移 Menu 表
func (m *TenantMigrator) migrateMenu(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "menus",
		func(ctx context.Context) ([]*ent.Menu, error) {
			return sharedDB.Menu.Query().Where(menu.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, menu *ent.Menu) error {
			_, err := dedicatedDB.Menu.Create().
				SetID(menu.ID).SetTenantID(menu.TenantID).SetPid(menu.Pid).SetTitle(menu.Title).
				SetName(menu.Name).SetPath(menu.Path).SetIcon(menu.Icon).SetType(menu.Type).
				SetComponent(menu.Component).SetRedirect(menu.Redirect).SetSort(menu.Sort).
				SetStatus(menu.Status).SetCreatedAt(menu.CreatedAt).SetUpdatedAt(menu.UpdatedAt).
				SetIsRoot(menu.IsRoot).SetIsFrame(menu.IsFrame).SetAlwaysShow(menu.AlwaysShow).
				SetRemark(menu.Remark).SetFrameSrc(menu.FrameSrc).SetKeepAlive(menu.KeepAlive).
				SetHidden(menu.Hidden).SetAffix(menu.Affix).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create menu %d failed: %w", menu.ID, err)
			}
			return nil
		},
	)
}

// migrateDept 迁移 Dept 表
func (m *TenantMigrator) migrateDept(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "depts",
		func(ctx context.Context) ([]*ent.Dept, error) {
			return sharedDB.Dept.Query().Where(dept.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, d *ent.Dept) error {
			_, err := dedicatedDB.Dept.Create().
				SetID(d.ID).SetTenantID(d.TenantID).SetPid(d.Pid).SetName(d.Name).
				SetCode(d.Code).SetType(d.Type).SetLeader(d.Leader).SetPhone(d.Phone).
				SetEmail(d.Email).SetLevel(d.Level).SetTree(d.Tree).SetSort(d.Sort).
				SetStatus(d.Status).SetCreatedAt(d.CreatedAt).SetUpdatedAt(d.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create dept %d failed: %w", d.ID, err)
			}
			return nil
		},
	)
}

// migratePost 迁移 Post 表
func (m *TenantMigrator) migratePost(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "posts",
		func(ctx context.Context) ([]*ent.Post, error) {
			return sharedDB.Post.Query().Where(post.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, p *ent.Post) error {
			_, err := dedicatedDB.Post.Create().
				SetID(p.ID).SetTenantID(p.TenantID).SetCode(p.Code).SetName(p.Name).
				SetRemark(p.Remark).SetSort(p.Sort).SetStatus(p.Status).
				SetCreatedAt(p.CreatedAt).SetUpdatedAt(p.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create post %d failed: %w", p.ID, err)
			}
			return nil
		},
	)
}

// migrateDictType 迁移 DictType 表（全局数据，不按租户过滤）
func (m *TenantMigrator) migrateDictType(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "dict_types",
		func(ctx context.Context) ([]*ent.DictType, error) {
			return sharedDB.DictType.Query().All(ctx)
		},
		func(ctx context.Context, dt *ent.DictType) error {
			_, err := dedicatedDB.DictType.Create().
				SetID(dt.ID).SetPid(dt.Pid).SetName(dt.Name).SetType(dt.Type).
				SetSort(dt.Sort).SetRemark(dt.Remark).SetStatus(dt.Status).
				SetCreatedAt(dt.CreatedAt).SetUpdatedAt(dt.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create dict type %d failed: %w", dt.ID, err)
			}
			return nil
		},
	)
}

// migrateDictData 迁移 DictData 表（全局数据，不按租户过滤）
func (m *TenantMigrator) migrateDictData(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "dict_data",
		func(ctx context.Context) ([]*ent.DictData, error) {
			return sharedDB.DictData.Query().All(ctx)
		},
		func(ctx context.Context, dd *ent.DictData) error {
			_, err := dedicatedDB.DictData.Create().
				SetID(dd.ID).SetLabel(dd.Label).SetValue(dd.Value).SetValueType(dd.ValueType).
				SetType(dd.Type).SetListClass(dd.ListClass).SetIsDefault(dd.IsDefault).
				SetSort(dd.Sort).SetRemark(dd.Remark).SetStatus(dd.Status).
				SetCreatedAt(dd.CreatedAt).SetUpdatedAt(dd.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create dict data %d failed: %w", dd.ID, err)
			}
			return nil
		},
	)
}

// migrateConfiguration 迁移 Configuration 表（全局数据，不按租户过滤）
func (m *TenantMigrator) migrateConfiguration(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "configurations",
		func(ctx context.Context) ([]*ent.Configuration, error) {
			return sharedDB.Configuration.Query().All(ctx)
		},
		func(ctx context.Context, c *ent.Configuration) error {
			_, err := dedicatedDB.Configuration.Create().
				SetID(c.ID).SetGroup(c.Group).SetName(c.Name).SetType(c.Type).SetKey(c.Key).
				SetConfigValue(c.ConfigValue).SetDefaultValue(c.DefaultValue).SetSort(c.Sort).
				SetTip(c.Tip).SetIsDefault(c.IsDefault).SetStatus(c.Status).
				SetCreatedAt(c.CreatedAt).SetUpdatedAt(c.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create configuration %d failed: %w", c.ID, err)
			}
			return nil
		},
	)
}

// migrateAPIKey 迁移 Apikey 表
func (m *TenantMigrator) migrateAPIKey(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "api_keys",
		func(ctx context.Context) ([]*ent.Apikey, error) {
			return sharedDB.Apikey.Query().Where(apikey.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, k *ent.Apikey) error {
			create := dedicatedDB.Apikey.Create().
				SetID(k.ID).SetTenantID(k.TenantID).SetName(k.Name).SetKey(k.Key).
				SetSecret(k.Secret).SetStatus(k.Status).SetCreatedAt(k.CreatedAt).SetUpdatedAt(k.UpdatedAt)
			if k.ExpiresAt != nil {
				create.SetExpiresAt(*k.ExpiresAt)
			}
			if k.Scopes != nil {
				create.SetScopes(k.Scopes)
			}
			if k.AllowedIps != nil {
				create.SetAllowedIps(k.AllowedIps)
			}
			if k.AllowedOrigins != nil {
				create.SetAllowedOrigins(k.AllowedOrigins)
			}
			create.SetRateLimit(k.RateLimit)
			_, err := create.Save(ctx)
			if err != nil {
				return fmt.Errorf("create api key %d failed: %w", k.ID, err)
			}
			return nil
		},
	)
}

// migrateOAuthClient 迁移 OAuthClient 表
func (m *TenantMigrator) migrateOAuthClient(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "oauth_clients",
		func(ctx context.Context) ([]*ent.OAuthClient, error) {
			return sharedDB.OAuthClient.Query().Where(oauthclient.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, c *ent.OAuthClient) error {
			create := dedicatedDB.OAuthClient.Create().
				SetID(c.ID).SetTenantID(c.TenantID).SetClientID(c.ClientID).SetClientSecret(c.ClientSecret).
				SetName(c.Name).SetStatus(c.Status).SetCreatedAt(c.CreatedAt).SetUpdatedAt(c.UpdatedAt).
				SetIsConfidential(c.IsConfidential).SetTokenLifetime(c.TokenLifetime).
				SetRefreshTokenLifetime(c.RefreshTokenLifetime).SetDescription(c.Description).
				SetLogoURL(c.LogoURL).SetHomepageURL(c.HomepageURL)
			if c.RedirectUris != nil {
				create.SetRedirectUris(c.RedirectUris)
			}
			if c.GrantTypes != nil {
				create.SetGrantTypes(c.GrantTypes)
			}
			if c.Scopes != nil {
				create.SetScopes(c.Scopes)
			}
			_, err := create.Save(ctx)
			if err != nil {
				return fmt.Errorf("create oauth client %d failed: %w", c.ID, err)
			}
			return nil
		},
	)
}

// migrateLoginSession 迁移 LoginSession 表
func (m *TenantMigrator) migrateLoginSession(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "login_sessions",
		func(ctx context.Context) ([]*ent.LoginSession, error) {
			return sharedDB.LoginSession.Query().Where(loginsession.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, s *ent.LoginSession) error {
			_, err := dedicatedDB.LoginSession.Create().
				SetID(s.ID).SetTenantID(s.TenantID).SetUserID(s.UserID).SetSessionToken(s.SessionToken).
				SetDeviceInfo(s.DeviceInfo).SetIPAddress(s.IPAddress).SetUserAgent(s.UserAgent).
				SetLastActiveAt(s.LastActiveAt).SetExpiresAt(s.ExpiresAt).SetStatus(s.Status).
				SetCreatedAt(s.CreatedAt).SetUpdatedAt(s.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create login session %d failed: %w", s.ID, err)
			}
			return nil
		},
	)
}

// migrateSAMLProvider 迁移 SAMLProvider 表
func (m *TenantMigrator) migrateSAMLProvider(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "saml_providers",
		func(ctx context.Context) ([]*ent.SAMLProvider, error) {
			return sharedDB.SAMLProvider.Query().Where(samlprovider.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, p *ent.SAMLProvider) error {
			_, err := dedicatedDB.SAMLProvider.Create().
				SetID(p.ID).SetTenantID(p.TenantID).SetName(p.Name).SetEntityID(p.EntityID).
				SetMetadataURL(p.MetadataURL).SetSSOURL(p.SSOURL).SetSloURL(p.SloURL).
				SetCertificate(p.Certificate).SetStatus(p.Status).
				SetCreatedAt(p.CreatedAt).SetUpdatedAt(p.UpdatedAt).
				Save(ctx)
			if err != nil {
				return fmt.Errorf("create saml provider %d failed: %w", p.ID, err)
			}
			return nil
		},
	)
}

// migrateSAMLBinding 迁移 SAMLBinding 表
func (m *TenantMigrator) migrateSAMLBinding(ctx context.Context, sharedDB, dedicatedDB *ent.Client, tenantID int64) (int64, error) {
	return migrateEntities(ctx, "saml_bindings",
		func(ctx context.Context) ([]*ent.SAMLBinding, error) {
			return sharedDB.SAMLBinding.Query().Where(samlbinding.TenantID(tenantID)).All(ctx)
		},
		func(ctx context.Context, b *ent.SAMLBinding) error {
			create := dedicatedDB.SAMLBinding.Create().
				SetID(b.ID).SetTenantID(b.TenantID).SetUserID(b.UserID).SetProviderID(b.ProviderID).
				SetNameID(b.NameID).SetCreatedAt(b.CreatedAt).SetUpdatedAt(b.UpdatedAt)
			if b.NameIDFormat != "" {
				create.SetNameIDFormat(b.NameIDFormat)
			}
			if b.Attributes != "" {
				create.SetAttributes(b.Attributes)
			}
			if b.SessionIndex != "" {
				create.SetSessionIndex(b.SessionIndex)
			}
			_, err := create.Save(ctx)
			if err != nil {
				return fmt.Errorf("create saml binding %d failed: %w", b.ID, err)
			}
			return nil
		},
	)
}

// RollbackMigration 回滚迁移（关闭独立数据库连接）
func (m *TenantMigrator) RollbackMigration(ctx context.Context, tenantID int64) error {
	m.logger.Infof("Rolling back migration for tenant %d", tenantID)
	return m.manager.CloseDedicated(tenantID)
}

// GetSharedClient 获取共享数据库客户端
func (m *TenantMigrator) GetSharedClient() *ent.Client {
	return m.manager.GetSharedClient()
}

// GetDedicatedClient 获取独立数据库客户端
func (m *TenantMigrator) GetDedicatedClient(tenantID int64) (*ent.Client, bool) {
	return m.manager.GetDedicatedClient(tenantID)
}
