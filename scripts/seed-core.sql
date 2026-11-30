-- Cool-Platform Core 幂等初始化种子脚本
-- 用途：在 Core 首次启动完成 ENT 建表后执行（make seed），可重复安全运行。
-- 内容：第一方控制台应用、全平台 Fail-Closed 权限分组与端点映射。

BEGIN;

-- =============================================================
-- 第一方控制台使用固定的公共客户端。部署时可通过 psql 变量传入完整回调地址。
\if :{?console_redirect_uris}
\else
\set console_redirect_uris '["http://localhost:8002/auth/console/callback","http://127.0.0.1:8002/auth/console/callback"]'
\endif
INSERT INTO oauth_client
    (id, tenant_id, client_id, client_secret, name, redirect_uris, grant_types, scopes,
     is_confidential, require_pkce, status, created_at, updated_at)
VALUES
    (950000000000001, 0, 'web-console', '', 'Web 控制台', :'console_redirect_uris'::jsonb,
     '["authorization_code","refresh_token"]', '["openid","profile"]',
     false, true, 1, NOW(), NOW())
ON CONFLICT (client_id) DO UPDATE SET
    redirect_uris = EXCLUDED.redirect_uris, grant_types = EXCLUDED.grant_types,
    scopes = EXCLUDED.scopes, is_confidential = false, require_pkce = true,
    client_secret = '', status = 1, updated_at = NOW()
WHERE oauth_client.tenant_id = 0;
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM oauth_client WHERE tenant_id = 0 AND client_id = 'web-console') THEN
        RAISE EXCEPTION 'web-console client_id is already registered to a tenant';
    END IF;
END $$;

-- 退役接口的自定义权限码也按路径清理，角色成员和继承关系仍保留。
WITH retired_permissions AS (
    DELETE FROM permission
    WHERE path LIKE '/v1/menu/%' OR path = '/v1/role/menus'
       OR path LIKE '/v1/dict/%' OR resource IN ('dict', 'core.dict')
       OR code LIKE 'core.dict.%' OR code LIKE 'dict:%'
    RETURNING code
)
DELETE FROM casbin_rules WHERE ptype IN ('p', 'g2', 'g3')
    OR (ptype = 'p2' AND (v2 IN (SELECT code FROM retired_permissions)
                         OR v2 LIKE 'core.dict.%' OR v2 LIKE 'dict:%'));
DELETE FROM permission_group g WHERE g.code IN ('core.menu', 'core.dict')
    AND NOT EXISTS (SELECT 1 FROM permission p WHERE p.group_id = g.id);
DROP TABLE IF EXISTS dict_data, dict_type;

-- =============================================================
-- 2. 权限分组
-- =============================================================
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 13, '系统权限配置', 'core.access', '开发环境的权限目录及菜单配置', 10, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.access');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000101, '系统·账号', 'core.account', '账号管理接口权限', 20, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.account');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000102, '系统·连接管理', 'core.apikey', 'API Key 管理接口权限', 21, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.apikey');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000103, '系统·审计', 'core.audit', '审计日志接口权限', 22, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.audit');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000104, '系统·认证会话', 'core.auth', '认证会话接口权限', 23, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.auth');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000105, '系统·验证码', 'core.captcha', '验证码接口权限', 24, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.captcha');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000106, '系统·配置', 'core.configuration', '系统配置接口权限', 25, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.configuration');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000107, '系统·部门', 'core.dept', '部门管理接口权限', 26, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.dept');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000110, '系统·登录集成', 'core.oauth', '第三方身份源接口权限', 29, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.oauth');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000111, '系统·接入管理', 'core.oauth_client', 'OAuth 客户端接口权限', 30, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.oauth_client');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000112, '系统·OIDC', 'core.oidc', 'OIDC 协议接口权限', 31, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.oidc');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000113, '系统·权限', 'core.permission', '权限管理接口权限', 32, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.permission');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000114, '系统·岗位', 'core.post', '岗位管理接口权限', 33, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.post');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000115, '系统·角色', 'core.role', '角色管理接口权限', 34, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.role');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000116, '系统·租户', 'core.tenant', '租户管理接口权限', 35, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'core.tenant');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000117, '消息·邮件', 'message.email', '邮件服务接口权限', 36, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'message.email');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000118, '消息·即时通讯', 'message.im', '即时通讯接口权限', 37, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'message.im');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000119, '消息·通知', 'message.notification', '站内通知接口权限', 38, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'message.notification');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000120, '消息·短信', 'message.sms', '短信服务接口权限', 39, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'message.sms');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000121, '消息·消息模板', 'message.template', '消息模板接口权限', 40, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'message.template');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000122, '智能中枢·智能体', 'mindcore.agent', '智能体接口权限', 41, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.agent');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000123, '智能中枢·制品', 'mindcore.artifact', '制品管理接口权限', 42, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.artifact');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000124, '智能中枢·数据库', 'mindcore.database', '数据库建模接口权限', 43, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.database');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000125, '智能中枢·评测', 'mindcore.evaluation', '评测中心接口权限', 44, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.evaluation');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000126, '智能中枢·收藏', 'mindcore.favorite', '我的收藏接口权限', 45, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.favorite');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000127, '智能中枢·集成', 'mindcore.integration', '集成管理接口权限', 46, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.integration');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000128, '智能中枢·知识库', 'mindcore.knowledge', '知识库接口权限', 47, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.knowledge');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000129, '智能中枢·插件', 'mindcore.plugin', '插件管理接口权限', 48, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.plugin');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000130, '智能中枢·提示词', 'mindcore.prompt_template', '提示词模板接口权限', 49, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.prompt_template');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000131, '智能中枢·会话', 'mindcore.session', '运行会话接口权限', 50, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.session');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000132, '智能中枢·技能', 'mindcore.skill', '技能管理接口权限', 51, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.skill');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000133, '智能中枢·工作流', 'mindcore.workflow', '工作流接口权限', 52, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'mindcore.workflow');
INSERT INTO permission_group (id, name, code, description, sort, status, created_at, updated_at)
SELECT 910000000000134, '存储·文件', 'storage.storage', '文件存储接口权限', 53, 1, NOW(), NOW()
WHERE NOT EXISTS (SELECT 1 FROM permission_group WHERE code = 'storage.storage');

