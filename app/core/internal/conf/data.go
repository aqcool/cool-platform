package conf

import (
	"github.com/aqcool/cool-platform/pkg/config"
)

// Data Data layer configuration
type Data struct {
	Database  *config.Database `json:"database" yaml:"database"`
	Redis     *config.Redis    `json:"redis" yaml:"redis"`
	Openfga   *OpenFGA         `json:"openfga" yaml:"openfga"`
	DbManager *DBManager       `json:"db_manager" yaml:"db_manager"`
	Geoip     *GeoIP           `json:"geoip" yaml:"geoip"`
}

// OpenFGA OpenFGA authorization configuration
type OpenFGA struct {
	ApiUrl  string         `json:"api_url" yaml:"api_url"`
	StoreId string         `json:"store_id" yaml:"store_id"`
	Timeout config.Duration `json:"timeout" yaml:"timeout"`
}

// DBManager Database manager configuration
type DBManager struct {
	CleanupInterval int64 `json:"cleanup_interval" yaml:"cleanup_interval"` // 清理间隔(秒)，默认 300
	IdleTimeout     int64 `json:"idle_timeout" yaml:"idle_timeout"`         // 空闲超时(秒)，默认 1800
}

// GeoIP GeoIP database configuration
type GeoIP struct {
	DbPath string `json:"db_path" yaml:"db_path"` // GeoIP MMDB 数据库文件路径
}
