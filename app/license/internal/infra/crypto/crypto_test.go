package crypto

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestMasterKeyAndPrivateKeyRoundTrip(t *testing.T) {
	masterKey, err := ParseMasterKey("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("parse raw master key: %v", err)
	}

	pubHex, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatalf("generate key pair: %v", err)
	}

	enc, err := EncryptBytes(masterKey, priv)
	if err != nil {
		t.Fatalf("encrypt private key: %v", err)
	}
	dec, err := DecryptBytes(masterKey, enc)
	if err != nil {
		t.Fatalf("decrypt private key: %v", err)
	}
	if !bytes.Equal(priv, dec) {
		t.Fatalf("decrypted private key mismatch")
	}

	parsedPriv, parsedPub, err := ParseEd25519PrivateKey(hex.EncodeToString(priv.Seed()))
	if err != nil {
		t.Fatalf("parse seed hex: %v", err)
	}
	if parsedPub != pubHex {
		t.Fatalf("public key mismatch: got %s want %s", parsedPub, pubHex)
	}
	if !bytes.Equal(parsedPriv, priv) {
		t.Fatalf("parsed private key mismatch")
	}
}

func TestSignAndVerifyOfflineLicense_BothAlgorithms(t *testing.T) {
	pubHex, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatalf("generate key pair: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(365 * 24 * time.Hour)
	payload := OfflineLicensePayload{
		Meta: OfflineLicenseMeta{
			Issued: now,
			Expiry: &exp,
		},
		Data: OfflineLicenseData{
			ID:   "1001",
			Type: "licenses",
			Attributes: OfflineLicenseAttributes{
				Name:        "星河科技年度授权",
				Key:         "COOL-9F8A-4D2E-7C1B",
				Expiry:      &exp,
				MaxMachines: 3,
				MaxUses:     1000,
				Fingerprint: "a8:3b:76:11:9e:02",
				Features:    []string{"export", "ai"},
				Metadata:    map[string]any{"orderNo": "ORD-2026-001"},
				Created:     now,
				Updated:     now,
			},
		},
	}

	for _, tc := range []struct {
		name      string
		alg       string
		wantAlg   string
		secret    string
		badSecret string
	}{
		{
			name:    "base64+ed25519",
			alg:     AlgBase64Ed25519,
			wantAlg: AlgBase64Ed25519,
		},
		{
			name:      "aes-256-gcm+ed25519",
			alg:       AlgAES256GCMEd25519,
			wantAlg:   AlgAES256GCMEd25519,
			secret:    payload.Data.Attributes.Key,
			badSecret: "WRONG-KEY",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cert, gotAlg, err := SignOfflineLicenseFile(tc.alg, priv, payload, tc.secret)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			if gotAlg != tc.wantAlg {
				t.Fatalf("alg mismatch: got %s want %s", gotAlg, tc.wantAlg)
			}
			if !strings.HasPrefix(cert, licenseFileHeader) || !strings.HasSuffix(cert, licenseFileFooter) {
				t.Fatalf("missing PEM header/footer")
			}

			verified, verifiedAlg, err := VerifyOfflineLicenseFile(cert, pubHex, tc.secret)
			if err != nil {
				t.Fatalf("verify: %v", err)
			}
			if verifiedAlg != tc.wantAlg {
				t.Fatalf("verified alg mismatch: got %s want %s", verifiedAlg, tc.wantAlg)
			}
			if verified.Data.Attributes.Key != payload.Data.Attributes.Key {
				t.Fatalf("key mismatch: got %s want %s", verified.Data.Attributes.Key, payload.Data.Attributes.Key)
			}
			if verified.Data.Attributes.MaxUses != 1000 {
				t.Fatalf("maxUses mismatch: got %d", verified.Data.Attributes.MaxUses)
			}

			// 篡改密文应验签失败
			tampered := strings.Replace(cert, "A", "B", 1)
			if tampered != cert {
				if _, _, err := VerifyOfflineLicenseFile(tampered, pubHex, tc.secret); err == nil {
					t.Fatalf("expected verification error on tampered certificate")
				}
			}

			// AES 模式下错误密钥应解密失败
			if tc.badSecret != "" {
				if _, _, err := VerifyOfflineLicenseFile(cert, pubHex, tc.badSecret); err == nil {
					t.Fatalf("expected decryption error with wrong secret")
				}
			}
		})
	}
}

