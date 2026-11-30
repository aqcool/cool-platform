# 系统配置模块设计

> 本文档描述 Cool-Platform 系统配置模块的设计方案。

## 一、设计目标

- **动态配置**：无需重启服务即可生效，支持运行时配置变更
- **类型安全**：支持多种数据类型，提供类型转换和校验
- **分组管理**：按功能模块分组，便于维护和展示
- **默认值保障**：系统预置默认配置，确保服务可用性
- **缓存加速**：热点配置缓存，减少数据库访问
- **审计追踪**：记录配置变更历史，支持问题追溯

---

## 二、整体架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        HTTP/gRPC API                            │
│  GET /v1/configuration/list        POST /v1/configuration/create     │
│  GET /v1/configuration/detail      POST /v1/configuration/update    │
│  POST /v1/configuration/delete                                     │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Service Layer                               │
│              ConfigurationService                               │
│  - GetConfiguration()     - CreateConfiguration()              │
│  - ListConfigurations()    - UpdateConfiguration()               │
│  - GetByGroup()            - DeleteConfiguration()              │
│  - BatchUpdate()                                                  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Biz Layer                                  │
│               ConfigurationUsecase                             │
│  - GetValue()              - GetInt()                           │
│  - GetBool()               - GetJSON()                          │
│  - GetByGroup()            - UpdateWithCache()                  │
└─────────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Data Layer                                 │
│               ConfigurationRepo                                 │
│  - FindByKey()            - Create()                           │
│  - FindByGroup()           - Update()                           │
│  - List()                  - Delete()                           │
└─────────────────────────────────────────────────────────────────┘
                              │
          ┌───────────────────┴───────────────────┐
          ▼                                       ▼
┌─────────────────────┐               ┌─────────────────────┐
│    MySQL Database   │               │      Redis          │
│  configuration 表   │               │  配置缓存           │
└─────────────────────┘               └─────────────────────┘
```

---

## 三、数据模型

### 3.1 configuration 表

```go
// ent/schema/configuration.go
package schema

type Configuration struct {
    ent.Schema
}

func (Configuration) Fields() []ent.Field {
    return []ent.Field{
        field.Int64("id").
            Unique().
            Immutable().
            Comment("配置ID"),
        
        field.String("group").
            Default("").
            Comment("配置分组"),
        
        field.String("name").
            Comment("参数名称"),
        
        field.String("type").
            Default("string").
            Comment("键值类型:string,int,uint,bool,TIMESTAMP,date,json,array"),
        
        field.String("key").
            Comment("参数键名"),
        
        field.String("config_value").
            Default("").
            Comment("参数键值"),
        
        field.String("default_value").
            Default("").
            Comment("默认值"),
        
        field.Int("sort").
            Default(0).
            Comment("排序"),
        
        field.String("tip").
            Default("").
            Comment("变量描述"),
        
        field.Int("is_default").
            Default(0).
            Comment("是否为系统默认"),
        
        field.Int("status").
            Default(1).
            Comment("状态"),
        
        field.Time("created_at").
            Default(time.Now).
            Immutable().
            Comment("创建时间"),
        
        field.Time("updated_at").
            Default(time.Now).
            UpdateDefault(time.Now).
            Comment("更新时间"),
    }
}

