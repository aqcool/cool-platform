package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const (
	AlgBase64Ed25519    = "base64+ed25519"
	AlgAES256GCMEd25519 = "aes-256-gcm+ed25519"

	licenseFileHeader = "-----BEGIN LICENSE FILE-----"
	licenseFileFooter = "-----END LICENSE FILE-----"
	machineFileHeader = "-----BEGIN MACHINE FILE-----"
	machineFileFooter = "-----END MACHINE FILE-----"
)

var (
	ErrUnsupportedCertAlg = errors.New("unsupported license certificate algorithm")
	ErrInvalidLicenseFile = errors.New("invalid license file format")
	ErrInvalidSignature   = errors.New("invalid license signature")
)

// NormalizeCertAlg 将历史简写（如 ed25519 / aes256gcm_ed25519）规范化为 Keygen 离线证书标准算法标识。
func NormalizeCertAlg(alg string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(alg)) {
	case "", "ed25519", "ed25519_sign", AlgBase64Ed25519:
		return AlgBase64Ed25519, nil
	case "aes256gcm_ed25519", "aes-256-gcm+ed25519", "aes_256_gcm_ed25519":
		return AlgAES256GCMEd25519, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedCertAlg, alg)
	}
}

// OfflineLicensePayload 对齐 keygen-go 离线证书 JSON 结构。
type OfflineLicensePayload struct {
	Meta OfflineLicenseMeta `json:"meta"`
	Data OfflineLicenseData `json:"data"`
}

type OfflineLicenseMeta struct {
	Issued time.Time  `json:"issued"`
	Expiry *time.Time `json:"expiry"`
	TTL    *int64     `json:"ttl,omitempty"`
}

type OfflineLicenseData struct {
	ID         string                   `json:"id"`
	Type       string                   `json:"type"`
	Attributes OfflineLicenseAttributes `json:"attributes"`
}

type OfflineLicenseAttributes struct {
	Name        string         `json:"name"`
	Key         string         `json:"key"`
	Expiry      *time.Time     `json:"expiry"`
	MaxMachines int32          `json:"maxMachines"`
	MaxUses     int32          `json:"maxUses"`
	Fingerprint string         `json:"fingerprint,omitempty"`
	Features    []string       `json:"features,omitempty"`
	Metadata    map[string]any `json:"metadata"`
	Created     time.Time      `json:"created"`
	Updated     time.Time      `json:"updated"`
}

type licenseFileEnvelope struct {
	Enc string `json:"enc"`
	Sig string `json:"sig"`
	Alg string `json:"alg"`
}

// SignOfflineLicenseFile 生成兼容 keygen-go 的离线 .lic 证书文本。
// - base64+ed25519: enc = base64(payloadJSON)
// - aes-256-gcm+ed25519: key = sha256(decryptSecret), enc = base64(ct).base64(iv).base64(tag)
// 两种算法均按 Keygen 规范对 "license/" + enc 进行 Ed25519 签名。
func SignOfflineLicenseFile(
	alg string,
	privKey ed25519.PrivateKey,
	payload OfflineLicensePayload,
	decryptSecret string,
) (string, string, error) {
	normAlg, err := NormalizeCertAlg(alg)
	if err != nil {
		return "", "", err
	}
	if len(privKey) != ed25519.PrivateKeySize {
		return "", "", ErrInvalidEd25519Key
	}
	if payload.Data.Type == "" {
		payload.Data.Type = "licenses"
	}
	if payload.Data.Attributes.Metadata == nil {
		payload.Data.Attributes.Metadata = map[string]any{}
	}

	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return "", "", fmt.Errorf("marshal offline license payload: %w", err)
	}

	var enc string
	switch normAlg {
	case AlgBase64Ed25519:
		enc = base64.StdEncoding.EncodeToString(rawPayload)
	case AlgAES256GCMEd25519:
		secret := decryptSecret
		if secret == "" {
			secret = payload.Data.Attributes.Key
		}
		enc, err = encryptKeygenAES256GCM(rawPayload, secret)
		if err != nil {
			return "", "", err
		}
	default:
		return "", "", fmt.Errorf("%w: %s", ErrUnsupportedCertAlg, normAlg)
	}

	signingInput := "license/" + enc
	sigBytes := ed25519.Sign(privKey, []byte(signingInput))
	sig := base64.StdEncoding.EncodeToString(sigBytes)

	envelopeBytes, err := json.Marshal(licenseFileEnvelope{
		Enc: enc,
		Sig: sig,
		Alg: normAlg,
	})
	if err != nil {
		return "", "", fmt.Errorf("marshal license envelope: %w", err)
	}

	encodedBody := base64.StdEncoding.EncodeToString(envelopeBytes)
	return wrapLicensePEM(encodedBody), normAlg, nil
}

