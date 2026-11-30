package database

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/aqcool/cool-platform/pkg/security"
	"github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

const connectionTimeout = 5 * time.Second

type connectionTester struct{}

// NewConnectionTester creates the infrastructure adapter used to probe an
// external database without leaking driver details into the business layer.
func NewConnectionTester() biz.DatabaseConnectionTester {
	return &connectionTester{}
}

func (*connectionTester) TestConnection(ctx context.Context, database *biz.DatabaseEntity) (*biz.TestConnectionResult, error) {
	driverName, dsn, versionQuery, err := connectionConfig(ctx, database)
	if err != nil {
		return &biz.TestConnectionResult{Success: false, Message: err.Error()}, nil
	}

	startedAt := time.Now()
	connection, err := sql.Open(driverName, dsn)
	if err != nil {
		return &biz.TestConnectionResult{Success: false, Message: "failed to open connection: " + err.Error()}, nil
	}
	defer connection.Close()

	probeCtx, cancel := context.WithTimeout(ctx, connectionTimeout)
	defer cancel()
	if err := connection.PingContext(probeCtx); err != nil {
		return &biz.TestConnectionResult{Success: false, Message: "failed to ping database: " + err.Error()}, nil
	}

	version := ""
	if err := connection.QueryRowContext(probeCtx, versionQuery).Scan(&version); err != nil {
		version = "unknown"
	}
	return &biz.TestConnectionResult{
		Success:   true,
		Message:   "connection successful",
		Version:   version,
		LatencyMs: int(time.Since(startedAt).Milliseconds()),
	}, nil
}

func connectionConfig(ctx context.Context, database *biz.DatabaseEntity) (driverName, dsn, versionQuery string, err error) {
	if database == nil {
		return "", "", "", fmt.Errorf("database config is required")
	}

	host := strings.TrimSpace(database.Host)
	if host == "" {
		return "", "", "", fmt.Errorf("database host is required")
	}
	if strings.ContainsAny(host, "/?#@\\ \t\r\n") {
		return "", "", "", fmt.Errorf("invalid database host")
	}

	port := database.Port
	if port == 0 {
		switch strings.ToLower(strings.TrimSpace(database.Type)) {
		case "mysql":
			port = 3306
		case "postgresql", "postgres":
			port = 5432
		}
	}
	if port < 1 || port > 65535 {
		return "", "", "", fmt.Errorf("invalid database port: %d", database.Port)
	}

	// 校验外部数据库主机边界，阻止通过测试连接探测内网、回环、云元数据及平台自身服务。
	probeURL := "http://" + net.JoinHostPort(host, strconv.Itoa(port))
	if err := security.ValidateOutboundURL(ctx, probeURL, security.DefaultAllowPrivateOutbound()); err != nil {
		return "", "", "", fmt.Errorf("database host blocked by outbound security policy: %w", err)
	}

	dbName := strings.TrimSpace(database.Database)
	if strings.ContainsAny(dbName, "?&#/\x00\r\n") {
		return "", "", "", fmt.Errorf("invalid database name")
	}

	switch strings.ToLower(strings.TrimSpace(database.Type)) {
	case "mysql":
		// 使用驱动原生 Config.FormatDSN 构造连接串，消除 fmt.Sprintf 拼接导致的 DSN 参数注入（如 allowAllFiles=true）。
		cfg := mysql.NewConfig()
		cfg.User = database.Username
		cfg.Passwd = database.Password
		cfg.Net = "tcp"
		cfg.Addr = net.JoinHostPort(host, strconv.Itoa(port))
		cfg.DBName = dbName
		cfg.Timeout = connectionTimeout
		cfg.AllowAllFiles = false
		return "mysql", cfg.FormatDSN(), "SELECT VERSION()", nil
	case "postgresql", "postgres":
		// 使用标准 url.URL 对认证信息和库名做安全编码，避免空格或关键字参数注入。
		u := &url.URL{
			Scheme: "postgres",
			User:   url.UserPassword(database.Username, database.Password),
			Host:   net.JoinHostPort(host, strconv.Itoa(port)),
			Path:   "/" + dbName,
		}
		q := u.Query()
		q.Set("sslmode", "disable")
		q.Set("connect_timeout", strconv.Itoa(int(connectionTimeout/time.Second)))
		u.RawQuery = q.Encode()
		return "postgres", u.String(), "SELECT version()", nil
	default:
		return "", "", "", fmt.Errorf("unsupported database type: %s", database.Type)
	}
}