func (Configuration) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("key").Unique(),
        index.Fields("group"),
        index.Fields("status"),
    }
}
```

### 3.2 字段说明

| 字段 | 类型 | 约束 | 默认值 | 说明 |
|------|------|------|--------|------|
| `id` | INT64 | UNIQUE, IMMUTABLE | - | 配置 ID（主键） |
| `group` | VARCHAR(64) | INDEX | `""` | 配置分组标识 |
| `name` | VARCHAR(128) | NOT NULL | - | 参数显示名称 |
| `type` | VARCHAR(32) | NOT NULL | `"string"` | 键值类型 |
| `key` | VARCHAR(128) | UNIQUE, NOT NULL | - | 参数键名（唯一标识） |
| `config_value` | TEXT | - | `""` | 当前配置值 |
| `default_value` | TEXT | - | `""` | 系统默认值 |
| `sort` | INT | - | `0` | 分组内排序权重 |
| `tip` | VARCHAR(512) | - | `""` | 配置说明/提示信息 |
| `is_default` | TINYINT | - | `0` | 是否为系统预置配置 |
| `status` | TINYINT | INDEX | `1` | 状态（0:禁用 1:启用） |
| `created_at` | TIMESTAMP | IMMUTABLE | `NOW()` | 创建时间 |
| `updated_at` | TIMESTAMP | - | `NOW()` | 更新时间 |

### 3.3 支持的数据类型

| 类型 | 存储格式 | Go 类型 | 校验规则 |
|------|----------|---------|----------|
| `string` | 字符串 | `string` | 无 |
| `int` | 整数 | `int64` | `strconv.ParseInt` |
| `uint` | 无符号整数 | `uint64` | `strconv.ParseUint` |
| `bool` | 布尔值 | `bool` | `strconv.ParseBool` |
| `TIMESTAMP` | 时间戳 | `time.Time` | RFC3339 格式 |
| `date` | 日期 | `time.Time` | YYYY-MM-DD 格式 |
| `json` | JSON 对象 | `map[string]any` | `json.Unmarshal` |
| `array` | 数组 | `[]string` | JSON 数组格式 |

---

## 四、配置分组规划

### 4.1 分组结构

```
configuration 表
│
├── system (系统配置)
│   ├── system.name
│   ├── system.logo
│   ├── system.copyright
│   └── system.icp
│
├── auth (认证配置)
│   ├── auth.token.expire
│   ├── auth.refresh.expire
│   ├── auth.login.max_fail
│   ├── auth.login.lock_time
│   └── auth.captcha.enabled
│
├── file (文件配置)
│   ├── file.upload.max_size
│   ├── file.upload.allow_ext
│   └── file.storage.driver
│
├── security (安全配置)
│   ├── security.password.min_length
│   ├── security.password.require_upper
│   ├── security.password.require_lower
│   ├── security.password.require_digit
│   └── security.password.require_special
│
└── email (邮件配置)
    ├── email.smtp.host
    ├── email.smtp.port
    ├── email.smtp.user
    └── email.smtp.from
```

### 4.2 预置配置示例

```go
// 默认配置初始化数据
var defaultConfigurations = []struct {
    Group       string
    Name        string
    Key         string
    Type        string
    DefaultValue string
    Tip         string
    IsDefault   int
}{
    // 系统配置
    {"system", "系统名称", "system.name", "string", "Cool Platform", "系统显示名称", 1},
    {"system", "系统 Logo", "system.logo", "string", "", "系统 Logo URL", 1},
    
    // 认证配置
    {"auth", "Token 有效期", "auth.token.expire", "int", "7200", "Access Token 有效期（秒）", 1},
    {"auth", "刷新 Token 有效期", "auth.refresh.expire", "int", "604800", "Refresh Token 有效期（秒）", 1},
    {"auth", "最大登录失败次数", "auth.login.max_fail", "int", "5", "超过后锁定账号", 1},
    {"auth", "登录锁定时间", "auth.login.lock_time", "int", "1800", "账号锁定时间（秒）", 1},
    {"auth", "启用验证码", "auth.captcha.enabled", "bool", "false", "是否启用验证码", 1},
    
    // 文件配置
    {"file", "最大上传大小", "file.upload.max_size", "int", "10485760", "最大上传大小（字节）", 1},
    {"file", "允许的文件扩展名", "file.upload.allow_ext", "array", `["jpg","png","pdf","doc","docx"]`, "允许上传的文件类型", 1},
    {"file", "存储驱动", "file.storage.driver", "string", "local", "文件存储驱动(local/oss/cos)", 1},
    
    // 安全配置
    {"security", "密码最小长度", "security.password.min_length", "int", "8", "密码最小字符数", 1},
    {"security", "需要大写字母", "security.password.require_upper", "bool", "true", "密码必须包含大写字母", 1},
    {"security", "需要小写字母", "security.password.require_lower", "bool", "true", "密码必须包含小写字母", 1},
    {"security", "需要数字", "security.password.require_digit", "bool", "true", "密码必须包含数字", 1},
    {"security", "需要特殊字符", "security.password.require_special", "bool", "false", "密码必须包含特殊字符", 1},
    
    // 邮件配置
    {"email", "SMTP 服务器", "email.smtp.host", "string", "", "SMTP 服务器地址", 1},
    {"email", "SMTP 端口", "email.smtp.port", "int", "465", "SMTP 端口号", 1},
    {"email", "SMTP 用户名", "email.smtp.user", "string", "", "SMTP 认证用户名", 1},
    {"email", "SMTP 密码", "email.smtp.password", "string", "", "SMTP 认证密码", 1},
    {"email", "发件人地址", "email.smtp.from", "string", "", "发件人邮箱地址", 1},
}
```

---

## 五、API 设计

### 5.1 Proto 定义

```protobuf
// api/core/v1/configuration.proto
syntax = "proto3";

