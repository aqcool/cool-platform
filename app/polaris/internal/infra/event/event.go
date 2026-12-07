package event

import (
	"time"
)

// SessionEvent 会话事件
type SessionEvent struct {
	// 基本信息
	ID        int64     `json:"id"`
	SessionID int64     `json:"session_id" dc:"会话ID"`
	EventType EventType `json:"event_type" dc:"事件类型"`
	UserID    int64     `json:"user_id"    dc:"用户ID"`
	TenantID  int64     `json:"tenant_id"  dc:"租户ID"`
	Identity  string    `json:"identity,omitempty"`
	CreatedAt time.Time `json:"created_at" dc:"创建时间"`

	// 请求信息
	IPAddress         string `json:"ip_address" dc:"IP地址"`
	UserAgent         string `json:"user_agent" dc:"用户代理"`
	DeviceFingerprint string `json:"device_fingerprint" dc:"设备指纹"`

	// 地理位置
	GeoCity      string  `json:"geo_city,omitempty"`
	GeoCountry   string  `json:"geo_country,omitempty"`
	GeoLatitude  float64 `json:"geo_latitude,omitempty"`
	GeoLongitude float64 `json:"geo_longitude,omitempty"`

	// 认证信息
	AuthMethod AuthMethod `json:"auth_method,omitempty"`

	// 风险评估
	RiskScore int       `json:"risk_score,omitempty"`
	RiskLevel RiskLevel `json:"risk_level,omitempty"`
	TraceID   string    `json:"trace_id,omitempty"`

	// 扩展元数据
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// WithIdentity 保存事件发生时的登录身份快照，避免账号改名或删除后无法审计。
func (e *SessionEvent) WithIdentity(identity string) *SessionEvent {
	e.Identity = identity
	return e
}

// NewSessionEvent 创建会话事件
func NewSessionEvent(
	eventType EventType,
	sessionID int64,
	userID int64,
	tenantID int64,
) *SessionEvent {
	return &SessionEvent{
		ID:        0, // 由数据库自动生成
		SessionID: sessionID,
		EventType: eventType,
		UserID:    userID,
		TenantID:  tenantID,
		CreatedAt: time.Now(),
		Metadata:  make(map[string]interface{}),
	}
}

// WithIPAddress 设置 IP 地址
func (e *SessionEvent) WithIPAddress(ip string) *SessionEvent {
	e.IPAddress = ip
	return e
}

// WithUserAgent 设置 User Agent
func (e *SessionEvent) WithUserAgent(ua string) *SessionEvent {
	e.UserAgent = ua
	return e
}

// WithDeviceFingerprint 设置设备指纹
func (e *SessionEvent) WithDeviceFingerprint(fp string) *SessionEvent {
	e.DeviceFingerprint = fp
	return e
}

// WithGeoLocation 设置地理位置
func (e *SessionEvent) WithGeoLocation(city, country string, lat, lng float64) *SessionEvent {
	e.GeoCity = city
	e.GeoCountry = country
	e.GeoLatitude = lat
	e.GeoLongitude = lng
	return e
}

// WithAuthMethod 设置认证方式
func (e *SessionEvent) WithAuthMethod(method AuthMethod) *SessionEvent {
	e.AuthMethod = method
	return e
}

// WithRisk 设置风险评估
func (e *SessionEvent) WithRisk(score int, level RiskLevel) *SessionEvent {
	e.RiskScore = score
	e.RiskLevel = level
	return e
}

// WithTraceID 保存事件发生时的链路 ID。
func (e *SessionEvent) WithTraceID(traceID string) *SessionEvent {
	e.TraceID = traceID
	return e
}

// WithMetadata 设置元数据
func (e *SessionEvent) WithMetadata(key string, value interface{}) *SessionEvent {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
	return e
}

// TokenEvent 令牌事件（用于 Token 生命周期记录）
type TokenEvent struct {
	EventType    EventType  `json:"event_type"`
	JTI          string     `json:"jti"`
	TokenType    string     `json:"token_type"` // access/refresh
	UserID       int64      `json:"user_id"`
	TenantID     int64      `json:"tenant_id"`
	ClientID     string     `json:"client_id,omitempty"`
	SessionID    int64      `json:"session_id,omitempty"`
	ExpiresAt    time.Time  `json:"expires_at"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	RevokeReason string     `json:"revoke_reason,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}