-- =============================================================
-- 3. Fail-Closed 端点权限映射
-- =============================================================
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 226, g.id, '创建权限', 'core.permission.create', 2, 'permission', 'create', '/v1/permission/create', 'POST', '初始化权限管理入口；后续端点通过 Core API 配置', 10, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.access'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.create')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 846447775678533, g.id, '查看权限', 'core.permission.list', 1, 'permission', 'list', '/v1/permission/list', 'GET', '开发环境的管理端点权限配置', 22, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.access'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.list')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/permission/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 846447775699013, g.id, '查看权限分组', 'core.permission.group.list', 1, 'permission_group', 'list', '/v1/permission/group/list', 'GET', '开发环境的管理端点权限配置', 23, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.access'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.group.list')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/permission/group/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 846447775723589, g.id, '创建权限分组', 'core.permission.group.create', 2, 'permission_group', 'create', '/v1/permission/group/create', 'POST', '开发环境的管理端点权限配置', 24, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.access'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.group.create')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/group/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 846447775744069, g.id, '查看角色', 'core.role.list', 1, 'role', 'list', '/v1/role/list', 'GET', '开发环境的管理端点权限配置', 25, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.access'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.list')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/role/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000101, g.id, '账号·查看详情', 'core.account.get_profile', 1, 'core.account', 'get_profile', '/v1/account/profile', 'GET', 'GET /v1/account/profile', 1, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.get_profile')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/profile');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000102, g.id, '账号·查看详情', 'core.account.get_access', 1, 'core.account', 'get_access', '/v1/account/access', 'GET', 'GET /v1/account/access', 2, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.get_access')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/access');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000103, g.id, '账号·修改密码', 'core.account.change_password', 1, 'core.account', 'change_password', '/v1/account/change-password', 'POST', 'POST /v1/account/change-password', 3, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.change_password')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/change-password');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000104, g.id, '账号·查看详情', 'core.account.get_password_policy_status', 1, 'core.account', 'get_password_policy_status', '/v1/account/password-policy', 'GET', 'GET /v1/account/password-policy', 4, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.get_password_policy_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/password-policy');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000105, g.id, '账号·查看列表', 'core.account.list_accounts', 1, 'core.account', 'list_accounts', '/v1/account/list', 'GET', 'GET /v1/account/list', 5, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.list_accounts')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000106, g.id, '账号·创建', 'core.account.create_account', 1, 'core.account', 'create_account', '/v1/account/create', 'POST', 'POST /v1/account/create', 6, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.create_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000107, g.id, '账号·修改', 'core.account.update_account', 1, 'core.account', 'update_account', '/v1/account/update', 'POST', 'POST /v1/account/update', 7, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.update_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000108, g.id, '账号·删除', 'core.account.delete_account', 1, 'core.account', 'delete_account', '/v1/account/delete', 'POST', 'POST /v1/account/delete', 8, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.delete_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000109, g.id, '账号·查看详情', 'core.account.get_account', 1, 'core.account', 'get_account', '/v1/account/detail', 'GET', 'GET /v1/account/detail', 9, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.get_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000110, g.id, '账号·分配', 'core.account.assign_roles', 1, 'core.account', 'assign_roles', '/v1/account/roles', 'POST', 'POST /v1/account/roles', 10, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.assign_roles')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/roles');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000111, g.id, '账号·查看详情', 'core.account.get_account_roles', 1, 'core.account', 'get_account_roles', '/v1/account/roles', 'GET', 'GET /v1/account/roles', 11, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.get_account_roles')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/account/roles');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000112, g.id, '账号·解锁', 'core.account.unlock_account', 1, 'core.account', 'unlock_account', '/v1/account/unlock', 'POST', 'POST /v1/account/unlock', 12, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.account'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.account.unlock_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/account/unlock');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000113, g.id, '连接管理·创建', 'core.apikey.create_api_key', 1, 'core.apikey', 'create_api_key', '/v1/apikey/create', 'POST', 'POST /v1/apikey/create', 13, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.create_api_key')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/apikey/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000114, g.id, '连接管理·查看详情', 'core.apikey.get_api_key', 1, 'core.apikey', 'get_api_key', '/v1/apikey/detail', 'GET', 'GET /v1/apikey/detail', 14, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.get_api_key')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/apikey/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000115, g.id, '连接管理·查看列表', 'core.apikey.list_api_keys', 1, 'core.apikey', 'list_api_keys', '/v1/apikey/list', 'GET', 'GET /v1/apikey/list', 15, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.list_api_keys')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/apikey/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000116, g.id, '连接管理·修改', 'core.apikey.update_api_key', 1, 'core.apikey', 'update_api_key', '/v1/apikey/update', 'POST', 'POST /v1/apikey/update', 16, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.update_api_key')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/apikey/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000117, g.id, '连接管理·删除', 'core.apikey.delete_api_key', 1, 'core.apikey', 'delete_api_key', '/v1/apikey/delete', 'POST', 'POST /v1/apikey/delete', 17, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.delete_api_key')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/apikey/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000118, g.id, '连接管理·重置密钥', 'core.apikey.regenerate_secret', 1, 'core.apikey', 'regenerate_secret', '/v1/apikey/regenerate-secret', 'POST', 'POST /v1/apikey/regenerate-secret', 18, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.regenerate_secret')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/apikey/regenerate-secret');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000119, g.id, '连接管理·ValidateAPIKey', 'core.apikey.validate_api_key', 1, 'core.apikey', 'validate_api_key', '/v1/apikey/validate', 'POST', 'POST /v1/apikey/validate', 19, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.apikey'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.apikey.validate_api_key')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/apikey/validate');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000120, g.id, '审计·查看列表', 'core.audit.list_audit_logs', 1, 'core.audit', 'list_audit_logs', '/v1/audit/logs', 'GET', 'GET /v1/audit/logs', 20, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.audit'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.audit.list_audit_logs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/audit/logs');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000121, g.id, '审计·查看详情', 'core.audit.get_audit_log', 1, 'core.audit', 'get_audit_log', '/v1/audit/logs/detail', 'GET', 'GET /v1/audit/logs/detail', 21, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.audit'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.audit.get_audit_log')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/audit/logs/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000122, g.id, '审计·删除', 'core.audit.delete_audit_logs', 1, 'core.audit', 'delete_audit_logs', '/v1/audit/logs/delete', 'POST', 'POST /v1/audit/logs/delete', 22, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.audit'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.audit.delete_audit_logs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/audit/logs/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000123, g.id, '认证会话·Login', 'core.auth.login', 1, 'core.auth', 'login', '/v1/auth/login', 'POST', 'POST /v1/auth/login', 23, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.login')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/login');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000124, g.id, '认证会话·Logout', 'core.auth.logout', 1, 'core.auth', 'logout', '/v1/auth/logout', 'POST', 'POST /v1/auth/logout', 24, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.logout')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/logout');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000125, g.id, '认证会话·LogoutAll', 'core.auth.logout_all', 1, 'core.auth', 'logout_all', '/v1/auth/logout-all', 'POST', 'POST /v1/auth/logout-all', 25, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.logout_all')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/logout-all');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000126, g.id, '认证会话·RefreshToken', 'core.auth.refresh_token', 1, 'core.auth', 'refresh_token', '/v1/auth/refresh', 'POST', 'POST /v1/auth/refresh', 26, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.refresh_token')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/refresh');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000127, g.id, '认证会话·SwitchTenant', 'core.auth.switch_tenant', 1, 'core.auth', 'switch_tenant', '/v1/auth/switch-tenant', 'POST', 'POST /v1/auth/switch-tenant', 27, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.switch_tenant')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/switch-tenant');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000128, g.id, '认证会话·查看列表', 'core.auth.list_sessions', 1, 'core.auth', 'list_sessions', '/v1/auth/sessions', 'GET', 'GET /v1/auth/sessions', 28, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.list_sessions')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/auth/sessions');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000129, g.id, '认证会话·撤销', 'core.auth.revoke_session', 1, 'core.auth', 'revoke_session', '/v1/auth/sessions/delete', 'POST', 'POST /v1/auth/sessions/delete', 29, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.revoke_session')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/sessions/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000130, g.id, '认证会话·CheckIdentity', 'core.auth.check_identity', 1, 'core.auth', 'check_identity', '/v1/auth/check-identity', 'POST', 'POST /v1/auth/check-identity', 30, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.check_identity')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/check-identity');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000131, g.id, '认证会话·发送', 'core.auth.send_sms_code', 1, 'core.auth', 'send_sms_code', '/v1/auth/send-sms-code', 'POST', 'POST /v1/auth/send-sms-code', 31, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.send_sms_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/send-sms-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000132, g.id, '认证会话·发送', 'core.auth.send_email_code', 1, 'core.auth', 'send_email_code', '/v1/auth/send-email-code', 'POST', 'POST /v1/auth/send-email-code', 32, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.send_email_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/send-email-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000133, g.id, '认证会话·ResetPassword', 'core.auth.reset_password', 1, 'core.auth', 'reset_password', '/v1/auth/reset-password', 'POST', 'POST /v1/auth/reset-password', 33, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.reset_password')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/reset-password');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000134, g.id, '认证会话·发送', 'core.auth.send_reset_code', 1, 'core.auth', 'send_reset_code', '/v1/auth/send-reset-code', 'POST', 'POST /v1/auth/send-reset-code', 34, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.send_reset_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/send-reset-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000135, g.id, '认证会话·解锁', 'core.auth.unlock_account', 1, 'core.auth', 'unlock_account', '/v1/auth/unlock-account', 'POST', 'POST /v1/auth/unlock-account', 35, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.unlock_account')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/unlock-account');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000136, g.id, '认证会话·Register', 'core.auth.register', 1, 'core.auth', 'register', '/v1/auth/register', 'POST', 'POST /v1/auth/register', 36, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.register')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/register');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000137, g.id, '认证会话·发送', 'core.auth.send_register_code', 1, 'core.auth', 'send_register_code', '/v1/auth/send-register-code', 'POST', 'POST /v1/auth/send-register-code', 37, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.send_register_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/send-register-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000138, g.id, '认证会话·查看列表', 'core.auth.list_trusted_devices', 1, 'core.auth', 'list_trusted_devices', '/v1/auth/trusted-devices', 'GET', 'GET /v1/auth/trusted-devices', 38, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.list_trusted_devices')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/auth/trusted-devices');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000139, g.id, '认证会话·删除', 'core.auth.remove_trusted_device', 1, 'core.auth', 'remove_trusted_device', '/v1/auth/trusted-devices/delete', 'POST', 'POST /v1/auth/trusted-devices/delete', 39, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.remove_trusted_device')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/trusted-devices/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000140, g.id, '认证会话·Enable2FA', 'core.auth.enable2_fa', 1, 'core.auth', 'enable2_fa', '/v1/auth/2fa/enable', 'POST', 'POST /v1/auth/2fa/enable', 40, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.enable2_fa')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/2fa/enable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000141, g.id, '认证会话·VerifyAndEnable2FA', 'core.auth.verify_and_enable2_fa', 1, 'core.auth', 'verify_and_enable2_fa', '/v1/auth/2fa/verify-and-enable', 'POST', 'POST /v1/auth/2fa/verify-and-enable', 41, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.verify_and_enable2_fa')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/2fa/verify-and-enable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000142, g.id, '认证会话·Verify2FA', 'core.auth.verify2_fa', 1, 'core.auth', 'verify2_fa', '/v1/auth/2fa/verify', 'POST', 'POST /v1/auth/2fa/verify', 42, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.verify2_fa')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/2fa/verify');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000143, g.id, '认证会话·Disable2FA', 'core.auth.disable2_fa', 1, 'core.auth', 'disable2_fa', '/v1/auth/2fa/disable', 'POST', 'POST /v1/auth/2fa/disable', 43, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.disable2_fa')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/2fa/disable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000144, g.id, '认证会话·GenerateBackupCodes', 'core.auth.generate_backup_codes', 1, 'core.auth', 'generate_backup_codes', '/v1/auth/2fa/backup-codes', 'POST', 'POST /v1/auth/2fa/backup-codes', 44, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.auth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.auth.generate_backup_codes')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/auth/2fa/backup-codes');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000145, g.id, '验证码·GenerateCaptcha', 'core.captcha.generate_captcha', 1, 'core.captcha', 'generate_captcha', '/v1/captcha/generate', 'POST', 'POST /v1/captcha/generate', 45, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.captcha'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.captcha.generate_captcha')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/captcha/generate');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000146, g.id, '验证码·VerifyCaptcha', 'core.captcha.verify_captcha', 1, 'core.captcha', 'verify_captcha', '/v1/captcha/verify', 'POST', 'POST /v1/captcha/verify', 46, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.captcha'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.captcha.verify_captcha')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/captcha/verify');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000147, g.id, '配置·查看详情', 'core.configuration.get_configuration', 1, 'core.configuration', 'get_configuration', '/v1/configuration/detail', 'GET', 'GET /v1/configuration/detail', 47, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.get_configuration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/configuration/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000148, g.id, '配置·查看详情', 'core.configuration.get_configuration_by_group', 1, 'core.configuration', 'get_configuration_by_group', '/v1/configuration/by-group', 'GET', 'GET /v1/configuration/by-group', 48, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.get_configuration_by_group')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/configuration/by-group');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000149, g.id, '配置·查看列表', 'core.configuration.list_configurations', 1, 'core.configuration', 'list_configurations', '/v1/configuration/list', 'GET', 'GET /v1/configuration/list', 49, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.list_configurations')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/configuration/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000150, g.id, '配置·创建', 'core.configuration.create_configuration', 1, 'core.configuration', 'create_configuration', '/v1/configuration/create', 'POST', 'POST /v1/configuration/create', 50, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.create_configuration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/configuration/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000151, g.id, '配置·修改', 'core.configuration.update_configuration', 1, 'core.configuration', 'update_configuration', '/v1/configuration/update', 'POST', 'POST /v1/configuration/update', 51, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.update_configuration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/configuration/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000152, g.id, '配置·删除', 'core.configuration.delete_configuration', 1, 'core.configuration', 'delete_configuration', '/v1/configuration/delete', 'POST', 'POST /v1/configuration/delete', 52, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.delete_configuration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/configuration/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000153, g.id, '配置·批量修改', 'core.configuration.batch_update_configurations', 1, 'core.configuration', 'batch_update_configurations', '/v1/configuration/batch-update', 'POST', 'POST /v1/configuration/batch-update', 53, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.batch_update_configurations')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/configuration/batch-update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000154, g.id, '配置·查看详情', 'core.configuration.get_configuration_value', 1, 'core.configuration', 'get_configuration_value', '/v1/configuration/value', 'GET', 'GET /v1/configuration/value', 54, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.get_configuration_value')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/configuration/value');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000155, g.id, '配置·查看详情', 'core.configuration.get_public_login_config', 1, 'core.configuration', 'get_public_login_config', '/v1/public/configuration/login', 'GET', 'GET /v1/public/configuration/login', 55, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.get_public_login_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/public/configuration/login');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000156, g.id, '配置·查看详情', 'core.configuration.get_tenant_storage_config', 1, 'core.configuration', 'get_tenant_storage_config', '/v1/configuration/tenant-storage', 'GET', 'GET /v1/configuration/tenant-storage', 56, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.configuration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.configuration.get_tenant_storage_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/configuration/tenant-storage');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000157, g.id, '部门·查看列表', 'core.dept.list_depts', 1, 'core.dept', 'list_depts', '/v1/dept/list', 'GET', 'GET /v1/dept/list', 57, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.list_depts')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/dept/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000158, g.id, '部门·查看详情', 'core.dept.get_dept', 1, 'core.dept', 'get_dept', '/v1/dept/detail', 'GET', 'GET /v1/dept/detail', 58, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.get_dept')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/dept/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000159, g.id, '部门·创建', 'core.dept.create_dept', 1, 'core.dept', 'create_dept', '/v1/dept/create', 'POST', 'POST /v1/dept/create', 59, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.create_dept')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/dept/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000160, g.id, '部门·修改', 'core.dept.update_dept', 1, 'core.dept', 'update_dept', '/v1/dept/update', 'POST', 'POST /v1/dept/update', 60, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.update_dept')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/dept/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000161, g.id, '部门·删除', 'core.dept.delete_dept', 1, 'core.dept', 'delete_dept', '/v1/dept/delete', 'POST', 'POST /v1/dept/delete', 61, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.delete_dept')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/dept/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000162, g.id, '部门·移动', 'core.dept.move_dept', 1, 'core.dept', 'move_dept', '/v1/dept/move', 'POST', 'POST /v1/dept/move', 62, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.move_dept')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/dept/move');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000163, g.id, '部门·查看树', 'core.dept.get_dept_tree', 1, 'core.dept', 'get_dept_tree', '/v1/dept/tree', 'GET', 'GET /v1/dept/tree', 63, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.dept'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.dept.get_dept_tree')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/dept/tree');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000181, g.id, '登录集成·Authorize', 'core.oauth.authorize', 1, 'core.oauth', 'authorize', '/oauth/authorize', 'GET', 'GET /oauth/authorize', 81, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.authorize')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/oauth/authorize');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000182, g.id, '登录集成·Token', 'core.oauth.token', 1, 'core.oauth', 'token', '/oauth/token', 'POST', 'POST /oauth/token', 82, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.token')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/oauth/token');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000183, g.id, '登录集成·Introspect', 'core.oauth.introspect', 1, 'core.oauth', 'introspect', '/oauth/introspect', 'POST', 'POST /oauth/introspect', 83, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.introspect')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/oauth/introspect');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000184, g.id, '登录集成·Revoke', 'core.oauth.revoke', 1, 'core.oauth', 'revoke', '/oauth/revoke', 'POST', 'POST /oauth/revoke', 84, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.revoke')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/oauth/revoke');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000185, g.id, '登录集成·查看列表', 'core.oauth.list_providers', 1, 'core.oauth', 'list_providers', '/v1/oauth/providers', 'GET', 'GET /v1/oauth/providers', 85, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.list_providers')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth/providers');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000186, g.id, '登录集成·OAuthLogin', 'core.oauth.o_auth_login', 1, 'core.oauth', 'o_auth_login', '/v1/oauth/login', 'POST', 'POST /v1/oauth/login', 86, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.o_auth_login')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/login');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000187, g.id, '登录集成·查看列表', 'core.oauth.list_bindings', 1, 'core.oauth', 'list_bindings', '/v1/oauth/bindings', 'GET', 'GET /v1/oauth/bindings', 87, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.list_bindings')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth/bindings');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000188, g.id, '登录集成·BindOAuth', 'core.oauth.bind_o_auth', 1, 'core.oauth', 'bind_o_auth', '/v1/oauth/bind', 'POST', 'POST /v1/oauth/bind', 88, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.bind_o_auth')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/bind');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000189, g.id, '登录集成·查看列表', 'core.oauth.list_o_auth_provider_configs', 1, 'core.oauth', 'list_o_auth_provider_configs', '/v1/oauth-provider/list', 'GET', 'GET /v1/oauth-provider/list', 89, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.list_o_auth_provider_configs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth-provider/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000190, g.id, '登录集成·查看详情', 'core.oauth.get_o_auth_provider_config', 1, 'core.oauth', 'get_o_auth_provider_config', '/v1/oauth-provider/detail', 'GET', 'GET /v1/oauth-provider/detail', 90, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.get_o_auth_provider_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth-provider/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000191, g.id, '登录集成·创建', 'core.oauth.create_o_auth_provider_config', 1, 'core.oauth', 'create_o_auth_provider_config', '/v1/oauth-provider/create', 'POST', 'POST /v1/oauth-provider/create', 91, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.create_o_auth_provider_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-provider/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000192, g.id, '登录集成·修改', 'core.oauth.update_o_auth_provider_config', 1, 'core.oauth', 'update_o_auth_provider_config', '/v1/oauth-provider/update', 'POST', 'POST /v1/oauth-provider/update', 92, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.update_o_auth_provider_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-provider/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000193, g.id, '登录集成·删除', 'core.oauth.delete_o_auth_provider_config', 1, 'core.oauth', 'delete_o_auth_provider_config', '/v1/oauth-provider/delete', 'POST', 'POST /v1/oauth-provider/delete', 93, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.delete_o_auth_provider_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-provider/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000434, g.id, '登录集成·测试', 'core.oauth.test_o_auth_provider', 1, 'core.oauth', 'test_o_auth_provider', '/v1/oauth-provider/test', 'POST', 'POST /v1/oauth-provider/test', 94, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth.test_o_auth_provider')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-provider/test');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000194, g.id, '接入管理·创建', 'core.oauth_client.create_o_auth_client', 1, 'core.oauth_client', 'create_o_auth_client', '/v1/oauth-client/create', 'POST', 'POST /v1/oauth-client/create', 94, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.create_o_auth_client')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-client/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000195, g.id, '接入管理·查看详情', 'core.oauth_client.get_o_auth_client', 1, 'core.oauth_client', 'get_o_auth_client', '/v1/oauth-client/detail', 'GET', 'GET /v1/oauth-client/detail', 95, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.get_o_auth_client')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth-client/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000196, g.id, '接入管理·查看列表', 'core.oauth_client.list_o_auth_clients', 1, 'core.oauth_client', 'list_o_auth_clients', '/v1/oauth-client/list', 'GET', 'GET /v1/oauth-client/list', 96, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.list_o_auth_clients')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth-client/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000197, g.id, '接入管理·修改', 'core.oauth_client.update_o_auth_client', 1, 'core.oauth_client', 'update_o_auth_client', '/v1/oauth-client/update', 'POST', 'POST /v1/oauth-client/update', 97, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.update_o_auth_client')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-client/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000198, g.id, '接入管理·删除', 'core.oauth_client.delete_o_auth_client', 1, 'core.oauth_client', 'delete_o_auth_client', '/v1/oauth-client/delete', 'POST', 'POST /v1/oauth-client/delete', 98, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.delete_o_auth_client')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-client/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000199, g.id, '接入管理·重置密钥', 'core.oauth_client.regenerate_client_secret', 1, 'core.oauth_client', 'regenerate_client_secret', '/v1/oauth-client/regenerate-secret', 'POST', 'POST /v1/oauth-client/regenerate-secret', 99, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.regenerate_client_secret')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-client/regenerate-secret');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000435, g.id, '接入管理·查看授权', 'core.oauth_client.list_client_authorizations', 1, 'core.oauth_client', 'list_client_authorizations', '/v1/oauth-client/authorizations', 'GET', 'GET /v1/oauth-client/authorizations', 100, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.list_client_authorizations')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth-client/authorizations');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000436, g.id, '接入管理·撤销授权', 'core.oauth_client.revoke_client_authorization', 1, 'core.oauth_client', 'revoke_client_authorization', '/v1/oauth-client/revoke-authorization', 'POST', 'POST /v1/oauth-client/revoke-authorization', 101, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oauth_client'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oauth_client.revoke_client_authorization')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth-client/revoke-authorization');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000200, g.id, 'OIDC·Discovery', 'core.oidc.discovery', 1, 'core.oidc', 'discovery', '/.well-known/openid-configuration', 'GET', 'GET /.well-known/openid-configuration', 100, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oidc'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oidc.discovery')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/.well-known/openid-configuration');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000201, g.id, 'OIDC·JWKS', 'core.oidc.jwks', 1, 'core.oidc', 'jwks', '/.well-known/jwks.json', 'GET', 'GET /.well-known/jwks.json', 101, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oidc'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oidc.jwks')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/.well-known/jwks.json');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000202, g.id, 'OIDC·UserInfo', 'core.oidc.user_info', 1, 'core.oidc', 'user_info', '/oauth/userinfo', 'GET', 'GET /oauth/userinfo', 102, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oidc'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oidc.user_info')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/oauth/userinfo');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000203, g.id, 'OIDC·EndSession', 'core.oidc.end_session', 1, 'core.oidc', 'end_session', '/oauth/logout', 'GET', 'GET /oauth/logout', 103, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oidc'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oidc.end_session')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/oauth/logout');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000204, g.id, 'OIDC·DeviceAuthorization', 'core.oidc.device_authorization', 1, 'core.oidc', 'device_authorization', '/oauth/device_authorization', 'POST', 'POST /oauth/device_authorization', 104, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.oidc'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.oidc.device_authorization')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/oauth/device_authorization');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000206, g.id, '权限·修改', 'core.permission.update_permission', 1, 'core.permission', 'update_permission', '/v1/permission/update', 'POST', 'POST /v1/permission/update', 106, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.update_permission')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000207, g.id, '权限·删除', 'core.permission.delete_permission', 1, 'core.permission', 'delete_permission', '/v1/permission/delete', 'POST', 'POST /v1/permission/delete', 107, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.delete_permission')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000208, g.id, '权限·查看详情', 'core.permission.get_permission', 1, 'core.permission', 'get_permission', '/v1/permission/detail', 'GET', 'GET /v1/permission/detail', 108, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.get_permission')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/permission/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000211, g.id, '权限·修改', 'core.permission.update_permission_group', 1, 'core.permission', 'update_permission_group', '/v1/permission/group/update', 'POST', 'POST /v1/permission/group/update', 111, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.update_permission_group')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/group/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000212, g.id, '权限·删除', 'core.permission.delete_permission_group', 1, 'core.permission', 'delete_permission_group', '/v1/permission/group/delete', 'POST', 'POST /v1/permission/group/delete', 112, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.delete_permission_group')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/permission/group/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000213, g.id, '权限·查看详情', 'core.permission.get_permission_group', 1, 'core.permission', 'get_permission_group', '/v1/permission/group/detail', 'GET', 'GET /v1/permission/group/detail', 113, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.permission'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.permission.get_permission_group')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/permission/group/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000215, g.id, '岗位·查看列表', 'core.post.list_posts', 1, 'core.post', 'list_posts', '/v1/post/list', 'GET', 'GET /v1/post/list', 115, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.post'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.post.list_posts')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/post/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000216, g.id, '岗位·查看详情', 'core.post.get_post', 1, 'core.post', 'get_post', '/v1/post/detail', 'GET', 'GET /v1/post/detail', 116, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.post'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.post.get_post')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/post/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000217, g.id, '岗位·创建', 'core.post.create_post', 1, 'core.post', 'create_post', '/v1/post/create', 'POST', 'POST /v1/post/create', 117, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.post'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.post.create_post')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/post/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000218, g.id, '岗位·修改', 'core.post.update_post', 1, 'core.post', 'update_post', '/v1/post/update', 'POST', 'POST /v1/post/update', 118, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.post'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.post.update_post')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/post/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000219, g.id, '岗位·删除', 'core.post.delete_post', 1, 'core.post', 'delete_post', '/v1/post/delete', 'POST', 'POST /v1/post/delete', 119, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.post'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.post.delete_post')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/post/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000221, g.id, '角色·查看详情', 'core.role.get_role', 1, 'core.role', 'get_role', '/v1/role/detail', 'GET', 'GET /v1/role/detail', 121, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.get_role')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/role/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000222, g.id, '角色·创建', 'core.role.create_role', 1, 'core.role', 'create_role', '/v1/role/create', 'POST', 'POST /v1/role/create', 122, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.create_role')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000223, g.id, '角色·修改', 'core.role.update_role', 1, 'core.role', 'update_role', '/v1/role/update', 'POST', 'POST /v1/role/update', 123, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.update_role')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000224, g.id, '角色·删除', 'core.role.delete_role', 1, 'core.role', 'delete_role', '/v1/role/delete', 'POST', 'POST /v1/role/delete', 124, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.delete_role')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000225, g.id, '角色·移动', 'core.role.move_role', 1, 'core.role', 'move_role', '/v1/role/move', 'POST', 'POST /v1/role/move', 125, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.move_role')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/move');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000226, g.id, '角色·查看树', 'core.role.get_role_tree', 1, 'core.role', 'get_role_tree', '/v1/role/tree', 'GET', 'GET /v1/role/tree', 126, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.get_role_tree')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/role/tree');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000229, g.id, '角色·分配', 'core.role.assign_role_to_user', 1, 'core.role', 'assign_role_to_user', '/v1/role/users', 'POST', 'POST /v1/role/users', 129, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.assign_role_to_user')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/users');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000230, g.id, '角色·撤销', 'core.role.revoke_role_from_user', 1, 'core.role', 'revoke_role_from_user', '/v1/role/users/delete', 'POST', 'POST /v1/role/users/delete', 130, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.revoke_role_from_user')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/users/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000231, g.id, '角色·查看详情', 'core.role.get_role_users', 1, 'core.role', 'get_role_users', '/v1/role/users', 'GET', 'GET /v1/role/users', 131, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.get_role_users')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/role/users');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000232, g.id, '角色·分配', 'core.role.assign_permissions', 1, 'core.role', 'assign_permissions', '/v1/role/permissions', 'POST', 'POST /v1/role/permissions', 132, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.assign_permissions')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/role/permissions');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000233, g.id, '角色·查看详情', 'core.role.get_role_permissions', 1, 'core.role', 'get_role_permissions', '/v1/role/permissions', 'GET', 'GET /v1/role/permissions', 133, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.role'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.role.get_role_permissions')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/role/permissions');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000234, g.id, '租户·创建', 'core.tenant.create_tenant', 1, 'core.tenant', 'create_tenant', '/v1/tenant/create', 'POST', 'POST /v1/tenant/create', 134, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.create_tenant')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tenant/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000235, g.id, '租户·查看详情', 'core.tenant.get_tenant', 1, 'core.tenant', 'get_tenant', '/v1/tenant/detail', 'GET', 'GET /v1/tenant/detail', 135, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.get_tenant')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/tenant/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000236, g.id, '租户·查看详情', 'core.tenant.get_tenant_by_slug', 1, 'core.tenant', 'get_tenant_by_slug', '/v1/tenant/by-slug', 'GET', 'GET /v1/tenant/by-slug', 136, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.get_tenant_by_slug')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/tenant/by-slug');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000237, g.id, '租户·查看列表', 'core.tenant.list_tenants', 1, 'core.tenant', 'list_tenants', '/v1/tenant/list', 'GET', 'GET /v1/tenant/list', 137, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.list_tenants')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/tenant/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000238, g.id, '租户·修改', 'core.tenant.update_tenant', 1, 'core.tenant', 'update_tenant', '/v1/tenant/update', 'POST', 'POST /v1/tenant/update', 138, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.update_tenant')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tenant/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000239, g.id, '租户·修改状态', 'core.tenant.update_tenant_status', 1, 'core.tenant', 'update_tenant_status', '/v1/tenant/update-status', 'POST', 'POST /v1/tenant/update-status', 139, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.update_tenant_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tenant/update-status');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000240, g.id, '租户·删除', 'core.tenant.delete_tenant', 1, 'core.tenant', 'delete_tenant', '/v1/tenant/delete', 'POST', 'POST /v1/tenant/delete', 140, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'core.tenant'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'core.tenant.delete_tenant')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tenant/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000257, g.id, '邮件·发送', 'message.email.send_email', 1, 'message.email', 'send_email', '/v1/email/send', 'POST', 'POST /v1/email/send', 157, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.email'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.email.send_email')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/email/send');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000258, g.id, '邮件·发送', 'message.email.send_template_email', 1, 'message.email', 'send_template_email', '/v1/email/send-template', 'POST', 'POST /v1/email/send-template', 158, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.email'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.email.send_template_email')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/email/send-template');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000259, g.id, '邮件·发送', 'message.email.send_batch_email', 1, 'message.email', 'send_batch_email', '/v1/email/send-batch', 'POST', 'POST /v1/email/send-batch', 159, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.email'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.email.send_batch_email')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/email/send-batch');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000260, g.id, '邮件·查看详情', 'message.email.get_email_status', 1, 'message.email', 'get_email_status', '/v1/email/detail', 'GET', 'GET /v1/email/detail', 160, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.email'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.email.get_email_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/email/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000437, g.id, '邮件·发送日志', 'message.email.list_send_logs', 1, 'message.email', 'list_send_logs', '/v1/send-log/list', 'GET', 'GET /v1/send-log/list', 161, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.email'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.email.list_send_logs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/send-log/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000261, g.id, '即时通讯·创建', 'message.im.create_conversation', 1, 'message.im', 'create_conversation', '/v1/conversation/create', 'POST', 'POST /v1/conversation/create', 161, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.create_conversation')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/conversation/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000262, g.id, '即时通讯·查看详情', 'message.im.get_conversation', 1, 'message.im', 'get_conversation', '/v1/conversation/detail', 'GET', 'GET /v1/conversation/detail', 162, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_conversation')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/conversation/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000263, g.id, '即时通讯·查看详情', 'message.im.get_conversations', 1, 'message.im', 'get_conversations', '/v1/conversation/list', 'GET', 'GET /v1/conversation/list', 163, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_conversations')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/conversation/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000264, g.id, '即时通讯·查看详情', 'message.im.get_history', 1, 'message.im', 'get_history', '/v1/message/list', 'GET', 'GET /v1/message/list', 164, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_history')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/message/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000265, g.id, '即时通讯·标记已读', 'message.im.mark_messages_as_read', 1, 'message.im', 'mark_messages_as_read', '/v1/conversation/mark-read', 'POST', 'POST /v1/conversation/mark-read', 165, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.mark_messages_as_read')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/conversation/mark-read');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000266, g.id, '即时通讯·撤回消息', 'message.im.recall_message', 1, 'message.im', 'recall_message', '/v1/message/recall', 'POST', 'POST /v1/message/recall', 166, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.recall_message')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/message/recall');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000267, g.id, '即时通讯·加入会话', 'message.im.join_conversation', 1, 'message.im', 'join_conversation', '/v1/conversation/join', 'POST', 'POST /v1/conversation/join', 167, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.join_conversation')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/conversation/join');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000268, g.id, '即时通讯·离开会话', 'message.im.leave_conversation', 1, 'message.im', 'leave_conversation', '/v1/conversation/leave', 'POST', 'POST /v1/conversation/leave', 168, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.leave_conversation')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/conversation/leave');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000269, g.id, '即时通讯·签发令牌', 'message.im.generate_im_token', 1, 'message.im', 'generate_im_token', '/v1/im/token', 'POST', 'POST /v1/im/token', 169, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.generate_im_token')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/im/token');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000270, g.id, '即时通讯·查看详情', 'message.im.get_presence', 1, 'message.im', 'get_presence', '/v1/conversation/presence', 'GET', 'GET /v1/conversation/presence', 170, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_presence')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/conversation/presence');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000271, g.id, '即时通讯·查看详情', 'message.im.get_message_read_status', 1, 'message.im', 'get_message_read_status', '/v1/message/read-status', 'GET', 'GET /v1/message/read-status', 171, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_message_read_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/message/read-status');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000272, g.id, '即时通讯·搜索消息', 'message.im.search_messages', 1, 'message.im', 'search_messages', '/v1/message/search', 'GET', 'GET /v1/message/search', 172, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.search_messages')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/message/search');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000273, g.id, '即时通讯·创建', 'message.im.create_file_upload', 1, 'message.im', 'create_file_upload', '/v1/im-file/upload', 'POST', 'POST /v1/im-file/upload', 173, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.create_file_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/im-file/upload');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000274, g.id, '即时通讯·查看详情', 'message.im.get_file_info', 1, 'message.im', 'get_file_info', '/v1/im-file/detail', 'GET', 'GET /v1/im-file/detail', 174, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_file_info')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/im-file/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000275, g.id, '即时通讯·删除', 'message.im.delete_file', 1, 'message.im', 'delete_file', '/v1/im-file/delete', 'POST', 'POST /v1/im-file/delete', 175, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.delete_file')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/im-file/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000276, g.id, '即时通讯·查看详情', 'message.im.get_user_presence', 1, 'message.im', 'get_user_presence', '/v1/user/presence', 'GET', 'GET /v1/user/presence', 176, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_user_presence')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/user/presence');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000277, g.id, '即时通讯·编辑消息', 'message.im.edit_message', 1, 'message.im', 'edit_message', '/v1/message/edit', 'POST', 'POST /v1/message/edit', 177, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.edit_message')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/message/edit');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000278, g.id, '即时通讯·置顶消息', 'message.im.pin_message', 1, 'message.im', 'pin_message', '/v1/message/pin', 'POST', 'POST /v1/message/pin', 178, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.pin_message')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/message/pin');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000279, g.id, '即时通讯·查看详情', 'message.im.get_pinned_messages', 1, 'message.im', 'get_pinned_messages', '/v1/conversation/pinned', 'GET', 'GET /v1/conversation/pinned', 179, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.im'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.im.get_pinned_messages')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/conversation/pinned');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000280, g.id, '通知·创建', 'message.notification.create_notification', 1, 'message.notification', 'create_notification', '/v1/notification/create', 'POST', 'POST /v1/notification/create', 180, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.create_notification')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/notification/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000281, g.id, '通知·创建', 'message.notification.create_broadcast_notification', 1, 'message.notification', 'create_broadcast_notification', '/v1/notification/broadcast', 'POST', 'POST /v1/notification/broadcast', 181, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.create_broadcast_notification')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/notification/broadcast');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000282, g.id, '通知·查看详情', 'message.notification.get_notification', 1, 'message.notification', 'get_notification', '/v1/notification/detail', 'GET', 'GET /v1/notification/detail', 182, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.get_notification')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/notification/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000283, g.id, '通知·查看列表', 'message.notification.list_notifications', 1, 'message.notification', 'list_notifications', '/v1/notification/list', 'GET', 'GET /v1/notification/list', 183, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.list_notifications')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/notification/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000284, g.id, '通知·MarkAsRead', 'message.notification.mark_as_read', 1, 'message.notification', 'mark_as_read', '/v1/notification/mark-read', 'POST', 'POST /v1/notification/mark-read', 184, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.mark_as_read')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/notification/mark-read');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000285, g.id, '通知·MarkAllAsRead', 'message.notification.mark_all_as_read', 1, 'message.notification', 'mark_all_as_read', '/v1/notification/mark-all-read', 'POST', 'POST /v1/notification/mark-all-read', 185, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.mark_all_as_read')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/notification/mark-all-read');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000286, g.id, '通知·查看详情', 'message.notification.get_unread_count', 1, 'message.notification', 'get_unread_count', '/v1/notification/unread-count', 'GET', 'GET /v1/notification/unread-count', 186, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.get_unread_count')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/notification/unread-count');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000287, g.id, '通知·删除', 'message.notification.delete_notification', 1, 'message.notification', 'delete_notification', '/v1/notification/delete', 'POST', 'POST /v1/notification/delete', 187, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.notification'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.notification.delete_notification')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/notification/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000288, g.id, '短信·发送', 'message.sms.send_sms', 1, 'message.sms', 'send_sms', '/v1/sms/send', 'POST', 'POST /v1/sms/send', 188, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.sms'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.sms.send_sms')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/sms/send');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000289, g.id, '短信·发送', 'message.sms.send_template_sms', 1, 'message.sms', 'send_template_sms', '/v1/sms/send-template', 'POST', 'POST /v1/sms/send-template', 189, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.sms'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.sms.send_template_sms')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/sms/send-template');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000290, g.id, '短信·发送', 'message.sms.send_verification_code', 1, 'message.sms', 'send_verification_code', '/v1/sms/send-verification-code', 'POST', 'POST /v1/sms/send-verification-code', 190, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.sms'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.sms.send_verification_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/sms/send-verification-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000291, g.id, '短信·VerifyCode', 'message.sms.verify_code', 1, 'message.sms', 'verify_code', '/v1/sms/verify-code', 'POST', 'POST /v1/sms/verify-code', 191, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.sms'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.sms.verify_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/sms/verify-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000292, g.id, '短信·查看详情', 'message.sms.get_sms_status', 1, 'message.sms', 'get_sms_status', '/v1/sms/detail', 'GET', 'GET /v1/sms/detail', 192, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.sms'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.sms.get_sms_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/sms/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000293, g.id, '消息模板·创建', 'message.template.create_template', 1, 'message.template', 'create_template', '/v1/template/create', 'POST', 'POST /v1/template/create', 193, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.create_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/template/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000294, g.id, '消息模板·修改', 'message.template.update_template', 1, 'message.template', 'update_template', '/v1/template/update', 'POST', 'POST /v1/template/update', 194, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.update_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/template/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000295, g.id, '消息模板·查看详情', 'message.template.get_template', 1, 'message.template', 'get_template', '/v1/template/detail', 'GET', 'GET /v1/template/detail', 195, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.get_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/template/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000296, g.id, '消息模板·查看详情', 'message.template.get_template_by_code', 1, 'message.template', 'get_template_by_code', '/v1/template/by-code', 'GET', 'GET /v1/template/by-code', 196, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.get_template_by_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/template/by-code');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000297, g.id, '消息模板·查看列表', 'message.template.list_templates', 1, 'message.template', 'list_templates', '/v1/template/list', 'GET', 'GET /v1/template/list', 197, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.list_templates')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/template/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000298, g.id, '消息模板·删除', 'message.template.delete_template', 1, 'message.template', 'delete_template', '/v1/template/delete', 'POST', 'POST /v1/template/delete', 198, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.delete_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/template/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000299, g.id, '消息模板·PreviewTemplate', 'message.template.preview_template', 1, 'message.template', 'preview_template', '/v1/template/preview', 'POST', 'POST /v1/template/preview', 199, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'message.template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'message.template.preview_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/template/preview');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000300, g.id, '智能体·创建', 'mindcore.agent.create_agent', 1, 'mindcore.agent', 'create_agent', '/v1/agent/create', 'POST', 'POST /v1/agent/create', 200, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.create_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000301, g.id, '智能体·查看详情', 'mindcore.agent.get_agent', 1, 'mindcore.agent', 'get_agent', '/v1/agent/detail', 'GET', 'GET /v1/agent/detail', 201, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.get_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/agent/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000302, g.id, '智能体·修改', 'mindcore.agent.update_agent', 1, 'mindcore.agent', 'update_agent', '/v1/agent/update', 'POST', 'POST /v1/agent/update', 202, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.update_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000303, g.id, '智能体·查看列表', 'mindcore.agent.list_agents', 1, 'mindcore.agent', 'list_agents', '/v1/agent/list', 'GET', 'GET /v1/agent/list', 203, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.list_agents')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/agent/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000304, g.id, '智能体·删除', 'mindcore.agent.delete_agent', 1, 'mindcore.agent', 'delete_agent', '/v1/agent/delete', 'POST', 'POST /v1/agent/delete', 204, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.delete_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000305, g.id, '智能体·发布', 'mindcore.agent.publish_agent', 1, 'mindcore.agent', 'publish_agent', '/v1/agent/publish', 'POST', 'POST /v1/agent/publish', 205, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.publish_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/publish');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000306, g.id, '智能体·UnpublishAgent', 'mindcore.agent.unpublish_agent', 1, 'mindcore.agent', 'unpublish_agent', '/v1/agent/unpublish', 'POST', 'POST /v1/agent/unpublish', 206, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.unpublish_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/unpublish');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000307, g.id, '智能体·运行', 'mindcore.agent.run_agent', 1, 'mindcore.agent', 'run_agent', '/v1/agent/run', 'POST', 'POST /v1/agent/run', 207, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.run_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000308, g.id, '智能体·运行', 'mindcore.agent.run_agent_chat', 1, 'mindcore.agent', 'run_agent_chat', '/v1/agent/chat', 'POST', 'POST /v1/agent/chat', 208, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.run_agent_chat')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/agent/chat');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000309, g.id, '智能体·查看详情', 'mindcore.agent.get_agent_run', 1, 'mindcore.agent', 'get_agent_run', '/v1/agent-run/detail', 'GET', 'GET /v1/agent-run/detail', 209, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.get_agent_run')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/agent-run/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000310, g.id, '智能体·查看列表', 'mindcore.agent.list_agent_runs', 1, 'mindcore.agent', 'list_agent_runs', '/v1/agent-run/list', 'GET', 'GET /v1/agent-run/list', 210, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.list_agent_runs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/agent-run/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000311, g.id, '智能体·查看详情', 'mindcore.agent.get_user_recently_edit_agents', 1, 'mindcore.agent', 'get_user_recently_edit_agents', '/v1/agent/recently-edit', 'GET', 'GET /v1/agent/recently-edit', 211, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.agent'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.agent.get_user_recently_edit_agents')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/agent/recently-edit');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000312, g.id, '制品·查看列表', 'mindcore.artifact.list_artifacts', 1, 'mindcore.artifact', 'list_artifacts', '/v1/artifact/list', 'GET', 'GET /v1/artifact/list', 212, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.artifact'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.artifact.list_artifacts')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/artifact/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000313, g.id, '制品·查看列表', 'mindcore.artifact.list_artifact_versions', 1, 'mindcore.artifact', 'list_artifact_versions', '/v1/artifact/versions', 'GET', 'GET /v1/artifact/versions', 213, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.artifact'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.artifact.list_artifact_versions')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/artifact/versions');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000314, g.id, '制品·删除', 'mindcore.artifact.delete_artifact', 1, 'mindcore.artifact', 'delete_artifact', '/v1/artifact/delete', 'POST', 'POST /v1/artifact/delete', 214, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.artifact'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.artifact.delete_artifact')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/artifact/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000315, g.id, '制品·BackfillArtifacts', 'mindcore.artifact.backfill_artifacts', 1, 'mindcore.artifact', 'backfill_artifacts', '/v1/artifact/backfill', 'POST', 'POST /v1/artifact/backfill', 215, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.artifact'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.artifact.backfill_artifacts')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/artifact/backfill');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000316, g.id, '数据库·创建', 'mindcore.database.create_database', 1, 'mindcore.database', 'create_database', '/v1/database/create', 'POST', 'POST /v1/database/create', 216, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.create_database')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000317, g.id, '数据库·查看详情', 'mindcore.database.get_database', 1, 'mindcore.database', 'get_database', '/v1/database/detail', 'GET', 'GET /v1/database/detail', 217, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.get_database')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/database/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000318, g.id, '数据库·修改', 'mindcore.database.update_database', 1, 'mindcore.database', 'update_database', '/v1/database/update', 'POST', 'POST /v1/database/update', 218, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.update_database')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000319, g.id, '数据库·查看列表', 'mindcore.database.list_databases', 1, 'mindcore.database', 'list_databases', '/v1/database/list', 'GET', 'GET /v1/database/list', 219, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.list_databases')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/database/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000320, g.id, '数据库·删除', 'mindcore.database.delete_database', 1, 'mindcore.database', 'delete_database', '/v1/database/delete', 'POST', 'POST /v1/database/delete', 220, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.delete_database')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000321, g.id, '数据库·测试', 'mindcore.database.test_database_connection', 1, 'mindcore.database', 'test_database_connection', '/v1/database/test-connection', 'POST', 'POST /v1/database/test-connection', 221, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.test_database_connection')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/test-connection');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000322, g.id, '数据库·测试', 'mindcore.database.test_database_config', 1, 'mindcore.database', 'test_database_config', '/v1/database/test-config', 'POST', 'POST /v1/database/test-config', 222, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.test_database_config')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/test-config');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000323, g.id, '数据库·查看列表', 'mindcore.database.list_database_records', 1, 'mindcore.database', 'list_database_records', '/v1/database/records', 'GET', 'GET /v1/database/records', 223, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.list_database_records')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/database/records');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000324, g.id, '数据库·修改', 'mindcore.database.update_database_records', 1, 'mindcore.database', 'update_database_records', '/v1/database/update-records', 'POST', 'POST /v1/database/update-records', 224, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.update_database_records')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/update-records');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000325, g.id, '数据库·ResetDatabaseRecords', 'mindcore.database.reset_database_records', 1, 'mindcore.database', 'reset_database_records', '/v1/database/reset', 'POST', 'POST /v1/database/reset', 225, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.reset_database_records')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/reset');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000326, g.id, '数据库·运行', 'mindcore.database.run_database_validation', 1, 'mindcore.database', 'run_database_validation', '/v1/database/runtime-validate', 'POST', 'POST /v1/database/runtime-validate', 226, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.run_database_validation')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/database/runtime-validate');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000327, g.id, '数据库·查看列表', 'mindcore.database.list_databases_by_agent', 1, 'mindcore.database', 'list_databases_by_agent', '/v1/database/list-by-agent', 'GET', 'GET /v1/database/list-by-agent', 227, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.database'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.database.list_databases_by_agent')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/database/list-by-agent');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000328, g.id, '评测·创建', 'mindcore.evaluation.create_evaluation_set', 1, 'mindcore.evaluation', 'create_evaluation_set', '/v1/evaluation/set/create', 'POST', 'POST /v1/evaluation/set/create', 228, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.create_evaluation_set')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/evaluation/set/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000329, g.id, '评测·查看详情', 'mindcore.evaluation.get_evaluation_set', 1, 'mindcore.evaluation', 'get_evaluation_set', '/v1/evaluation/set/detail', 'GET', 'GET /v1/evaluation/set/detail', 229, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.get_evaluation_set')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/evaluation/set/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000330, g.id, '评测·查看列表', 'mindcore.evaluation.list_evaluation_sets', 1, 'mindcore.evaluation', 'list_evaluation_sets', '/v1/evaluation/set/list', 'GET', 'GET /v1/evaluation/set/list', 230, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.list_evaluation_sets')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/evaluation/set/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000331, g.id, '评测·AddEvaluationCase', 'mindcore.evaluation.add_evaluation_case', 1, 'mindcore.evaluation', 'add_evaluation_case', '/v1/evaluation/case/add', 'POST', 'POST /v1/evaluation/case/add', 231, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.add_evaluation_case')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/evaluation/case/add');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000332, g.id, '评测·查看列表', 'mindcore.evaluation.list_evaluation_cases', 1, 'mindcore.evaluation', 'list_evaluation_cases', '/v1/evaluation/case/list', 'GET', 'GET /v1/evaluation/case/list', 232, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.list_evaluation_cases')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/evaluation/case/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000333, g.id, '评测·创建', 'mindcore.evaluation.create_evaluation_run', 1, 'mindcore.evaluation', 'create_evaluation_run', '/v1/evaluation/run/create', 'POST', 'POST /v1/evaluation/run/create', 233, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.create_evaluation_run')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/evaluation/run/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000334, g.id, '评测·查看列表', 'mindcore.evaluation.list_evaluation_runs', 1, 'mindcore.evaluation', 'list_evaluation_runs', '/v1/evaluation/run/list', 'GET', 'GET /v1/evaluation/run/list', 234, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.list_evaluation_runs')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/evaluation/run/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000335, g.id, '评测·运行', 'mindcore.evaluation.run_evaluation_set', 1, 'mindcore.evaluation', 'run_evaluation_set', '/v1/evaluation/set/run', 'POST', 'POST /v1/evaluation/set/run', 235, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.evaluation'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.evaluation.run_evaluation_set')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/evaluation/set/run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000336, g.id, '收藏·SetFavorite', 'mindcore.favorite.set_favorite', 1, 'mindcore.favorite', 'set_favorite', '/v1/favorite/set', 'POST', 'POST /v1/favorite/set', 236, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.favorite'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.favorite.set_favorite')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/favorite/set');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000337, g.id, '收藏·查看列表', 'mindcore.favorite.list_favorites', 1, 'mindcore.favorite', 'list_favorites', '/v1/favorite/list', 'GET', 'GET /v1/favorite/list', 237, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.favorite'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.favorite.list_favorites')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/favorite/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000338, g.id, '收藏·查看详情', 'mindcore.favorite.get_favorite', 1, 'mindcore.favorite', 'get_favorite', '/v1/favorite/detail', 'GET', 'GET /v1/favorite/detail', 238, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.favorite'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.favorite.get_favorite')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/favorite/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000339, g.id, '集成·查看列表', 'mindcore.integration.list_integration_templates', 1, 'mindcore.integration', 'list_integration_templates', '/v1/integration/template/list', 'GET', 'GET /v1/integration/template/list', 239, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.list_integration_templates')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/template/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000340, g.id, '集成·查看详情', 'mindcore.integration.get_integration', 1, 'mindcore.integration', 'get_integration', '/v1/integration/detail', 'GET', 'GET /v1/integration/detail', 240, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.get_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000341, g.id, '集成·查看列表', 'mindcore.integration.list_integrations', 1, 'mindcore.integration', 'list_integrations', '/v1/integration/list', 'GET', 'GET /v1/integration/list', 241, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.list_integrations')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000342, g.id, '集成·创建', 'mindcore.integration.create_integration', 1, 'mindcore.integration', 'create_integration', '/v1/integration/create', 'POST', 'POST /v1/integration/create', 242, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.create_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000343, g.id, '集成·修改', 'mindcore.integration.update_integration', 1, 'mindcore.integration', 'update_integration', '/v1/integration/update', 'POST', 'POST /v1/integration/update', 243, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.update_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000344, g.id, '集成·删除', 'mindcore.integration.delete_integration', 1, 'mindcore.integration', 'delete_integration', '/v1/integration/delete', 'POST', 'POST /v1/integration/delete', 244, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.delete_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000345, g.id, '集成·EnableIntegration', 'mindcore.integration.enable_integration', 1, 'mindcore.integration', 'enable_integration', '/v1/integration/enable', 'POST', 'POST /v1/integration/enable', 245, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.enable_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/enable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000346, g.id, '集成·DisableIntegration', 'mindcore.integration.disable_integration', 1, 'mindcore.integration', 'disable_integration', '/v1/integration/disable', 'POST', 'POST /v1/integration/disable', 246, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.disable_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/disable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000347, g.id, '集成·测试', 'mindcore.integration.test_integration', 1, 'mindcore.integration', 'test_integration', '/v1/integration/test', 'POST', 'POST /v1/integration/test', 247, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.test_integration')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/test');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000348, g.id, '集成·查看列表', 'mindcore.integration.list_integration_capabilities', 1, 'mindcore.integration', 'list_integration_capabilities', '/v1/integration/capability/list', 'GET', 'GET /v1/integration/capability/list', 248, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.list_integration_capabilities')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/capability/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000349, g.id, '集成·查看详情', 'mindcore.integration.get_integration_capability', 1, 'mindcore.integration', 'get_integration_capability', '/v1/integration/capability/detail', 'GET', 'GET /v1/integration/capability/detail', 249, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.get_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/capability/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000350, g.id, '集成·创建', 'mindcore.integration.create_integration_capability', 1, 'mindcore.integration', 'create_integration_capability', '/v1/integration/capability/create', 'POST', 'POST /v1/integration/capability/create', 250, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.create_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000351, g.id, '集成·修改', 'mindcore.integration.update_integration_capability', 1, 'mindcore.integration', 'update_integration_capability', '/v1/integration/capability/update', 'POST', 'POST /v1/integration/capability/update', 251, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.update_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000352, g.id, '集成·删除', 'mindcore.integration.delete_integration_capability', 1, 'mindcore.integration', 'delete_integration_capability', '/v1/integration/capability/delete', 'POST', 'POST /v1/integration/capability/delete', 252, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.delete_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000353, g.id, '集成·EnableIntegrationCapability', 'mindcore.integration.enable_integration_capability', 1, 'mindcore.integration', 'enable_integration_capability', '/v1/integration/capability/enable', 'POST', 'POST /v1/integration/capability/enable', 253, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.enable_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/enable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000354, g.id, '集成·DisableIntegrationCapability', 'mindcore.integration.disable_integration_capability', 1, 'mindcore.integration', 'disable_integration_capability', '/v1/integration/capability/disable', 'POST', 'POST /v1/integration/capability/disable', 254, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.disable_integration_capability')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/disable');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000355, g.id, '集成·DiscoverIntegrationCapabilities', 'mindcore.integration.discover_integration_capabilities', 1, 'mindcore.integration', 'discover_integration_capabilities', '/v1/integration/capability/discover', 'POST', 'POST /v1/integration/capability/discover', 255, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.discover_integration_capabilities')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/integration/capability/discover');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000356, g.id, '集成·查看详情', 'mindcore.integration.get_integration_usage_summary', 1, 'mindcore.integration', 'get_integration_usage_summary', '/v1/integration/usage/summary', 'GET', 'GET /v1/integration/usage/summary', 256, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.get_integration_usage_summary')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/usage/summary');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000357, g.id, '集成·查看详情', 'mindcore.integration.get_integration_usage_trend', 1, 'mindcore.integration', 'get_integration_usage_trend', '/v1/integration/usage/trend', 'GET', 'GET /v1/integration/usage/trend', 257, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.integration'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.integration.get_integration_usage_trend')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/integration/usage/trend');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000358, g.id, '知识库·创建', 'mindcore.knowledge.create_knowledge', 1, 'mindcore.knowledge', 'create_knowledge', '/v1/knowledge/create', 'POST', 'POST /v1/knowledge/create', 258, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.create_knowledge')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000359, g.id, '知识库·查看详情', 'mindcore.knowledge.get_knowledge', 1, 'mindcore.knowledge', 'get_knowledge', '/v1/knowledge/detail', 'GET', 'GET /v1/knowledge/detail', 259, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.get_knowledge')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000360, g.id, '知识库·修改', 'mindcore.knowledge.update_knowledge', 1, 'mindcore.knowledge', 'update_knowledge', '/v1/knowledge/update', 'POST', 'POST /v1/knowledge/update', 260, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.update_knowledge')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000361, g.id, '知识库·查看列表', 'mindcore.knowledge.list_knowledges', 1, 'mindcore.knowledge', 'list_knowledges', '/v1/knowledge/list', 'GET', 'GET /v1/knowledge/list', 261, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.list_knowledges')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000362, g.id, '知识库·删除', 'mindcore.knowledge.delete_knowledge', 1, 'mindcore.knowledge', 'delete_knowledge', '/v1/knowledge/delete', 'POST', 'POST /v1/knowledge/delete', 262, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.delete_knowledge')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000363, g.id, '知识库·创建', 'mindcore.knowledge.create_knowledge_item', 1, 'mindcore.knowledge', 'create_knowledge_item', '/v1/knowledge/item/create', 'POST', 'POST /v1/knowledge/item/create', 263, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.create_knowledge_item')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/item/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000364, g.id, '知识库·查看详情', 'mindcore.knowledge.get_knowledge_item', 1, 'mindcore.knowledge', 'get_knowledge_item', '/v1/knowledge/item/detail', 'GET', 'GET /v1/knowledge/item/detail', 264, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.get_knowledge_item')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/item/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000365, g.id, '知识库·修改', 'mindcore.knowledge.update_knowledge_item', 1, 'mindcore.knowledge', 'update_knowledge_item', '/v1/knowledge/item/update', 'POST', 'POST /v1/knowledge/item/update', 265, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.update_knowledge_item')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/item/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000366, g.id, '知识库·查看列表', 'mindcore.knowledge.list_knowledge_items', 1, 'mindcore.knowledge', 'list_knowledge_items', '/v1/knowledge/item/list', 'GET', 'GET /v1/knowledge/item/list', 266, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.list_knowledge_items')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/item/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000367, g.id, '知识库·删除', 'mindcore.knowledge.delete_knowledge_item', 1, 'mindcore.knowledge', 'delete_knowledge_item', '/v1/knowledge/item/delete', 'POST', 'POST /v1/knowledge/item/delete', 267, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.delete_knowledge_item')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/item/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000368, g.id, '知识库·创建', 'mindcore.knowledge.create_knowledge_chunk', 1, 'mindcore.knowledge', 'create_knowledge_chunk', '/v1/knowledge/chunk/create', 'POST', 'POST /v1/knowledge/chunk/create', 268, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.create_knowledge_chunk')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/chunk/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000369, g.id, '知识库·查看详情', 'mindcore.knowledge.get_knowledge_chunk', 1, 'mindcore.knowledge', 'get_knowledge_chunk', '/v1/knowledge/chunk/detail', 'GET', 'GET /v1/knowledge/chunk/detail', 269, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.get_knowledge_chunk')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/chunk/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000370, g.id, '知识库·修改', 'mindcore.knowledge.update_knowledge_chunk', 1, 'mindcore.knowledge', 'update_knowledge_chunk', '/v1/knowledge/chunk/update', 'POST', 'POST /v1/knowledge/chunk/update', 270, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.update_knowledge_chunk')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/chunk/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000371, g.id, '知识库·查看列表', 'mindcore.knowledge.list_knowledge_chunks', 1, 'mindcore.knowledge', 'list_knowledge_chunks', '/v1/knowledge/chunk/list', 'GET', 'GET /v1/knowledge/chunk/list', 271, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.list_knowledge_chunks')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/knowledge/chunk/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000372, g.id, '知识库·删除', 'mindcore.knowledge.delete_knowledge_chunk', 1, 'mindcore.knowledge', 'delete_knowledge_chunk', '/v1/knowledge/chunk/delete', 'POST', 'POST /v1/knowledge/chunk/delete', 272, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.knowledge'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.knowledge.delete_knowledge_chunk')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/knowledge/chunk/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000373, g.id, '插件·RegisterPluginMeta', 'mindcore.plugin.register_plugin_meta', 1, 'mindcore.plugin', 'register_plugin_meta', '/v1/plugin/register_meta', 'POST', 'POST /v1/plugin/register_meta', 273, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.register_plugin_meta')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/register_meta');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000374, g.id, '插件·RegisterPlugin', 'mindcore.plugin.register_plugin', 1, 'mindcore.plugin', 'register_plugin', '/v1/plugin/register', 'POST', 'POST /v1/plugin/register', 274, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.register_plugin')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/register');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000375, g.id, '插件·查看详情', 'mindcore.plugin.get_plugin_info', 1, 'mindcore.plugin', 'get_plugin_info', '/v1/plugin/info', 'POST', 'POST /v1/plugin/info', 275, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_plugin_info')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/info');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000376, g.id, '插件·查看详情', 'mindcore.plugin.get_plugin', 1, 'mindcore.plugin', 'get_plugin', '/v1/plugin/detail', 'GET', 'GET /v1/plugin/detail', 276, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_plugin')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/plugin/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000377, g.id, '插件·修改', 'mindcore.plugin.update_plugin', 1, 'mindcore.plugin', 'update_plugin', '/v1/plugin/update', 'POST', 'POST /v1/plugin/update', 277, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.update_plugin')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000378, g.id, '插件·查看列表', 'mindcore.plugin.list_plugins', 1, 'mindcore.plugin', 'list_plugins', '/v1/plugin/list', 'GET', 'GET /v1/plugin/list', 278, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.list_plugins')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/plugin/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000379, g.id, '插件·删除', 'mindcore.plugin.delete_plugin', 1, 'mindcore.plugin', 'delete_plugin', '/v1/plugin/delete', 'POST', 'POST /v1/plugin/delete', 279, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.delete_plugin')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000380, g.id, '插件·查看详情', 'mindcore.plugin.get_dev_plugin_list', 1, 'mindcore.plugin', 'get_dev_plugin_list', '/v1/plugin/dev_list', 'POST', 'POST /v1/plugin/dev_list', 280, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_dev_plugin_list')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/dev_list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000381, g.id, '插件·创建', 'mindcore.plugin.create_api', 1, 'mindcore.plugin', 'create_api', '/v1/tool/create', 'POST', 'POST /v1/tool/create', 281, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.create_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000382, g.id, '插件·BatchCreateAPI', 'mindcore.plugin.batch_create_api', 1, 'mindcore.plugin', 'batch_create_api', '/v1/tool/batch_create', 'POST', 'POST /v1/tool/batch_create', 282, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.batch_create_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/batch_create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000383, g.id, '插件·查看详情', 'mindcore.plugin.get_plugin_ap_is', 1, 'mindcore.plugin', 'get_plugin_ap_is', '/v1/tool/list', 'POST', 'POST /v1/tool/list', 283, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_plugin_ap_is')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000384, g.id, '插件·创建', 'mindcore.plugin.create_tool', 1, 'mindcore.plugin', 'create_tool', '/v1/tool/create_simple', 'POST', 'POST /v1/tool/create_simple', 284, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.create_tool')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/create_simple');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000385, g.id, '插件·查看列表', 'mindcore.plugin.list_tools', 1, 'mindcore.plugin', 'list_tools', '/v1/tool/list', 'GET', 'GET /v1/tool/list', 285, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.list_tools')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/tool/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000386, g.id, '插件·查看详情', 'mindcore.plugin.get_tool', 1, 'mindcore.plugin', 'get_tool', '/v1/tool/detail', 'GET', 'GET /v1/tool/detail', 286, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_tool')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/tool/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000387, g.id, '插件·修改', 'mindcore.plugin.update_api', 1, 'mindcore.plugin', 'update_api', '/v1/tool/update', 'POST', 'POST /v1/tool/update', 287, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.update_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000388, g.id, '插件·修改', 'mindcore.plugin.update_tool', 1, 'mindcore.plugin', 'update_tool', '/v1/tool/update_simple', 'POST', 'POST /v1/tool/update_simple', 288, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.update_tool')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/update_simple');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000389, g.id, '插件·删除', 'mindcore.plugin.delete_api', 1, 'mindcore.plugin', 'delete_api', '/v1/tool/delete', 'POST', 'POST /v1/tool/delete', 289, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.delete_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000390, g.id, '插件·删除', 'mindcore.plugin.delete_tool', 1, 'mindcore.plugin', 'delete_tool', '/v1/tool/delete_simple', 'POST', 'POST /v1/tool/delete_simple', 290, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.delete_tool')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/delete_simple');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000391, g.id, '插件·DebugAPI', 'mindcore.plugin.debug_api', 1, 'mindcore.plugin', 'debug_api', '/v1/tool/debug', 'POST', 'POST /v1/tool/debug', 291, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.debug_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/tool/debug');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000392, g.id, '插件·查看详情', 'mindcore.plugin.get_o_auth_schema', 1, 'mindcore.plugin', 'get_o_auth_schema', '/v1/oauth/schema', 'POST', 'POST /v1/oauth/schema', 292, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_o_auth_schema')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/schema');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000393, g.id, '插件·查看详情', 'mindcore.plugin.get_o_auth_status', 1, 'mindcore.plugin', 'get_o_auth_status', '/v1/oauth/status', 'POST', 'POST /v1/oauth/status', 293, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_o_auth_status')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/status');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000394, g.id, '插件·撤销', 'mindcore.plugin.revoke_auth_token', 1, 'mindcore.plugin', 'revoke_auth_token', '/v1/oauth/revoke', 'POST', 'POST /v1/oauth/revoke', 294, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.revoke_auth_token')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/revoke');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000395, g.id, '插件·SavePluginOAuthToken', 'mindcore.plugin.save_plugin_o_auth_token', 1, 'mindcore.plugin', 'save_plugin_o_auth_token', '/v1/oauth/save-token', 'POST', 'POST /v1/oauth/save-token', 295, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.save_plugin_o_auth_token')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/save-token');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000396, g.id, '插件·ExchangePluginOAuthCode', 'mindcore.plugin.exchange_plugin_o_auth_code', 1, 'mindcore.plugin', 'exchange_plugin_o_auth_code', '/v1/oauth/exchange', 'POST', 'POST /v1/oauth/exchange', 296, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.exchange_plugin_o_auth_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/exchange');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000397, g.id, '插件·OauthAuthorizationCode', 'mindcore.plugin.oauth_authorization_code', 1, 'mindcore.plugin', 'oauth_authorization_code', '/v1/oauth/callback', 'GET', 'GET /v1/oauth/callback', 297, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.oauth_authorization_code')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/oauth/callback');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000398, g.id, '插件·查看详情', 'mindcore.plugin.get_plugin_oauth_info', 1, 'mindcore.plugin', 'get_plugin_oauth_info', '/v1/oauth/confirm-info', 'POST', 'POST /v1/oauth/confirm-info', 298, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.get_plugin_oauth_info')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/confirm-info');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000399, g.id, '插件·ConfirmPluginOauth', 'mindcore.plugin.confirm_plugin_oauth', 1, 'mindcore.plugin', 'confirm_plugin_oauth', '/v1/oauth/confirm', 'POST', 'POST /v1/oauth/confirm', 299, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.confirm_plugin_oauth')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/oauth/confirm');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000400, g.id, '插件·Convert2OpenAPI', 'mindcore.plugin.convert2_open_api', 1, 'mindcore.plugin', 'convert2_open_api', '/v1/plugin/convert', 'POST', 'POST /v1/plugin/convert', 300, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.plugin'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.plugin.convert2_open_api')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/plugin/convert');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000401, g.id, '提示词·创建', 'mindcore.prompt_template.create_prompt_template', 1, 'mindcore.prompt_template', 'create_prompt_template', '/v1/prompt-template/create', 'POST', 'POST /v1/prompt-template/create', 301, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.prompt_template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.prompt_template.create_prompt_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/prompt-template/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000402, g.id, '提示词·查看详情', 'mindcore.prompt_template.get_prompt_template', 1, 'mindcore.prompt_template', 'get_prompt_template', '/v1/prompt-template/detail', 'GET', 'GET /v1/prompt-template/detail', 302, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.prompt_template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.prompt_template.get_prompt_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/prompt-template/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000403, g.id, '提示词·修改', 'mindcore.prompt_template.update_prompt_template', 1, 'mindcore.prompt_template', 'update_prompt_template', '/v1/prompt-template/update', 'POST', 'POST /v1/prompt-template/update', 303, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.prompt_template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.prompt_template.update_prompt_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/prompt-template/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000404, g.id, '提示词·查看列表', 'mindcore.prompt_template.list_prompt_templates', 1, 'mindcore.prompt_template', 'list_prompt_templates', '/v1/prompt-template/list', 'GET', 'GET /v1/prompt-template/list', 304, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.prompt_template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.prompt_template.list_prompt_templates')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/prompt-template/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000405, g.id, '提示词·删除', 'mindcore.prompt_template.delete_prompt_template', 1, 'mindcore.prompt_template', 'delete_prompt_template', '/v1/prompt-template/delete', 'POST', 'POST /v1/prompt-template/delete', 305, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.prompt_template'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.prompt_template.delete_prompt_template')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/prompt-template/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000406, g.id, '会话·创建', 'mindcore.session.create_session', 1, 'mindcore.session', 'create_session', '/v1/session/create', 'POST', 'POST /v1/session/create', 306, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.session'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.session.create_session')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/session/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000407, g.id, '会话·查看详情', 'mindcore.session.get_session', 1, 'mindcore.session', 'get_session', '/v1/session/detail', 'GET', 'GET /v1/session/detail', 307, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.session'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.session.get_session')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/session/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000408, g.id, '会话·查看列表', 'mindcore.session.list_sessions', 1, 'mindcore.session', 'list_sessions', '/v1/session/list', 'GET', 'GET /v1/session/list', 308, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.session'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.session.list_sessions')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/session/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000409, g.id, '会话·删除', 'mindcore.session.delete_session', 1, 'mindcore.session', 'delete_session', '/v1/session/delete', 'POST', 'POST /v1/session/delete', 309, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.session'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.session.delete_session')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/session/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000410, g.id, '技能·创建', 'mindcore.skill.create_skill', 1, 'mindcore.skill', 'create_skill', '/v1/skill/create', 'POST', 'POST /v1/skill/create', 310, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.skill'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.skill.create_skill')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/skill/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000411, g.id, '技能·查看详情', 'mindcore.skill.get_skill', 1, 'mindcore.skill', 'get_skill', '/v1/skill/detail', 'GET', 'GET /v1/skill/detail', 311, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.skill'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.skill.get_skill')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/skill/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000412, g.id, '技能·修改', 'mindcore.skill.update_skill', 1, 'mindcore.skill', 'update_skill', '/v1/skill/update', 'POST', 'POST /v1/skill/update', 312, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.skill'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.skill.update_skill')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/skill/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000413, g.id, '技能·查看列表', 'mindcore.skill.list_skills', 1, 'mindcore.skill', 'list_skills', '/v1/skill/list', 'GET', 'GET /v1/skill/list', 313, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.skill'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.skill.list_skills')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/skill/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000414, g.id, '技能·删除', 'mindcore.skill.delete_skill', 1, 'mindcore.skill', 'delete_skill', '/v1/skill/delete', 'POST', 'POST /v1/skill/delete', 314, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.skill'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.skill.delete_skill')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/skill/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000415, g.id, '工作流·创建', 'mindcore.workflow.create_workflow', 1, 'mindcore.workflow', 'create_workflow', '/v1/workflow/create', 'POST', 'POST /v1/workflow/create', 315, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.create_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/create');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000416, g.id, '工作流·查看详情', 'mindcore.workflow.get_workflow', 1, 'mindcore.workflow', 'get_workflow', '/v1/workflow/detail', 'GET', 'GET /v1/workflow/detail', 316, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.get_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000417, g.id, '工作流·SaveWorkflow', 'mindcore.workflow.save_workflow', 1, 'mindcore.workflow', 'save_workflow', '/v1/workflow/save', 'POST', 'POST /v1/workflow/save', 317, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.save_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/save');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000418, g.id, '工作流·修改', 'mindcore.workflow.update_workflow_meta', 1, 'mindcore.workflow', 'update_workflow_meta', '/v1/workflow/update-meta', 'POST', 'POST /v1/workflow/update-meta', 318, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.update_workflow_meta')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/update-meta');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000419, g.id, '工作流·查看列表', 'mindcore.workflow.list_workflows', 1, 'mindcore.workflow', 'list_workflows', '/v1/workflow/list', 'GET', 'GET /v1/workflow/list', 319, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.list_workflows')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000420, g.id, '工作流·删除', 'mindcore.workflow.delete_workflow', 1, 'mindcore.workflow', 'delete_workflow', '/v1/workflow/delete', 'POST', 'POST /v1/workflow/delete', 320, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.delete_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000421, g.id, '工作流·运行', 'mindcore.workflow.run_workflow', 1, 'mindcore.workflow', 'run_workflow', '/v1/workflow/run', 'POST', 'POST /v1/workflow/run', 321, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.run_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000422, g.id, '工作流·运行', 'mindcore.workflow.run_workflow_stream', 1, 'mindcore.workflow', 'run_workflow_stream', '/v1/workflow/run-stream', 'POST', 'POST /v1/workflow/run-stream', 322, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.run_workflow_stream')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/run-stream');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000423, g.id, '工作流·CancelWorkflowRun', 'mindcore.workflow.cancel_workflow_run', 1, 'mindcore.workflow', 'cancel_workflow_run', '/v1/workflow/cancel-run', 'POST', 'POST /v1/workflow/cancel-run', 323, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.cancel_workflow_run')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/cancel-run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000424, g.id, '工作流·PauseWorkflowRun', 'mindcore.workflow.pause_workflow_run', 1, 'mindcore.workflow', 'pause_workflow_run', '/v1/workflow/pause-run', 'POST', 'POST /v1/workflow/pause-run', 324, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.pause_workflow_run')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/pause-run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000425, g.id, '工作流·ResumeWorkflowRun', 'mindcore.workflow.resume_workflow_run', 1, 'mindcore.workflow', 'resume_workflow_run', '/v1/workflow/resume-run', 'POST', 'POST /v1/workflow/resume-run', 325, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.resume_workflow_run')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/resume-run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000426, g.id, '工作流·查看详情', 'mindcore.workflow.get_run_trace', 1, 'mindcore.workflow', 'get_run_trace', '/v1/workflow/run-trace', 'GET', 'GET /v1/workflow/run-trace', 326, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.get_run_trace')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/run-trace');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000427, g.id, '工作流·ValidateWorkflowDefinition', 'mindcore.workflow.validate_workflow_definition', 1, 'mindcore.workflow', 'validate_workflow_definition', '/v1/workflow/validate', 'POST', 'POST /v1/workflow/validate', 327, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.validate_workflow_definition')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/validate');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000428, g.id, '工作流·测试', 'mindcore.workflow.test_run_workflow', 1, 'mindcore.workflow', 'test_run_workflow', '/v1/workflow/test-run', 'POST', 'POST /v1/workflow/test-run', 328, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.test_run_workflow')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflow/test-run');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000429, g.id, '工作流·查看详情', 'mindcore.workflow.get_workflow_detail_info', 1, 'mindcore.workflow', 'get_workflow_detail_info', '/v1/workflows/batch', 'POST', 'POST /v1/workflows/batch', 329, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.get_workflow_detail_info')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/workflows/batch');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000430, g.id, '工作流·查看详情', 'mindcore.workflow.get_workflow_references', 1, 'mindcore.workflow', 'get_workflow_references', '/v1/workflow/references', 'GET', 'GET /v1/workflow/references', 330, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.get_workflow_references')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/references');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000431, g.id, '工作流·QueryWorkflowNodeTypes', 'mindcore.workflow.query_workflow_node_types', 1, 'mindcore.workflow', 'query_workflow_node_types', '/v1/workflow/node-types', 'GET', 'GET /v1/workflow/node-types', 331, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.query_workflow_node_types')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/node-types');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000432, g.id, '工作流·查看列表', 'mindcore.workflow.list_workflow_components', 1, 'mindcore.workflow', 'list_workflow_components', '/v1/workflow/components', 'GET', 'GET /v1/workflow/components', 332, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.list_workflow_components')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/components');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000433, g.id, '工作流·NodePanelSearch', 'mindcore.workflow.node_panel_search', 1, 'mindcore.workflow', 'node_panel_search', '/v1/workflow/node-panel/search', 'GET', 'GET /v1/workflow/node-panel/search', 333, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'mindcore.workflow'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'mindcore.workflow.node_panel_search')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/workflow/node-panel/search');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000241, g.id, '文件·InitiateUpload', 'storage.storage.initiate_upload', 1, 'storage.storage', 'initiate_upload', '/v1/file/initiate-upload', 'POST', 'POST /v1/file/initiate-upload', 141, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.initiate_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/initiate-upload');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000242, g.id, '文件·ConfirmUpload', 'storage.storage.confirm_upload', 1, 'storage.storage', 'confirm_upload', '/v1/file/confirm-upload', 'POST', 'POST /v1/file/confirm-upload', 142, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.confirm_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/confirm-upload');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000243, g.id, '文件·查看详情', 'storage.storage.get_download_url', 1, 'storage.storage', 'get_download_url', '/v1/file/download-url', 'GET', 'GET /v1/file/download-url', 143, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.get_download_url')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/file/download-url');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000244, g.id, '文件·查看列表', 'storage.storage.list_files', 1, 'storage.storage', 'list_files', '/v1/file/list', 'GET', 'GET /v1/file/list', 144, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.list_files')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/file/list');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000245, g.id, '文件·查看详情', 'storage.storage.get_file', 1, 'storage.storage', 'get_file', '/v1/file/detail', 'GET', 'GET /v1/file/detail', 145, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.get_file')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('GET') AND path = '/v1/file/detail');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000246, g.id, '文件·修改', 'storage.storage.update_file', 1, 'storage.storage', 'update_file', '/v1/file/update', 'POST', 'POST /v1/file/update', 146, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.update_file')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/update');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000247, g.id, '文件·删除', 'storage.storage.delete_file', 1, 'storage.storage', 'delete_file', '/v1/file/delete', 'POST', 'POST /v1/file/delete', 147, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.delete_file')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000248, g.id, '文件·BatchDeleteFiles', 'storage.storage.batch_delete_files', 1, 'storage.storage', 'batch_delete_files', '/v1/file/batch-delete', 'POST', 'POST /v1/file/batch-delete', 148, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.batch_delete_files')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/batch-delete');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000249, g.id, '文件·移动', 'storage.storage.move_file', 1, 'storage.storage', 'move_file', '/v1/file/move', 'POST', 'POST /v1/file/move', 149, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.move_file')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/move');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000250, g.id, '文件·BatchGetDownloadUrls', 'storage.storage.batch_get_download_urls', 1, 'storage.storage', 'batch_get_download_urls', '/v1/file/batch-download-urls', 'POST', 'POST /v1/file/batch-download-urls', 150, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.batch_get_download_urls')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/batch-download-urls');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000251, g.id, '文件·创建', 'storage.storage.create_folder', 1, 'storage.storage', 'create_folder', '/v1/file/create-folder', 'POST', 'POST /v1/file/create-folder', 151, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.create_folder')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/create-folder');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000252, g.id, '文件·删除', 'storage.storage.delete_folder', 1, 'storage.storage', 'delete_folder', '/v1/file/delete-folder', 'POST', 'POST /v1/file/delete-folder', 152, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.delete_folder')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/delete-folder');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000253, g.id, '文件·移动', 'storage.storage.move_folder', 1, 'storage.storage', 'move_folder', '/v1/file/move-folder', 'POST', 'POST /v1/file/move-folder', 153, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.move_folder')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/move-folder');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000254, g.id, '文件·InitiateMultipartUpload', 'storage.storage.initiate_multipart_upload', 1, 'storage.storage', 'initiate_multipart_upload', '/v1/file/initiate-multipart-upload', 'POST', 'POST /v1/file/initiate-multipart-upload', 154, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.initiate_multipart_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/initiate-multipart-upload');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000255, g.id, '文件·CompleteMultipartUpload', 'storage.storage.complete_multipart_upload', 1, 'storage.storage', 'complete_multipart_upload', '/v1/file/complete-multipart-upload', 'POST', 'POST /v1/file/complete-multipart-upload', 155, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.complete_multipart_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/complete-multipart-upload');
INSERT INTO permission (id, group_id, name, code, type, resource, action, path, method, description, sort, status, created_at, updated_at)
SELECT 920000000000256, g.id, '文件·AbortMultipartUpload', 'storage.storage.abort_multipart_upload', 1, 'storage.storage', 'abort_multipart_upload', '/v1/file/abort-multipart-upload', 'POST', 'POST /v1/file/abort-multipart-upload', 156, 1, NOW(), NOW()
FROM permission_group g
WHERE g.code = 'storage.storage'
  AND NOT EXISTS (SELECT 1 FROM permission WHERE code = 'storage.storage.abort_multipart_upload')
  AND NOT EXISTS (SELECT 1 FROM permission WHERE upper(method) = upper('POST') AND path = '/v1/file/abort-multipart-upload');

COMMIT;