package api.core.v1;

import "google/api/field_behavior.proto";
import "google/api/http.proto";
import "google/protobuf/empty.proto";
import "google/protobuf/timestamp.proto";

option go_package = "github.com/aqcool/cool-platform/api/core/v1;v1";

// 配置服务
service ConfigurationService {
  // 获取单个配置
  rpc GetConfiguration(GetConfigurationRequest) returns (Configuration) {
    option (google.api.http) = {
      get: "/v1/configuration/detail"
    };
  }

  // 获取分组配置
  rpc GetConfigurationByGroup(GetConfigurationByGroupRequest) returns (ConfigurationList) {
    option (google.api.http) = {
      get: "/v1/configuration/by-group"
    };
  }

  // 列表查询（分页）
  rpc ListConfigurations(ListConfigurationsRequest) returns (ConfigurationList) {
    option (google.api.http) = {
      get: "/v1/configuration/list"
    };
  }

  // 创建配置
  rpc CreateConfiguration(CreateConfigurationRequest) returns (Configuration) {
    option (google.api.http) = {
      post: "/v1/configuration/create"
      body: "*"
    };
  }

  // 更新配置
  rpc UpdateConfiguration(UpdateConfigurationRequest) returns (Configuration) {
    option (google.api.http) = {
      post: "/v1/configuration/update"
      body: "*"
    };
  }

  // 删除配置
  rpc DeleteConfiguration(DeleteConfigurationRequest) returns (google.protobuf.Empty) {
    option (google.api.http) = {
      post: "/v1/configuration/delete"
      body: "*"
    };
  }

  // 批量更新配置
  rpc BatchUpdateConfigurations(BatchUpdateConfigurationsRequest) returns (ConfigurationList) {
    option (google.api.http) = {
      post: "/v1/configuration/batch-update"
      body: "*"
    };
  }

  // 获取配置值（简化接口）
  rpc GetConfigurationValue(GetConfigurationValueRequest) returns (GetConfigurationValueResponse) {
    option (google.api.http) = {
      get: "/v1/configuration/value"
    };
  }
}

// 配置实体
message Configuration {
  int64 id = 1;
  string group = 2;
  string name = 3;
  string type = 4;
  string key = 5;
  string config_value = 6;
  string default_value = 7;
  int32 sort = 8;
  string tip = 9;
  bool is_default = 10;
  int32 status = 11;
  google.protobuf.Timestamp created_at = 12;
  google.protobuf.Timestamp updated_at = 13;
}

// 配置列表
message ConfigurationList {
  repeated Configuration items = 1;
  int32 total = 2;
}

// 获取单个配置请求
message GetConfigurationRequest {
  string key = 1 [(google.api.field_behavior) = REQUIRED];
}

// 获取分组配置请求
message GetConfigurationByGroupRequest {
  string group = 1 [(google.api.field_behavior) = REQUIRED];
}

