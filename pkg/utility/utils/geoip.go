package utils

import (
	"net"

	"github.com/oschwald/geoip2-golang"
)

// GeoIPService GeoIP服务
type GeoIPService struct {
	db *geoip2.Reader
}

// NewGeoIPService 创建GeoIP服务
func NewGeoIPService(dbPath string) (*GeoIPService, error) {
	db, err := geoip2.Open(dbPath)
	if err != nil {
		return nil, err
	}
	return &GeoIPService{db: db}, nil
}

// Close 关闭数据库
func (s *GeoIPService) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Location 位置信息
type Location struct {
	Country     string
	CountryCode string
	City        string
	Latitude    float64
	Longitude   float64
	Timezone    string
}

// Lookup 查询IP位置
// 支持 Country 和 City 两种 MMDB 数据库格式
func (s *GeoIPService) Lookup(ip string) (*Location, error) {
	if s.db == nil {
		return nil, nil
	}

	ipAddr := net.ParseIP(ip)
	if ipAddr == nil {
		return nil, nil
	}

	// 首先尝试使用 City 方法（适用于 City 数据库）
	record, err := s.db.City(ipAddr)
	if err != nil {
		// 如果失败，尝试使用 Country 方法（适用于 Country 数据库）
		countryRecord, err := s.db.Country(ipAddr)
		if err != nil {
			return nil, err
		}

		location := &Location{
			CountryCode: countryRecord.Country.IsoCode,
		}

		if countryRecord.Country.Names != nil {
			if name, ok := countryRecord.Country.Names["zh-CN"]; ok {
				location.Country = name
			} else if name, ok := countryRecord.Country.Names["en"]; ok {
				location.Country = name
			}
		}

		return location, nil
	}

	// City 数据库：返回完整信息
	location := &Location{
		CountryCode: record.Country.IsoCode,
		Latitude:    record.Location.Latitude,
		Longitude:   record.Location.Longitude,
		Timezone:    record.Location.TimeZone,
	}

	if record.Country.Names != nil {
		if name, ok := record.Country.Names["zh-CN"]; ok {
			location.Country = name
		} else if name, ok := record.Country.Names["en"]; ok {
			location.Country = name
		}
	}

	if record.City.Names != nil {
		if name, ok := record.City.Names["zh-CN"]; ok {
			location.City = name
		} else if name, ok := record.City.Names["en"]; ok {
			location.City = name
		}
	}

	return location, nil
}