// VerifyOfflineLicenseFile 验证离线 .lic 证书的 Ed25519 签名并解出 Payload（兼容 base64+ed25519 与 aes-256-gcm+ed25519）。
func VerifyOfflineLicenseFile(certText, publicKeyHex, decryptSecret string) (*OfflineLicensePayload, string, error) {
	pubBytes, err := hex.DecodeString(strings.TrimSpace(publicKeyHex))
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return nil, "", errors.New("invalid ed25519 public key hex")
	}

	body := unwrapLicensePEM(certText)
	if body == "" {
		return nil, "", ErrInvalidLicenseFile
	}
	envelopeBytes, err := base64.StdEncoding.DecodeString(body)
	if err != nil {
		return nil, "", fmt.Errorf("%w: decode envelope: %v", ErrInvalidLicenseFile, err)
	}

	var env licenseFileEnvelope
	if err := json.Unmarshal(envelopeBytes, &env); err != nil {
		return nil, "", fmt.Errorf("%w: unmarshal envelope: %v", ErrInvalidLicenseFile, err)
	}

	sigBytes, err := base64.StdEncoding.DecodeString(env.Sig)
	if err != nil {
		return nil, "", fmt.Errorf("%w: decode signature", ErrInvalidSignature)
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), []byte("license/"+env.Enc), sigBytes) {
		return nil, "", ErrInvalidSignature
	}

	var rawPayload []byte
	switch env.Alg {
	case AlgBase64Ed25519:
		rawPayload, err = base64.StdEncoding.DecodeString(env.Enc)
		if err != nil {
			return nil, "", fmt.Errorf("%w: decode payload: %v", ErrInvalidLicenseFile, err)
		}
	case AlgAES256GCMEd25519:
		rawPayload, err = decryptKeygenAES256GCM(env.Enc, decryptSecret)
		if err != nil {
			return nil, "", err
		}
	default:
		return nil, "", fmt.Errorf("%w: %s", ErrUnsupportedCertAlg, env.Alg)
	}

	var payload OfflineLicensePayload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return nil, "", fmt.Errorf("%w: unmarshal payload: %v", ErrInvalidLicenseFile, err)
	}
	return &payload, env.Alg, nil
}

func encryptKeygenAES256GCM(plaintext []byte, secret string) (string, error) {
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", fmt.Errorf("aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("aes gcm: %w", err)
	}
	iv := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("random iv: %w", err)
	}
	sealed := gcm.Seal(nil, iv, plaintext, nil)
	tagSize := gcm.Overhead()
	ct := sealed[:len(sealed)-tagSize]
	tag := sealed[len(sealed)-tagSize:]

	return fmt.Sprintf(
		"%s.%s.%s",
		base64.StdEncoding.EncodeToString(ct),
		base64.StdEncoding.EncodeToString(iv),
		base64.StdEncoding.EncodeToString(tag),
	), nil
}

func decryptKeygenAES256GCM(enc, secret string) ([]byte, error) {
	parts := strings.Split(enc, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("%w: invalid aes-256-gcm segments", ErrInvalidLicenseFile)
	}
	ct, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("%w: decode ciphertext", ErrInvalidLicenseFile)
	}
	iv, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("%w: decode iv", ErrInvalidLicenseFile)
	}
	tag, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("%w: decode tag", ErrInvalidLicenseFile)
	}

	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("aes gcm: %w", err)
	}
	if len(iv) != gcm.NonceSize() {
		return nil, fmt.Errorf("%w: invalid iv length", ErrInvalidLicenseFile)
	}

	combined := make([]byte, 0, len(ct)+len(tag))
	combined = append(combined, ct...)
	combined = append(combined, tag...)
	plain, err := gcm.Open(nil, iv, combined, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt offline license payload: %w", err)
	}
	return plain, nil
}

