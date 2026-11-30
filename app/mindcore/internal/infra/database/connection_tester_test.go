package database

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/aqcool/cool-platform/app/mindcore/internal/biz"
	"github.com/go-sql-driver/mysql"
)

func TestConnectionConfig_BlocksInternalAndPrivateHosts(t *testing.T) {
	t.Setenv("COOL_ALLOW_PRIVATE_OUTBOUND", "false")

	blockedHosts := []string{
		"127.0.0.1",
		"localhost",
		"10.0.0.5",
		"192.168.1.10",
		"169.254.169.254",
		"postgres",
		"redis",
		"mindcore",
		"host.docker.internal",
		"metadata.google.internal",
	}

	for _, host := range blockedHosts {
		t.Run(host, func(t *testing.T) {
			_, _, _, err := connectionConfig(context.Background(), &biz.DatabaseEntity{
				Type:     "mysql",
				Host:     host,
				Port:     3306,
				Username: "root",
				Password: "secret",
				Database: "appdb",
			})
			if err == nil {
				t.Fatalf("expected host %q to be blocked, got nil error", host)
			}
		})
	}
}

func TestConnectionConfig_PreventsMySQLDSNInjection(t *testing.T) {
	t.Setenv("COOL_ALLOW_PRIVATE_OUTBOUND", "false")

	// Injecting allowAllFiles=true via database name must be rejected.
	_, _, _, err := connectionConfig(context.Background(), &biz.DatabaseEntity{
		Type:     "mysql",
		Host:     "db.example.com",
		Port:     3306,
		Username: "app",
		Password: "secret",
		Database: "appdb?allowAllFiles=true&tls=false",
	})
	if err == nil {
		t.Fatal("expected error for mysql database name containing DSN query parameters")
	}

	// Special characters in password/username must be safely formatted without enabling allowAllFiles.
	driver, dsn, _, err := connectionConfig(context.Background(), &biz.DatabaseEntity{
		Type:     "mysql",
		Host:     "db.example.com",
		Port:     3306,
		Username: "app_user",
		Password: "p@ss/word?allowAllFiles=true&foo=bar",
		Database: "appdb",
	})
	if err != nil {
		t.Fatalf("unexpected error for valid public mysql config: %v", err)
	}
	if driver != "mysql" {
		t.Fatalf("expected driver mysql, got %q", driver)
	}
	parsed, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("generated mysql DSN should parse cleanly: %v (dsn=%q)", err, dsn)
	}
	if parsed.AllowAllFiles {
		t.Fatal("expected AllowAllFiles to remain false")
	}
	if parsed.Passwd != "p@ss/word?allowAllFiles=true&foo=bar" {
		t.Fatalf("password round-trip mismatch: got %q", parsed.Passwd)
	}
	if parsed.DBName != "appdb" {
		t.Fatalf("dbname mismatch: got %q", parsed.DBName)
	}
}

func TestConnectionConfig_PreventsPostgresDSNInjection(t *testing.T) {
	t.Setenv("COOL_ALLOW_PRIVATE_OUTBOUND", "false")

	// Injecting extra parameters via database name must be rejected.
	_, _, _, err := connectionConfig(context.Background(), &biz.DatabaseEntity{
		Type:     "postgresql",
		Host:     "db.example.com",
		Port:     5432,
		Username: "app",
		Password: "secret",
		Database: "appdb?sslmode=require",
	})
	if err == nil {
		t.Fatal("expected error for postgres database name containing query parameters")
	}

	// Spaces/keywords in password must be URL-encoded, never parsed as libpq key=value parameters.
	driver, dsn, _, err := connectionConfig(context.Background(), &biz.DatabaseEntity{
		Type:     "postgres",
		Host:     "db.example.com",
		Port:     5432,
		Username: "pg_user",
		Password: "secret host=127.0.0.1 sslmode=require",
		Database: "appdb",
	})
	if err != nil {
		t.Fatalf("unexpected error for valid public postgres config: %v", err)
	}
	if driver != "postgres" {
		t.Fatalf("expected driver postgres, got %q", driver)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("generated postgres URL should parse cleanly: %v", err)
	}
	if u.Host != "db.example.com:5432" {
		t.Fatalf("unexpected host: %q", u.Host)
	}
	pw, ok := u.User.Password()
	if !ok || pw != "secret host=127.0.0.1 sslmode=require" {
		t.Fatalf("password round-trip mismatch: ok=%v pw=%q", ok, pw)
	}
	if strings.TrimPrefix(u.Path, "/") != "appdb" {
		t.Fatalf("unexpected dbname path: %q", u.Path)
	}
	if u.Query().Get("sslmode") != "disable" || u.Query().Get("connect_timeout") != "5" {
		t.Fatalf("unexpected query params: %q", u.RawQuery)
	}
}
