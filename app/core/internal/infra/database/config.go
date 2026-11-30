package database

import (
	"fmt"
	"time"
)

// TenantDBConfig 租户独立数据库配置
type TenantDBConfig struct {
	// Driver 数据库驱动 (mysql, postgres)
	Driver string
	// Host 数据库主机地址
	Host string
	// Port 数据库端口
	Port int
	// Database 数据库名称
	Database string
	// User 数据库用户名
	User string
	// Password 数据库密码
	Password string
	// SSLMode SSL 模式 (disable, require, verify-ca, verify-full)
	SSLMode string
	// Pool 连接池配置
	Pool PoolConfig
}

// PoolConfig 连接池配置
type PoolConfig struct {
	// MaxOpenConns 最大打开连接数
	MaxOpenConns int
	// MaxIdleConns 最大空闲连接数
	MaxIdleConns int
	// ConnMaxLifetime 连接最大生命周期
	ConnMaxLifetime time.Duration
	// ConnMaxIdleTime 连接最大空闲时间
	ConnMaxIdleTime time.Duration
}

// DefaultPoolConfig 默认连接池配置
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpenConns:    50,
		MaxIdleConns:    10,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 10 * time.Minute,
	}
}

// DSN 生成数据源连接字符串
func (c *TenantDBConfig) DSN() string {
	switch c.Driver {
	case "mysql":
		return c.mysqlDSN()
	case "postgres":
		return c.postgresDSN()
	default:
		return c.mysqlDSN()
	}
}

// mysqlDSN 生成 MySQL DSN
func (c *TenantDBConfig) mysqlDSN() string {
	// 格式: user:password@tcp(host:port)/database?charset=utf8mb4&parseTime=True&loc=Local
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Database)
	if c.SSLMode != "" && c.SSLMode != "disable" {
		dsn += "&tls=" + c.SSLMode
	}
	return dsn
}

// postgresDSN 生成 PostgreSQL DSN
func (c *TenantDBConfig) postgresDSN() string {
	// 格式: host=host port=port user=user password=password dbname=database sslmode=sslmode
	sslMode := c.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Database, sslMode)
}

// Validate 验证配置
func (c *TenantDBConfig) Validate() error {
	if c.Driver == "" {
		return fmt.Errorf("driver is required")
	}
	if c.Host == "" {
		return fmt.Errorf("host is required")
	}
	if c.Port <= 0 {
		return fmt.Errorf("port must be positive")
	}
	if c.Database == "" {
		return fmt.Errorf("database is required")
	}
	if c.User == "" {
		return fmt.Errorf("user is required")
	}

	// 验证驱动类型
	switch c.Driver {
	case "mysql", "postgres":
		// 支持的驱动
	default:
		return fmt.Errorf("unsupported driver: %s", c.Driver)
	}

	return nil
}

// IsDedicated 是否为独立数据库配置
func (c *TenantDBConfig) IsDedicated() bool {
	return c.Host != "" && c.Database != ""
}

// Clone 克隆配置
func (c *TenantDBConfig) Clone() *TenantDBConfig {
	return &TenantDBConfig{
		Driver:   c.Driver,
		Host:     c.Host,
		Port:     c.Port,
		Database: c.Database,
		User:     c.User,
		Password: c.Password,
		SSLMode:  c.SSLMode,
		Pool:     c.Pool,
	}
}