// 列表查询请求
message ListConfigurationsRequest {
  string group = 1;
  string key = 2;
  string name = 3;
  int32 status = 4;
  int32 page_size = 5;
  int32 page = 6;
}

// 创建配置请求
message CreateConfigurationRequest {
  string group = 1;
  string name = 2 [(google.api.field_behavior) = REQUIRED];
  string type = 3;
  string key = 4 [(google.api.field_behavior) = REQUIRED];
  string config_value = 5;
  string default_value = 6;
  int32 sort = 7;
  string tip = 8;
  int32 status = 9;
}

// 更新配置请求
message UpdateConfigurationRequest {
  string key = 1 [(google.api.field_behavior) = REQUIRED];
  string name = 2;
  string config_value = 3;
  string default_value = 4;
  string tip = 5;
  int32 sort = 6;
  int32 status = 7;
}

// 删除配置请求
message DeleteConfigurationRequest {
  string key = 1 [(google.api.field_behavior) = REQUIRED];
}

// 批量更新请求
message BatchUpdateConfigurationsRequest {
  repeated UpdateConfigurationRequest items = 1;
}

// 获取配置值请求
message GetConfigurationValueRequest {
  string key = 1 [(google.api.field_behavior) = REQUIRED];
  string default = 2;
}

// 获取配置值响应
message GetConfigurationValueResponse {
  string value = 1;
  string type = 2;
}
```

### 5.2 HTTP 接口映射

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/v1/configuration/list` | 列表查询 |
| GET | `/v1/configuration/detail` | 获取单个配置 |
| GET | `/v1/configuration/value` | 获取配置值 |
| GET | `/v1/configuration/by-group` | 获取分组配置 |
| POST | `/v1/configuration/create` | 创建配置 |
| POST | `/v1/configuration/update` | 更新配置 |
| POST | `/v1/configuration/batch-update` | 批量更新 |
| POST | `/v1/configuration/delete` | 删除配置 |

---

## 六、核心代码实现

### 6.1 领域模型

```go
// internal/biz/configuration.go
package biz

import (
    "context"
    "encoding/json"
    "errors"
    "strconv"
    "time"
    
    "github.com/go-kratos/kratos/v2/log"
)

var (
    ErrConfigNotFound = errors.New("configuration not found")
    ErrConfigInvalid  = errors.New("invalid configuration value")
)

// Configuration 系统配置领域模型
type Configuration struct {
    ID           int64     `json:"id"`
    Group        string    `json:"group"`
    Name         string    `json:"name"`
    Type         string    `json:"type"`
    Key          string    `json:"key"`
    ConfigValue  string    `json:"config_value"`
    DefaultValue string    `json:"default_value"`
    Sort         int       `json:"sort"`
    Tip          string    `json:"tip"`
    IsDefault    bool      `json:"is_default"`
    Status       int       `json:"status"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

// ConfigurationFilter 查询过滤器
type ConfigurationFilter struct {
    Group  string
    Key    string
    Name   string
    Status *int
}

// ConfigurationRepo 配置仓库接口
type ConfigurationRepo interface {
    FindByKey(ctx context.Context, key string) (*Configuration, error)
    FindByGroup(ctx context.Context, group string) ([]*Configuration, error)
    List(ctx context.Context, filter *ConfigurationFilter, offset, limit int) ([]*Configuration, int64, error)
    Create(ctx context.Context, config *Configuration) error
    Update(ctx context.Context, config *Configuration) error
    Delete(ctx context.Context, id int64) error
}

// ConfigurationUsecase 配置业务逻辑
type ConfigurationUsecase struct {
    repo  ConfigurationRepo
    cache Cache
    log   *log.Helper
}

type Cache interface {
    Get(ctx context.Context, key string) (interface{}, bool)
    Set(ctx context.Context, key string, val interface{}, expiration time.Duration) error
    Delete(ctx context.Context, key string) error
}

