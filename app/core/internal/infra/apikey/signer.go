package apikey

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// SignatureValidity 签名有效期（5分钟）
	SignatureValidity = 5 * time.Minute
	
	// SignatureVersion 签名版本
	SignatureVersion = "v1"
)

// Signer HMAC 签名器
type Signer struct{}

// NewSigner 创建签名器
func NewSigner() *Signer {
	return &Signer{}
}

// GenerateSignature 生成 HMAC-SHA256 签名
// signature = v1:{timestamp}:{hex(hmac_sha256(secret, message))}
// message = {method}\n{path}\n{timestamp}\n{body_hash}
func (s *Signer) GenerateSignature(secret, method, path, bodyHash string, timestamp int64) string {
	message := s.buildMessage(method, path, timestamp, bodyHash)
	
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	signatureBytes := h.Sum(nil)
	
	signature := fmt.Sprintf("%s:%d:%s", SignatureVersion, timestamp, hex.EncodeToString(signatureBytes))
	return signature
}

// VerifySignature 验证签名
func (s *Signer) VerifySignature(secret, method, path, bodyHash, signature string) error {
	parts := strings.Split(signature, ":")
	if len(parts) != 3 {
		return ErrInvalidSignature
	}
	
	// 验证版本
	if parts[0] != SignatureVersion {
		return ErrInvalidSignature
	}
	
	// 解析时间戳
	timestamp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return ErrInvalidSignature
	}
	
	// 验证时间戳是否过期
	if s.isTimestampExpired(timestamp) {
		return ErrSignatureExpired
	}
	
	// 重新生成签名并比较
	expectedSignature := s.GenerateSignature(secret, method, path, bodyHash, timestamp)
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return ErrInvalidSignature
	}
	
	return nil
}

// buildMessage 构建签名消息
func (s *Signer) buildMessage(method, path string, timestamp int64, bodyHash string) string {
	return fmt.Sprintf("%s\n%s\n%d\n%s", method, path, timestamp, bodyHash)
}

// isTimestampExpired 检查时间戳是否过期
func (s *Signer) isTimestampExpired(timestamp int64) bool {
	now := time.Now().Unix()
	return now - timestamp > int64(SignatureValidity.Seconds())
}

// GenerateBodyHash 生成请求体哈希（SHA256）
func (s *Signer) GenerateBodyHash(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	
	h := sha256.New()
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// ParseSignatureTimestamp 从签名中解析时间戳
func (s *Signer) ParseSignatureTimestamp(signature string) (int64, error) {
	parts := strings.Split(signature, ":")
	if len(parts) != 3 {
		return 0, ErrInvalidSignature
	}
	
	timestamp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, ErrInvalidSignature
	}
	
	return timestamp, nil
}

// EncodeBase64 Base64 URL 安全编码
func (s *Signer) EncodeBase64(data []byte) string {
	return base64.URLEncoding.EncodeToString(data)
}

// DecodeBase64 Base64 URL 安全解码
func (s *Signer) DecodeBase64(data string) ([]byte, error) {
	return base64.URLEncoding.DecodeString(data)
}