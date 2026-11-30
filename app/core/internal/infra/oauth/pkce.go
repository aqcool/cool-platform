package oauth

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

const (
	// PKCE Code Challenge 方法
	CodeChallengeMethodPlain = "plain"
	CodeChallengeMethodS256  = "S256"

	// Code Verifier 长度限制
	MinCodeVerifierLength = 43
	MaxCodeVerifierLength = 128
)

// GenerateCodeChallenge 生成 Code Challenge
// method: S256 或 plain
// verifier: code_verifier 字符串
func GenerateCodeChallenge(method, verifier string) (string, error) {
	if !IsValidCodeVerifier(verifier) {
		return "", NewOAuthError(ErrInvalidCodeVerifier, "invalid code_verifier format")
	}

	switch method {
	case CodeChallengeMethodS256:
		// S256: BASE64URL-ENCODE(SHA256(ASCII(code_verifier)))
		hash := sha256.Sum256([]byte(verifier))
		return base64URLEncode(hash[:]), nil
	case CodeChallengeMethodPlain:
		// plain: code_verifier 本身
		return verifier, nil
	default:
		return "", NewOAuthError(ErrInvalidCodeChallenge, "unsupported code_challenge_method")
	}
}

// VerifyCodeVerifier 验证 Code Verifier
func VerifyCodeVerifier(challenge, verifier, method string) error {
	// 验证 code_verifier 格式
	if !IsValidCodeVerifier(verifier) {
		return NewOAuthError(ErrInvalidCodeVerifier, "invalid code_verifier format")
	}

	// 生成期望的 challenge
	expectedChallenge, err := GenerateCodeChallenge(method, verifier)
	if err != nil {
		return err
	}

	// 比较 challenge
	if expectedChallenge != challenge {
		return NewOAuthError(ErrInvalidCodeVerifier, "code_verifier does not match code_challenge")
	}

	return nil
}

// IsValidCodeVerifier 验证 Code Verifier 格式
// 长度: 43-128 字符
// 字符集: [A-Z] / [a-z] / [0-9] / "-" / "." / "_" / "~"
func IsValidCodeVerifier(verifier string) bool {
	length := len(verifier)
	if length < MinCodeVerifierLength || length > MaxCodeVerifierLength {
		return false
	}

	// 检查字符集
	for _, c := range verifier {
		if !isUnreservedChar(c) {
			return false
		}
	}

	return true
}

// IsValidCodeChallenge 验证 Code Challenge 格式
func IsValidCodeChallenge(challenge string) bool {
	length := len(challenge)
	if length < MinCodeVerifierLength || length > MaxCodeVerifierLength {
		return false
	}

	// 检查字符集
	for _, c := range challenge {
		if !isUnreservedChar(c) {
			return false
		}
	}

	return true
}

// IsValidCodeChallengeMethod 验证 Code Challenge 方法
func IsValidCodeChallengeMethod(method string) bool {
	return method == CodeChallengeMethodS256 || method == CodeChallengeMethodPlain
}

// base64URLEncode Base64 URL 安全编码（无填充）
func base64URLEncode(data []byte) string {
	encoded := base64.URLEncoding.EncodeToString(data)
	// 移除填充字符 '='
	return strings.TrimRight(encoded, "=")
}

// isUnreservedChar 检查是否是未保留字符
// RFC 3986: ALPHA / DIGIT / "-" / "." / "_" / "~"
func isUnreservedChar(c rune) bool {
	return (c >= 'A' && c <= 'Z') ||
		(c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~'
}

// DefaultCodeChallengeMethod 返回推荐的 Code Challenge 方法
func DefaultCodeChallengeMethod() string {
	return CodeChallengeMethodS256
}