func NewConfigurationUsecase(repo ConfigurationRepo, cache Cache, logger log.Logger) *ConfigurationUsecase {
    return &ConfigurationUsecase{
        repo:  repo,
        cache: cache,
        log:   log.NewHelper(logger),
    }
}
```

### 6.2 配置值获取（带缓存）

```go
// 获取配置值（带缓存）
func (uc *ConfigurationUsecase) GetValue(ctx context.Context, key string) (string, error) {
    cacheKey := "config:" + key
    
    // 1. 尝试从缓存获取
    if val, ok := uc.cache.Get(ctx, cacheKey); ok {
        return val.(string), nil
    }
    
    // 2. 从数据库查询
    config, err := uc.repo.FindByKey(ctx, key)
    if err != nil {
        return "", err
    }
    
    // 3. 返回配置值或默认值
    value := config.ConfigValue
    if value == "" {
        value = config.DefaultValue
    }
    
    // 4. 写入缓存（5分钟过期）
    uc.cache.Set(ctx, cacheKey, value, 5*time.Minute)
    
    return value, nil
}

// 获取整数配置
func (uc *ConfigurationUsecase) GetInt(ctx context.Context, key string) (int64, error) {
    val, err := uc.GetValue(ctx, key)
    if err != nil {
        return 0, err
    }
    return strconv.ParseInt(val, 10, 64)
}

// 获取布尔配置
func (uc *ConfigurationUsecase) GetBool(ctx context.Context, key string) (bool, error) {
    val, err := uc.GetValue(ctx, key)
    if err != nil {
        return false, err
    }
    return strconv.ParseBool(val)
}

// 获取 JSON 配置
func (uc *ConfigurationUsecase) GetJSON(ctx context.Context, key string) (map[string]any, error) {
    val, err := uc.GetValue(ctx, key)
    if err != nil {
        return nil, err
    }
    
    var result map[string]any
    if err := json.Unmarshal([]byte(val), &result); err != nil {
        return nil, ErrConfigInvalid
    }
    return result, nil
}

// 获取数组配置
func (uc *ConfigurationUsecase) GetArray(ctx context.Context, key string) ([]string, error) {
    val, err := uc.GetValue(ctx, key)
    if err != nil {
        return nil, err
    }
    
    var result []string
    if err := json.Unmarshal([]byte(val), &result); err != nil {
        return nil, ErrConfigInvalid
    }
    return result, nil
}
```

### 6.3 配置管理

```go
// 获取分组配置
func (uc *ConfigurationUsecase) GetByGroup(ctx context.Context, group string) (map[string]string, error) {
    configs, err := uc.repo.FindByGroup(ctx, group)
    if err != nil {
        return nil, err
    }
    
    result := make(map[string]string)
    for _, c := range configs {
        value := c.ConfigValue
        if value == "" {
            value = c.DefaultValue
        }
        result[c.Key] = value
    }
    
    return result, nil
}

// 更新配置（清除缓存）
func (uc *ConfigurationUsecase) Update(ctx context.Context, key, value string) error {
    config, err := uc.repo.FindByKey(ctx, key)
    if err != nil {
        return err
    }
    
    // 校验类型
    if err := uc.validateValue(config.Type, value); err != nil {
        return err
    }
    
    config.ConfigValue = value
    if err := uc.repo.Update(ctx, config); err != nil {
        return err
    }
    
    // 清除缓存
    uc.cache.Delete(ctx, "config:"+key)
    
    uc.log.Infof("configuration updated: key=%s, value=%s", key, value)
    return nil
}

// 校验配置值
func (uc *ConfigurationUsecase) validateValue(configType, value string) error {
    switch configType {
    case "int":
        _, err := strconv.ParseInt(value, 10, 64)
        return err
    case "uint":
        _, err := strconv.ParseUint(value, 10, 64)
        return err
    case "bool":
        _, err := strconv.ParseBool(value)
        return err
    case "json":
        var m map[string]any
        return json.Unmarshal([]byte(value), &m)
    case "array":
        var a []string
        return json.Unmarshal([]byte(value), &a)
    default:
        return nil
    }
}
```

### 6.4 Data 层实现

```go
// internal/data/configuration.go
package data

