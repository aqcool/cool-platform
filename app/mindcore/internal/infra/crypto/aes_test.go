package crypto

import (
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	// 生成 32 字节密钥
	key := []byte("test-32-byte-secret-key-for-test")

	tests := []struct {
		name      string
		plaintext string
	}{
		{
			name:      "simple text",
			plaintext: "hello world",
		},
		{
			name:      "json data",
			plaintext: `{"api_key": "fixture", "org_id": "org-123"}`,
		},
		{
			name:      "empty string",
			plaintext: "",
		},
		{
			name:      "long text",
			plaintext: "this is a very long plaintext that should still work with AES-256-GCM encryption",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 加密
			ciphertext, err := Encrypt(tt.plaintext, key)
			if err != nil {
				t.Fatalf("Encrypt() error = %v", err)
			}

			// 验证密文不为空（空明文也会生成 nonce）
			if ciphertext == "" {
				t.Fatal("Encrypt() returned empty ciphertext")
			}

			// 解密
			decrypted, err := Decrypt(ciphertext, key)
			if err != nil {
				t.Fatalf("Decrypt() error = %v", err)
			}

			// 验证解密后的明文与原始明文相同
			if decrypted != tt.plaintext {
				t.Fatalf("Decrypt() = %v, want %v", decrypted, tt.plaintext)
			}
		})
	}
}

func TestEncryptWithInvalidKey(t *testing.T) {
	tests := []struct {
		name    string
		keySize int
		wantErr error
	}{
		{
			name:    "key too short",
			keySize: 16,
			wantErr: ErrInvalidKeySize,
		},
		{
			name:    "key too long",
			keySize: 64,
			wantErr: ErrInvalidKeySize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := make([]byte, tt.keySize)
			_, err := Encrypt("test", key)
			if err != tt.wantErr {
				t.Fatalf("Encrypt() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDecryptWithInvalidKey(t *testing.T) {
	validKey := []byte("test-32-byte-secret-key-for-test")
	shortKey := []byte("short-key")

	// 先用有效密钥加密
	ciphertext, err := Encrypt("test", validKey)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}

	// 用无效密钥解密
	_, err = Decrypt(ciphertext, shortKey)
	if err != ErrInvalidKeySize {
		t.Fatalf("Decrypt() error = %v, want %v", err, ErrInvalidKeySize)
	}
}

func TestDecryptWithInvalidCiphertext(t *testing.T) {
	key := []byte("test-32-byte-secret-key-for-test")

	tests := []struct {
		name       string
		ciphertext string
		wantErr    error
	}{
		{
			name:       "invalid base64",
			ciphertext: "not-valid-base64!!!",
			wantErr:    ErrInvalidCiphertext,
		},
		{
			name:       "too short ciphertext",
			ciphertext: "YWJj", // "abc" in base64, too short
			wantErr:    ErrInvalidCiphertext,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Decrypt(tt.ciphertext, key)
			if err != tt.wantErr {
				t.Fatalf("Decrypt() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestDecryptWithWrongKey(t *testing.T) {
	key1 := []byte("test-32-byte-secret-key-for-test")
	key2 := make([]byte, 32) // 创建一个 32 字节的数组，内容不同

	// 填充 key2（使用不同的内容）
	for i := 0; i < 32; i++ {
		key2[i] = byte(i + 1)
	}

	// 用 key1 加密
	ciphertext, err := Encrypt("test", key1)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}

	// 用 key2 解密（应该失败，因为密钥不同）
	_, err = Decrypt(ciphertext, key2)
	if err != ErrDecryptionFailed {
		t.Fatalf("Decrypt() error = %v, want %v", err, ErrDecryptionFailed)
	}
}

func TestValidateKey(t *testing.T) {
	tests := []struct {
		name    string
		keySize int
		wantErr error
	}{
		{
			name:    "valid key",
			keySize: 32,
			wantErr: nil,
		},
		{
			name:    "invalid key",
			keySize: 16,
			wantErr: ErrInvalidKeySize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := make([]byte, tt.keySize)
			err := ValidateKey(key)
			if err != tt.wantErr {
				t.Fatalf("ValidateKey() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}