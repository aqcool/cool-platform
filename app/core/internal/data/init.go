package data

import (
	"context"
	"fmt"
	"time"

	"github.com/aqcool/cool-platform/app/core/internal/conf"
	"github.com/aqcool/cool-platform/app/core/internal/data/ent"
	"github.com/aqcool/cool-platform/app/core/internal/infra/authz"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// InitData initializes data and default configurations.
func InitData(data *Data, cfg *conf.Data, authzClient *authz.Client, logger log.Logger) error {
	logHelper := log.NewHelper(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := validateOpenFGA(cfg, authzClient); err != nil {
		panic(fmt.Sprintf("OpenFGA validation failed: %v", err))
	}

	if _, err := initDefaultTenantAndAdmin(ctx, data.db, authzClient); err != nil {
		panic(fmt.Sprintf("Failed to initialize default tenant and admin: %v", err))
	}
	logHelper.Info("Default tenant and admin initialized successfully")

	if err := initDefaultMenus(ctx, data.db); err != nil {
		logHelper.Warnf("Failed to initialize default menus: %v", err)
	} else {
		logHelper.Info("Default menus initialized successfully")
	}

	return nil
}

// initDefaultMenus creates default menu entries if none exist.
func initDefaultMenus(ctx context.Context, client *ent.Client) error {
	existing, err := client.Menu.Query().Limit(1).Exist(ctx)
	if err != nil {
		return fmt.Errorf("check menus: %w", err)
	}
	if existing {
		return nil
	}

	menus := []struct {
		ID        int64
		Pid       int64
		Title     string
		Name      string
		Path      string
		Icon      string
		Type      int
		Component string
		Redirect  string
		IsRoot    int
		Sort      int
		Status    int
	}{
		// Dashboard
		{ID: idgen.NextId(), Pid: 0, Title: "仪表盘", Name: "Dashboard", Path: "/dashboard", Icon: "DashboardOutlined", Type: 1, Component: "LAYOUT", Redirect: "/dashboard/console", IsRoot: 1, Sort: 1, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "控制台", Name: "Console", Path: "console", Icon: "", Type: 2, Component: "/core/dashboard/console/index", IsRoot: 0, Sort: 1, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "工作台", Name: "Workplace", Path: "workplace", Icon: "", Type: 2, Component: "/core/dashboard/workplace/index", IsRoot: 0, Sort: 2, Status: 1},

		// System Management
		{ID: idgen.NextId(), Pid: 0, Title: "系统管理", Name: "System", Path: "/system", Icon: "SettingOutlined", Type: 1, Component: "LAYOUT", Redirect: "/system/account", IsRoot: 1, Sort: 2, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "用户管理", Name: "AccountManagement", Path: "account", Icon: "UserOutlined", Type: 2, Component: "/core/user/index", IsRoot: 0, Sort: 1, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "角色管理", Name: "RoleManagement", Path: "role", Icon: "TeamOutlined", Type: 2, Component: "/core/role/index", IsRoot: 0, Sort: 2, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "菜单管理", Name: "MenuManagement", Path: "menu", Icon: "MenuOutlined", Type: 2, Component: "/core/menu/index", IsRoot: 0, Sort: 3, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "部门管理", Name: "DeptManagement", Path: "dept", Icon: "ApartmentOutlined", Type: 2, Component: "/core/dept/index", IsRoot: 0, Sort: 4, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "岗位管理", Name: "PostManagement", Path: "post", Icon: "IdcardOutlined", Type: 2, Component: "/core/post/index", IsRoot: 0, Sort: 5, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "权限管理", Name: "PermissionManagement", Path: "permission", Icon: "SafetyOutlined", Type: 2, Component: "/core/permission/index", IsRoot: 0, Sort: 6, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "字典管理", Name: "DictManagement", Path: "dict", Icon: "BookOutlined", Type: 2, Component: "/core/dict/index", IsRoot: 0, Sort: 7, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "配置管理", Name: "ConfigManagement", Path: "config", Icon: "ToolOutlined", Type: 2, Component: "/core/config/index", IsRoot: 0, Sort: 8, Status: 1},

		// Security
		{ID: idgen.NextId(), Pid: 0, Title: "安全管理", Name: "Security", Path: "/security", Icon: "SafetyCertificateOutlined", Type: 1, Component: "LAYOUT", Redirect: "/security/audit", IsRoot: 1, Sort: 3, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "审计日志", Name: "AuditLog", Path: "audit", Icon: "FileSearchOutlined", Type: 2, Component: "/core/audit/index", IsRoot: 0, Sort: 1, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "黑名单", Name: "Blacklist", Path: "blacklist", Icon: "StopOutlined", Type: 2, Component: "/core/blacklist/index", IsRoot: 0, Sort: 2, Status: 1},

		// Tenant
		{ID: idgen.NextId(), Pid: 0, Title: "租户管理", Name: "Tenant", Path: "/tenant", Icon: "BankOutlined", Type: 1, Component: "LAYOUT", Redirect: "/tenant/list", IsRoot: 1, Sort: 4, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "租户列表", Name: "TenantList", Path: "list", Icon: "", Type: 2, Component: "/core/tenant/index", IsRoot: 0, Sort: 1, Status: 1},

		// API
		{ID: idgen.NextId(), Pid: 0, Title: "API管理", Name: "API", Path: "/api", Icon: "ApiOutlined", Type: 1, Component: "LAYOUT", Redirect: "/api/key", IsRoot: 1, Sort: 5, Status: 1},
		{ID: idgen.NextId(), Pid: 0, Title: "API密钥", Name: "APIKey", Path: "key", Icon: "KeyOutlined", Type: 2, Component: "/core/apikey/index", IsRoot: 0, Sort: 1, Status: 1},
	}

	dashboardID := menus[0].ID
	systemID := menus[3].ID
	securityID := menus[11].ID
	tenantID := menus[14].ID
	apiID := menus[16].ID

	for i := range menus {
		switch menus[i].Pid {
		case 0:
			switch menus[i].Name {
			case "Console", "Workplace":
				menus[i].Pid = dashboardID
			case "AccountManagement", "RoleManagement", "MenuManagement", "DeptManagement", "PostManagement", "PermissionManagement", "DictManagement", "ConfigManagement":
				menus[i].Pid = systemID
			case "AuditLog", "Blacklist":
				menus[i].Pid = securityID
			case "TenantList":
				menus[i].Pid = tenantID
			case "APIKey":
				menus[i].Pid = apiID
			}
		}
	}

	now := time.Now()
	var builders []*ent.MenuCreate
	for _, m := range menus {
		builders = append(builders, client.Menu.Create().
			SetID(m.ID).
			SetPid(m.Pid).
			SetTitle(m.Title).
			SetName(m.Name).
			SetPath(m.Path).
			SetIcon(m.Icon).
			SetType(m.Type).
			SetComponent(m.Component).
			SetRedirect(m.Redirect).
			SetIsRoot(m.IsRoot).
			SetSort(m.Sort).
			SetStatus(m.Status).
			SetCreatedAt(now).
			SetUpdatedAt(now))
	}

	_, err = client.Menu.CreateBulk(builders...).Save(ctx)
	return err
}

// validateOpenFGA validates OpenFGA configuration.
// Run: go run scripts/init_openfga.go -api-url http://127.0.0.1:8080
// Then update config.yaml with the store_id from the output.
func validateOpenFGA(cfg *conf.Data, client *authz.Client) error {
	if cfg.Openfga == nil || cfg.Openfga.StoreId == "" {
		log.Warnf("OpenFGA store_id is not configured. Please run 'go run scripts/init_openfga.go' to initialize OpenFGA.")
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := client.ReadAuthorizationModels(ctx)
	if err != nil {
		return fmt.Errorf("failed to verify OpenFGA store: %w", err)
	}
	return nil
}