import (
    "context"
    
    "github.com/aqcool/cool-platform/app/core/internal/biz"
    "github.com/aqcool/cool-platform/app/core/internal/data/ent"
    "github.com/aqcool/cool-platform/app/core/internal/data/ent/configuration"
)

type configurationRepo struct {
    data *Data
}

func NewConfigurationRepo(data *Data) biz.ConfigurationRepo {
    return &configurationRepo{data: data}
}

func (r *configurationRepo) FindByKey(ctx context.Context, key string) (*biz.Configuration, error) {
    config, err := r.data.db.Configuration.Query().
        Where(configuration.Key(key)).
        Only(ctx)
    if err != nil {
        if ent.IsNotFound(err) {
            return nil, biz.ErrConfigNotFound
        }
        return nil, err
    }
    return convertConfiguration(config), nil
}

func (r *configurationRepo) FindByGroup(ctx context.Context, group string) ([]*biz.Configuration, error) {
    configs, err := r.data.db.Configuration.Query().
        Where(configuration.Group(group)).
        Order(ent.Asc(configuration.FieldSort)).
        All(ctx)
    if err != nil {
        return nil, err
    }
    
    result := make([]*biz.Configuration, len(configs))
    for i, c := range configs {
        result[i] = convertConfiguration(c)
    }
    return result, nil
}

func (r *configurationRepo) List(ctx context.Context, filter *biz.ConfigurationFilter, offset, limit int) ([]*biz.Configuration, int64, error) {
    query := r.data.db.Configuration.Query()
    
    if filter != nil {
        if filter.Group != "" {
            query = query.Where(configuration.Group(filter.Group))
        }
        if filter.Key != "" {
            query = query.Where(configuration.KeyContains(filter.Key))
        }
        if filter.Name != "" {
            query = query.Where(configuration.NameContains(filter.Name))
        }
        if filter.Status != nil {
            query = query.Where(configuration.Status(*filter.Status))
        }
    }
    
    total, err := query.Count(ctx)
    if err != nil {
        return nil, 0, err
    }
    
    configs, err := query.
        Order(ent.Desc(configuration.FieldUpdatedAt)).
        Offset(offset).
        Limit(limit).
        All(ctx)
    if err != nil {
        return nil, 0, err
    }
    
    result := make([]*biz.Configuration, len(configs))
    for i, c := range configs {
        result[i] = convertConfiguration(c)
    }
    return result, int64(total), nil
}

func (r *configurationRepo) Create(ctx context.Context, config *biz.Configuration) error {
    _, err := r.data.db.Configuration.Create().
        SetGroup(config.Group).
        SetName(config.Name).
        SetType(config.Type).
        SetKey(config.Key).
        SetConfigValue(config.ConfigValue).
        SetDefaultValue(config.DefaultValue).
        SetSort(config.Sort).
        SetTip(config.Tip).
        SetIsDefault(config.IsDefault).
        SetStatus(config.Status).
        Save(ctx)
    return err
}

func (r *configurationRepo) Update(ctx context.Context, config *biz.Configuration) error {
    _, err := r.data.db.Configuration.Update().
        Where(configuration.ID(config.ID)).
        SetName(config.Name).
        SetConfigValue(config.ConfigValue).
        SetDefaultValue(config.DefaultValue).
        SetSort(config.Sort).
        SetTip(config.Tip).
        SetStatus(config.Status).
        Save(ctx)
    return err
}

func (r *configurationRepo) Delete(ctx context.Context, id int64) error {
    return r.data.db.Configuration.DeleteOneID(id).Exec(ctx)
}

