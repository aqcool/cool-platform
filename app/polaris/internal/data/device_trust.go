package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent/devicetrust"
	"github.com/yitter/idgenerator-go/idgen"
)

// deviceTrustRepo 设备信任仓库实现
// 方法集覆盖两个正交接口：biz.DeviceTrustRepo（风险评估）和 biz.DeviceTrustQuery（设备管理）
type deviceTrustRepo struct {
	data *Data
}

// NewDeviceTrustRepo 设备信任仓库（风险评估用）
func NewDeviceTrustRepo(data *Data) biz.DeviceTrustRepo {
	return &deviceTrustRepo{data: data}
}

// NewDeviceTrustQuery 设备信任查询（设备管理用）
func NewDeviceTrustQuery(data *Data) biz.DeviceTrustQuery {
	return &deviceTrustRepo{data: data}
}

// IsTrustedDevice 检查是否是信任设备
func (r *deviceTrustRepo) IsTrustedDevice(ctx context.Context, userID int64, deviceHash string) (bool, error) {
	// 解析deviceHash为IP和UA
	ip, ua := parseDeviceHash(deviceHash)

	count, err := r.data.db.DeviceTrust.Query().
		Where(
			devicetrust.UserID(userID),
			devicetrust.IPAddress(ip),
			devicetrust.UserAgent(ua),
			devicetrust.ExpiresAtGT(time.Now()),
		).
		Count(ctx)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// GetTrustLevel 获取设备信任等级
func (r *deviceTrustRepo) GetTrustLevel(ctx context.Context, userID int64, deviceHash string) (int, error) {
	ip, ua := parseDeviceHash(deviceHash)

	dt, err := r.data.db.DeviceTrust.Query().
		Where(
			devicetrust.UserID(userID),
			devicetrust.IPAddress(ip),
			devicetrust.UserAgent(ua),
			devicetrust.ExpiresAtGT(time.Now()),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	return dt.TrustLevel, nil
}

// AddTrustedDevice 添加信任设备
func (r *deviceTrustRepo) AddTrustedDevice(ctx context.Context, userID int64, deviceHash, ip, ua string, trustLevel int) error {
	return r.AddTrustedDeviceWithTTL(ctx, userID, deviceHash, ip, ua, trustLevel, 30*24*time.Hour)
}

// AddTrustedDeviceWithTTL 添加信任设备并指定有效期
func (r *deviceTrustRepo) AddTrustedDeviceWithTTL(ctx context.Context, userID int64, deviceHash, ip, ua string, trustLevel int, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	now := time.Now()
	expiresAt := now.Add(ttl)

	// 检查是否已存在
	existing, err := r.data.db.DeviceTrust.Query().
		Where(
			devicetrust.UserID(userID),
			devicetrust.IPAddress(ip),
			devicetrust.UserAgent(ua),
		).
		First(ctx)

	if err == nil {
		// 更新现有设备（若原先仅有默认占位名则顺带补全可读设备名）
		upd := r.data.db.DeviceTrust.UpdateOne(existing).
			SetTrustLevel(trustLevel).
			SetLastUsedAt(now).
			SetExpiresAt(expiresAt)
		if existing.DeviceName == "" || existing.DeviceName == "未知设备" {
			if parsed := biz.FormatDeviceFromUserAgent(ua); parsed != "" {
				upd = upd.SetDeviceName(parsed)
			}
		}
		_, err = upd.Save(ctx)
		return err
	}

	deviceName := biz.FormatDeviceFromUserAgent(ua)
	if deviceName == "" {
		deviceName = "未知设备"
	}

	// 创建新设备
	_, err = r.data.db.DeviceTrust.Create().
		SetID(idgen.NextId()).
		SetUserID(userID).
		SetIPAddress(ip).
		SetUserAgent(ua).
		SetDeviceName(deviceName).
		SetTrustLevel(trustLevel).
		SetLastUsedAt(now).
		SetExpiresAt(expiresAt).
		Save(ctx)

	return err
}

// ListTrustedDevices 获取用户的信任设备列表
func (r *deviceTrustRepo) ListTrustedDevices(ctx context.Context, userID int64) ([]*ent.DeviceTrust, error) {
	return r.data.db.DeviceTrust.Query().
		Where(
			devicetrust.UserID(userID),
			devicetrust.ExpiresAtGT(time.Now()),
		).
		Order(ent.Desc(devicetrust.FieldLastUsedAt)).
		All(ctx)
}

// RemoveTrustedDevice 移除信任设备
func (r *deviceTrustRepo) RemoveTrustedDevice(ctx context.Context, userID, deviceID int64) error {
	_, err := r.data.db.DeviceTrust.Delete().
		Where(
			devicetrust.ID(deviceID),
			devicetrust.UserID(userID),
		).
		Exec(ctx)
	return err
}

// CleanExpiredDevices 清理过期设备
func (r *deviceTrustRepo) CleanExpiredDevices(ctx context.Context) (int, error) {
	return r.data.db.DeviceTrust.Delete().
		Where(devicetrust.ExpiresAtLT(time.Now())).
		Exec(ctx)
}

// parseDeviceHash 解析设备哈希为IP和UA
func parseDeviceHash(deviceHash string) (string, string) {
	// deviceHash格式为 "ip:ua"
	parts := strings.SplitN(deviceHash, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return deviceHash, ""
}