// SignedKeyPayload 对齐 Keygen ED25519_SIGN 策略的 seed_key JSON 结构。
type SignedKeyPayload struct {
	Account SignedKeyRef         `json:"account"`
	Product SignedKeyRef         `json:"product"`
	Policy  SignedKeyPolicyRef   `json:"policy"`
	User    *SignedKeyRef        `json:"user"`
	License SignedKeyLicenseInfo `json:"license"`
}

type SignedKeyRef struct {
	ID string `json:"id"`
}

type SignedKeyPolicyRef struct {
	ID       string `json:"id"`
	Duration *int64 `json:"duration"`
}

type SignedKeyLicenseInfo struct {
	ID      string     `json:"id"`
	Created time.Time  `json:"created"`
	Expiry  *time.Time `json:"expiry"`
}

// SignEd25519LicenseKey 按 Keygen 原版 ED25519_SIGN 规范生成签名型激活码：
// key/<urlsafe_base64(payloadJSON)>.<urlsafe_base64(ed25519.Sign("key/" + enc))>
func SignEd25519LicenseKey(privKey ed25519.PrivateKey, payload SignedKeyPayload) (string, error) {
	if len(privKey) != ed25519.PrivateKeySize {
		return "", ErrInvalidEd25519Key
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal signed key payload: %w", err)
	}
	enc := base64.URLEncoding.EncodeToString(raw)
	signingData := "key/" + enc
	sig := ed25519.Sign(privKey, []byte(signingData))
	return signingData + "." + base64.URLEncoding.EncodeToString(sig), nil
}

// VerifyEd25519LicenseKey 校验 Keygen ED25519_SIGN 激活码的 Ed25519 签名并解出原始 JSON。
func VerifyEd25519LicenseKey(licenseKey, publicKeyHex string) ([]byte, error) {
	pubBytes, err := hex.DecodeString(strings.TrimSpace(publicKeyHex))
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		return nil, errors.New("invalid ed25519 public key hex")
	}
	if !strings.HasPrefix(licenseKey, "key/") {
		return nil, ErrInvalidLicenseFile
	}
	dotIdx := strings.LastIndex(licenseKey, ".")
	if dotIdx <= len("key/") {
		return nil, ErrInvalidLicenseFile
	}
	signingData := licenseKey[:dotIdx]
	sigPart := licenseKey[dotIdx+1:]
	sigBytes, err := base64.URLEncoding.DecodeString(sigPart)
	if err != nil {
		return nil, fmt.Errorf("%w: decode key sig", ErrInvalidSignature)
	}
	if !ed25519.Verify(ed25519.PublicKey(pubBytes), []byte(signingData), sigBytes) {
		return nil, ErrInvalidSignature
	}
	enc := strings.TrimPrefix(signingData, "key/")
	raw, err := base64.URLEncoding.DecodeString(enc)
	if err != nil {
		return nil, fmt.Errorf("%w: decode key payload", ErrInvalidLicenseFile)
	}
	return raw, nil
}

// MachineFileInput 描述兼容 Keygen Machine File（-----BEGIN MACHINE FILE-----）的签出输入。
type MachineFileInput struct {
	IssuedAt    time.Time
	MachineID   string
	Fingerprint string
	ProductID   string
	LicenseID   string
	LicenseKey  string
	LicenseName string
	Status      string // ACTIVE / SUSPENDED / REVOKED
	Suspended   bool
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	MaxUses     int32
	PolicyID    string
	PolicyName  string
	Features    []string
}