func convertConfiguration(c *ent.Configuration) *biz.Configuration {
    return &biz.Configuration{
        ID:           c.ID,
        Group:        c.Group,
        Name:         c.Name,
        Type:         c.Type,
        Key:          c.Key,
        ConfigValue:  c.ConfigValue,
        DefaultValue: c.DefaultValue,
        Sort:         c.Sort,
        Tip:          c.Tip,
        IsDefault:    c.IsDefault == 1,
        Status:       c.Status,
        CreatedAt:    c.CreatedAt,
        UpdatedAt:    c.UpdatedAt,
    }
}
```

---

## 七、缓存策略

### 7.1 缓存设计

```
┌─────────────────────────────────────────────────────────────┐
│                      Redis Cache                            │
├─────────────────────────────────────────────────────────────┤
│  Key: config:{key}                                          │
│  Value: 配置值                                              │
│  TTL: 5 分钟                                                │
│                                                             │
│  热点配置可适当延长 TTL                                     │
│  配置更新时主动清除缓存                                     │
└─────────────────────────────────────────────────────────────┘
```

### 7.2 缓存失效场景

| 场景 | 处理方式 |
|------|----------|
| 配置更新 | 主动清除 `config:{key}` |
| 配置删除 | 主动清除 `config:{key}` |
| 批量更新 | 批量清除相关缓存 |
| 缓存过期 | 自然过期，自动回源 |

---

## 八、安全考虑

### 8.1 敏感配置处理

```go
// 敏感配置键名（不返回实际值）
var sensitiveKeys = []string{
    "email.smtp.password",
    "auth.jwt.secret",
    "database.password",
    "oss.secret_key",
}

// 脱敏处理
func maskSensitiveValue(key, value string) string {
    for _, sk := range sensitiveKeys {
        if key == sk && value != "" {
            return "******"
        }
    }
    return value
}
```

### 8.2 访问控制

- 读取配置：需登录认证
- 创建/更新配置：需管理员角色
- 删除配置：需管理员角色，且 `is_default=1` 的配置不可删除

---

## 九、初始化脚本

```go
// internal/data/init_configuration.go
package data

import (
    "context"
    
    "github.com/aqcool/cool-platform/app/core/internal/data/ent"
    "github.com/aqcool/cool-platform/app/core/internal/data/ent/configuration"
)

func (d *Data) InitDefaultConfigurations(ctx context.Context) error {
    defaults := []struct {
        Group, Name, Key, Type, DefaultValue, Tip string
        IsDefault, Status, Sort                   int
    }{
        {"system", "系统名称", "system.name", "string", "Cool Platform", "系统显示名称", 1, 1, 1},
        {"system", "系统 Logo", "system.logo", "string", "", "系统 Logo URL", 1, 1, 2},
        {"auth", "Token 有效期", "auth.token.expire", "int", "7200", "Access Token 有效期（秒）", 1, 1, 1},
        {"auth", "刷新 Token 有效期", "auth.refresh.expire", "int", "604800", "Refresh Token 有效期（秒）", 1, 1, 2},
        {"auth", "最大登录失败次数", "auth.login.max_fail", "int", "5", "超过后锁定账号", 1, 1, 3},
        {"file", "最大上传大小", "file.upload.max_size", "int", "10485760", "最大上传大小（字节）", 1, 1, 1},
        {"file", "存储驱动", "file.storage.driver", "string", "local", "文件存储驱动", 1, 1, 2},
        {"security", "密码最小长度", "security.password.min_length", "int", "8", "密码最小字符数", 1, 1, 1},
    }
    
    for _, def := range defaults {
        // 检查是否已存在
        exists, _ := d.db.Configuration.Query().
            Where(configuration.Key(def.Key)).
            Exist(ctx)
        
        if !exists {
            d.db.Configuration.Create().
                SetGroup(def.Group).
                SetName(def.Name).
                SetKey(def.Key).
                SetType(def.Type).
                SetDefaultValue(def.DefaultValue).
                SetConfigValue(def.DefaultValue).
                SetTip(def.Tip).
                SetIsDefault(def.IsDefault).
                SetStatus(def.Status).
                SetSort(def.Sort).
                Save(ctx)
        }
    }
    
    return nil
}
```

---

## 十、相关文档

- [Core 模块概述](../modules/core/README.md)
- [系统配置模块文档](../modules/core/config.md)
- [认证模块设计](./auth-design.md)
- [OpenFGA 权限设计](./openfga-design.md)
---

**更新时间**: 2026-05-17 03:32:31
