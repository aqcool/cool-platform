package utils

import "testing"

// 长度 ≥ 20 且恰好是合法 Base64 的普通密码会被当作密文尝试解密，必须返回错误而不是 panic。
func TestDecryptAESECBRejectsMalformedInput(t *testing.T) {
	key := "0123456789abcdef"
	for _, input := range []string{
		"Abcdefghij1234567890",     // 解码后 15 字节，非分组整数倍
		"MySuperStrongPassword123", // 解码后 18 字节
		"AAAAAAAAAAAAAAAAAAAAAA==", // 16 字节，解密后填充非法
	} {
		if _, err := DecryptAESECB(input, key); err == nil {
			t.Fatalf("input %q: expected error, got nil", input)
		}
	}
}