// SignOfflineMachineFile 生成兼容 Keygen / smart-catalog 的离线设备文件（-----BEGIN MACHINE FILE-----）。
// 签名原文为 "machine/" + enc，data.type="machines"，included 包含 licenses、policies、entitlements。
func SignOfflineMachineFile(
	alg string,
	privKey ed25519.PrivateKey,
	in MachineFileInput,
	decryptSecret string,
) (string, string, error) {
	normAlg, err := NormalizeCertAlg(alg)
	if err != nil {
		return "", "", err
	}
	if len(privKey) != ed25519.PrivateKeySize {
		return "", "", ErrInvalidEd25519Key
	}
	if strings.TrimSpace(in.Fingerprint) == "" {
		return "", "", errors.New("fingerprint is required for machine file")
	}

	status := in.Status
	if status == "" {
		status = "ACTIVE"
	}
	var maxUsesPtr *int32
	if in.MaxUses > 0 {
		v := in.MaxUses
		maxUsesPtr = &v
	}

	included := make([]map[string]any, 0, 2+len(in.Features))
	included = append(included, map[string]any{
		"id":   in.LicenseID,
		"type": "licenses",
		"attributes": map[string]any{
			"name":      in.LicenseName,
			"key":       in.LicenseKey,
			"status":    status,
			"suspended": in.Suspended,
			"created":   in.CreatedAt.UTC(),
			"expiry":    in.ExpiresAt,
			"maxUses":   maxUsesPtr,
		},
		"relationships": map[string]any{
			"product": map[string]any{
				"data": map[string]any{"type": "products", "id": in.ProductID},
			},
			"policy": map[string]any{
				"data": map[string]any{"type": "policies", "id": in.PolicyID},
			},
		},
	})
	included = append(included, map[string]any{
		"id":   in.PolicyID,
		"type": "policies",
		"attributes": map[string]any{
			"name":    in.PolicyName,
			"maxUses": maxUsesPtr,
		},
	})
	for idx, code := range in.Features {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		included = append(included, map[string]any{
			"id":   fmt.Sprintf("ent-%d-%s", idx+1, strings.ToLower(code)),
			"type": "entitlements",
			"attributes": map[string]any{
				"code": code,
			},
		})
	}

	dataset := map[string]any{
		"meta": map[string]any{
			"issued": in.IssuedAt.UTC(),
			"expiry": in.ExpiresAt,
		},
		"data": map[string]any{
			"id":   in.MachineID,
			"type": "machines",
			"attributes": map[string]any{
				"fingerprint": strings.TrimSpace(in.Fingerprint),
			},
			"relationships": map[string]any{
				"license": map[string]any{
					"data": map[string]any{"type": "licenses", "id": in.LicenseID},
				},
				"product": map[string]any{
					"data": map[string]any{"type": "products", "id": in.ProductID},
				},
			},
		},
		"included": included,
	}

	rawPayload, err := json.Marshal(dataset)
	if err != nil {
		return "", "", fmt.Errorf("marshal machine file payload: %w", err)
	}

	var enc string
	switch normAlg {
	case AlgBase64Ed25519:
		enc = base64.StdEncoding.EncodeToString(rawPayload)
	case AlgAES256GCMEd25519:
		secret := decryptSecret
		if secret == "" {
			secret = in.LicenseKey + in.Fingerprint
		}
		enc, err = encryptKeygenAES256GCM(rawPayload, secret)
		if err != nil {
			return "", "", err
		}
	default:
		return "", "", fmt.Errorf("%w: %s", ErrUnsupportedCertAlg, normAlg)
	}

	signingInput := "machine/" + enc
	sigBytes := ed25519.Sign(privKey, []byte(signingInput))
	sig := base64.StdEncoding.EncodeToString(sigBytes)

	envelopeBytes, err := json.Marshal(licenseFileEnvelope{
		Enc: enc,
		Sig: sig,
		Alg: normAlg,
	})
	if err != nil {
		return "", "", fmt.Errorf("marshal machine file envelope: %w", err)
	}

	encodedBody := base64.StdEncoding.EncodeToString(envelopeBytes)
	return wrapPEM(machineFileHeader, machineFileFooter, encodedBody), normAlg, nil
}

func wrapLicensePEM(body string) string {
	return wrapPEM(licenseFileHeader, licenseFileFooter, body)
}

func wrapPEM(header, footer, body string) string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteByte('\n')
	for i := 0; i < len(body); i += 64 {
		end := i + 64
		if end > len(body) {
			end = len(body)
		}
		b.WriteString(body[i:end])
		b.WriteByte('\n')
	}
	b.WriteString(footer)
	return b.String()
}

func unwrapLicensePEM(cert string) string {
	cleaned := strings.TrimSpace(cert)
	cleaned = strings.TrimPrefix(cleaned, licenseFileHeader)
	cleaned = strings.TrimSuffix(cleaned, licenseFileFooter)
	cleaned = strings.ReplaceAll(cleaned, "\r", "")
	cleaned = strings.ReplaceAll(cleaned, "\n", "")
	return strings.TrimSpace(cleaned)
}