func TestVerifyProductionKeygenEd25519SignedKey(t *testing.T) {
	// 线上 Keygen 账户 15406f16-36ec-4dd6-a244-9e24e6946908 实际签出的 ED25519_SIGN 激活码与公钥
	const (
		prodPubKey = "4fe3a2523fb7638e1e2909bee06df7b8283b96d5e8400ddda547dc29e12ce917"
		prodKey    = "key/eyJhY2NvdW50Ijp7ImlkIjoiMTU0MDZmMTYtMzZlYy00ZGQ2LWEyNDQtOWUyNGU2OTQ2OTA4In0sInByb2R1Y3QiOnsiaWQiOiIyOTZiZDRhYy02ZWU0LTQwOTUtYjM4ZS0xMDhhNzM5ZjIzMGYifSwicG9saWN5Ijp7ImlkIjoiZmYwMmQ2M2EtZGUxMS00NDk1LWExYmMtMGM5ZmU2OTkyMGNhIiwiZHVyYXRpb24iOm51bGx9LCJ1c2VyIjpudWxsLCJsaWNlbnNlIjp7ImlkIjoiNGNiZTJkZGMtYmQzOC00ZDI3LWJjMjUtN2ZiMzg5NjgyZTExIiwiY3JlYXRlZCI6IjIwMjYtMTItMDdUMDU6NTM6MDEuMjQ1WiIsImV4cGlyeSI6bnVsbH19.HYqPh5oJ_-smTHmg7ZoeSiqhhr3dHdnnctJdTfLRvanH5Ni9PXL30TYP7FoIT8XOCXSWnwPeeD7hHK80m8x4Aw=="
	)
	raw, err := VerifyEd25519LicenseKey(prodKey, prodPubKey)
	if err != nil {
		t.Fatalf("verify production Keygen ED25519_SIGN key failed: %v", err)
	}
	if !strings.Contains(string(raw), "4cbe2ddc-bd38-4d27-bc25-7fb389682e11") {
		t.Fatalf("unexpected decoded payload: %s", string(raw))
	}

	// 验证自签发的 ED25519_SIGN key 闭环
	pubHex, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatalf("generate key pair: %v", err)
	}
	dur := int64(365 * 86400)
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(365 * 24 * time.Hour)
	signedKey, err := SignEd25519LicenseKey(priv, SignedKeyPayload{
		Account: SignedKeyRef{ID: "15406f16-36ec-4dd6-a244-9e24e6946908"},
		Product: SignedKeyRef{ID: "296bd4ac-6ee4-4095-b38e-108a739f230f"},
		Policy:  SignedKeyPolicyRef{ID: "plan-1", Duration: &dur},
		License: SignedKeyLicenseInfo{ID: "lic-1", Created: now, Expiry: &exp},
	})
	if err != nil {
		t.Fatalf("sign ed25519 key: %v", err)
	}
	decoded, err := VerifyEd25519LicenseKey(signedKey, pubHex)
	if err != nil {
		t.Fatalf("verify self-signed ed25519 key: %v", err)
	}
	if !strings.Contains(string(decoded), "lic-1") {
		t.Fatalf("unexpected decoded self-signed payload: %s", string(decoded))
	}
}

func TestSignOfflineMachineFile_SmartCatalogCompatible(t *testing.T) {
	pubHex, priv, err := GenerateEd25519KeyPair()
	if err != nil {
		t.Fatalf("generate key pair: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	cert, alg, err := SignOfflineMachineFile(AlgBase64Ed25519, priv, MachineFileInput{
		IssuedAt:    now,
		MachineID:   "mach-001",
		Fingerprint: "0123456789abcdef0123456789abcdef",
		ProductID:   "296bd4ac-6ee4-4095-b38e-108a739f230f",
		LicenseID:   "870767b2-ba4a-4c66-bc57-f36d6efe73b5",
		LicenseKey:  "key/test",
		LicenseName: "嘉鱼县档案馆",
		Status:      "ACTIVE",
		CreatedAt:   now,
		MaxUses:     3000,
		PolicyID:    "13c6d21c-4b60-445c-8c3e-5be76595d8d0",
		PolicyName:  "按件授权",
		Features:    []string{"CATALOGING"},
	}, "")
	if err != nil {
		t.Fatalf("sign machine file: %v", err)
	}
	if alg != AlgBase64Ed25519 {
		t.Fatalf("unexpected alg: %s", alg)
	}
	if !strings.HasPrefix(cert, machineFileHeader) || !strings.HasSuffix(cert, machineFileFooter) {
		t.Fatalf("missing MACHINE FILE header/footer")
	}

	// 按 smart-catalog/internal/server/license.go 完全一致的逻辑验签
	inner := strings.TrimPrefix(cert, machineFileHeader)
	inner = strings.TrimSuffix(inner, machineFileFooter)
	inner = strings.ReplaceAll(inner, "\n", "")
	envBytes, err := base64.StdEncoding.DecodeString(strings.TrimSpace(inner))
	if err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	var env struct {
		Enc string `json:"enc"`
		Sig string `json:"sig"`
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(envBytes, &env); err != nil {
		t.Fatalf("unmarshal envelope: %v", err)
	}
	pubBytes, _ := hex.DecodeString(pubHex)
	sigBytes, _ := base64.StdEncoding.DecodeString(env.Sig)
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), []byte("machine/"+env.Enc), sigBytes) {
		t.Fatalf("ed25519 machine/ verification failed")
	}
	payloadBytes, err := base64.StdEncoding.DecodeString(env.Enc)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	body := string(payloadBytes)
	for _, want := range []string{
		`"type":"machines"`,
		`"fingerprint":"0123456789abcdef0123456789abcdef"`,
		`"296bd4ac-6ee4-4095-b38e-108a739f230f"`,
		`"嘉鱼县档案馆"`,
		`"按件授权"`,
		`"CATALOGING"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("machine file payload missing %s: %s", want, body)
		}
	}
}
