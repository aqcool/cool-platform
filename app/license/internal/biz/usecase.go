package biz

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/license/internal/infra/crypto"
	"github.com/aqcool/cool-platform/pkg/authn"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/google/wire"
	"github.com/yitter/idgenerator-go/idgen"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewLicenseUsecase)

var (
	ErrNotFound     = kerrors.NotFound("LICENSE_NOT_FOUND", "resource not found")
	ErrInvalidParam = kerrors.BadRequest("LICENSE_INVALID_ARGUMENT", "invalid argument")
)

type MasterKey []byte

type LicenseUsecase struct {
	products  ProductRepo
	plans     PlanRepo
	licenses  LicenseRepo
	machines  MachineRepo
	audits    AuditRepo
	masterKey []byte
	log       *slog.Logger
}

func NewLicenseUsecase(
	products ProductRepo,
	plans PlanRepo,
	licenses LicenseRepo,
	machines MachineRepo,
	audits AuditRepo,
	masterKey MasterKey,
	logger *slog.Logger,
) *LicenseUsecase {
	return &LicenseUsecase{
		products:  products,
		plans:     plans,
		licenses:  licenses,
		machines:  machines,
		audits:    audits,
		masterKey: masterKey,
		log:       logger.With("module", "biz/license"),
	}
}

func actorFromContext(ctx context.Context) (tenantID, userID int64) {
	if claims, ok := authn.FromContext(ctx); ok {
		return claims.TenantID, claims.UserID
	}
	return 0, 0
}

// === Product ===

func (uc *LicenseUsecase) ListProducts(ctx context.Context, filter ListProductsFilter) ([]*Product, error) {
	return uc.products.List(ctx, filter)
}

func (uc *LicenseUsecase) GetProduct(ctx context.Context, id int64) (*Product, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_PRODUCT_ID", "product id is required")
	}
	return uc.products.GetByID(ctx, id)
}

func (uc *LicenseUsecase) CreateProduct(ctx context.Context, name, slug, icon, signingAlg, privateKeyInput, legacyAccountID, legacyProductID string) (*Product, error) {
	name = strings.TrimSpace(name)
	slug = strings.ToLower(strings.TrimSpace(slug))
	if name == "" || slug == "" {
		return nil, kerrors.BadRequest("INVALID_PRODUCT", "name and slug are required")
	}
	if signingAlg == "" {
		signingAlg = "ed25519"
	}

	var (
		pubHex  string
		privKey ed25519.PrivateKey
		err     error
	)
	if strings.TrimSpace(privateKeyInput) != "" {
		privKey, pubHex, err = crypto.ParseEd25519PrivateKey(privateKeyInput)
		if err != nil {
			return nil, kerrors.BadRequest("INVALID_PRIVATE_KEY", err.Error())
		}
	} else {
		pubHex, privKey, err = crypto.GenerateEd25519KeyPair()
		if err != nil {
			return nil, kerrors.InternalServer("KEYGEN_FAILED", err.Error())
		}
	}

	encPriv, err := crypto.EncryptBytes(uc.masterKey, privKey)
	if err != nil {
		return nil, kerrors.InternalServer("ENCRYPT_KEY_FAILED", err.Error())
	}

	tenantID, _ := actorFromContext(ctx)
	return uc.products.Create(ctx, &Product{
		TenantID:        tenantID,
		Name:            name,
		Slug:            slug,
		Icon:            strings.TrimSpace(icon),
		SigningAlg:      signingAlg,
		PublicKey:       pubHex,
		PrivateKeyEnc:   encPriv,
		LegacyAccountID: strings.TrimSpace(legacyAccountID),
		LegacyProductID: strings.TrimSpace(legacyProductID),
		Status:          StatusEnabled,
	})
}

func (uc *LicenseUsecase) UpdateProduct(ctx context.Context, id int64, name, icon string, status int16, legacyAccountID, legacyProductID string) (*Product, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_PRODUCT_ID", "product id is required")
	}
	existing, err := uc.products.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s := strings.TrimSpace(name); s != "" {
		existing.Name = s
	}
	if icon != "" {
		existing.Icon = strings.TrimSpace(icon)
	}
	if status == StatusEnabled || status == StatusDisabled {
		existing.Status = status
	}
	if legacyAccountID != "" {
		existing.LegacyAccountID = strings.TrimSpace(legacyAccountID)
	}
	if legacyProductID != "" {
		existing.LegacyProductID = strings.TrimSpace(legacyProductID)
	}
	return uc.products.Update(ctx, existing)
}

func (uc *LicenseUsecase) DeleteProduct(ctx context.Context, id int64) error {
	if id <= 0 {
		return kerrors.BadRequest("INVALID_PRODUCT_ID", "product id is required")
	}
	return uc.products.SoftDelete(ctx, id)
}

func (uc *LicenseUsecase) ImportProductKey(ctx context.Context, id int64, signingAlg, privateKeyInput, legacyAccountID string) (*Product, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_PRODUCT_ID", "product id is required")
	}
	if signingAlg == "" {
		signingAlg = "ed25519"
	}
	privKey, pubHex, err := crypto.ParseEd25519PrivateKey(privateKeyInput)
	if err != nil {
		return nil, kerrors.BadRequest("INVALID_PRIVATE_KEY", err.Error())
	}
	encPriv, err := crypto.EncryptBytes(uc.masterKey, privKey)
	if err != nil {
		return nil, kerrors.InternalServer("ENCRYPT_KEY_FAILED", err.Error())
	}
	return uc.products.UpdateKeys(ctx, id, signingAlg, pubHex, encPriv, strings.TrimSpace(legacyAccountID))
}

// === Plan ===

func (uc *LicenseUsecase) ListPlans(ctx context.Context, filter ListPlansFilter) ([]*Plan, error) {
	return uc.plans.List(ctx, filter)
}

func (uc *LicenseUsecase) CreatePlan(ctx context.Context, p *Plan) (*Plan, error) {
	if p.ProductID <= 0 || strings.TrimSpace(p.Name) == "" {
		return nil, kerrors.BadRequest("INVALID_PLAN", "product_id and name are required")
	}
	if !isValidKind(p.Kind) {
		return nil, kerrors.BadRequest("INVALID_PLAN_KIND", "kind must be trial, subscription, usage, or perpetual")
	}
	if p.Status == 0 {
		p.Status = StatusEnabled
	}
	if p.Features == nil {
		p.Features = []string{}
	}
	tenantID, _ := actorFromContext(ctx)
	p.TenantID = tenantID
	p.Name = strings.TrimSpace(p.Name)
	return uc.plans.Create(ctx, p)
}

func (uc *LicenseUsecase) UpdatePlan(ctx context.Context, p *Plan) (*Plan, error) {
	if p.ID <= 0 {
		return nil, kerrors.BadRequest("INVALID_PLAN_ID", "plan id is required")
	}
	existing, err := uc.plans.GetByID(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if s := strings.TrimSpace(p.Name); s != "" {
		existing.Name = s
	}
	if p.Kind != "" {
		if !isValidKind(p.Kind) {
			return nil, kerrors.BadRequest("INVALID_PLAN_KIND", "invalid kind")
		}
		existing.Kind = p.Kind
	}
	existing.DurationDays = p.DurationDays
	existing.MaxMachines = p.MaxMachines
	existing.MaxUses = p.MaxUses
	if p.Features != nil {
		existing.Features = p.Features
	}
	existing.PriceCents = p.PriceCents
	if p.Status == StatusEnabled || p.Status == StatusDisabled {
		existing.Status = p.Status
	}
	return uc.plans.Update(ctx, existing)
}

func (uc *LicenseUsecase) DeletePlan(ctx context.Context, id int64) error {
	if id <= 0 {
		return kerrors.BadRequest("INVALID_PLAN_ID", "plan id is required")
	}
	return uc.plans.Delete(ctx, id)
}

// === License & Dashboard ===

func (uc *LicenseUsecase) GetDashboard(ctx context.Context) (*Dashboard, error) {
	return uc.licenses.GetDashboardStats(ctx)
}

func (uc *LicenseUsecase) ListLicenses(ctx context.Context, filter ListLicensesFilter) ([]*License, int32, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 200 {
		filter.PageSize = 20
	}
	return uc.licenses.List(ctx, filter)
}

func (uc *LicenseUsecase) GetLicense(ctx context.Context, id int64) (*License, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_LICENSE_ID", "license id is required")
	}
	return uc.licenses.GetByID(ctx, id)
}

func (uc *LicenseUsecase) IssueLicense(ctx context.Context, in IssueLicenseInput) ([]*License, error) {
	if in.ProductID <= 0 {
		return nil, kerrors.BadRequest("INVALID_PRODUCT_ID", "product_id is required")
	}
	prod, err := uc.products.GetByID(ctx, in.ProductID)
	if err != nil {
		return nil, err
	}
	rawPriv, err := crypto.DecryptBytes(uc.masterKey, prod.PrivateKeyEnc)
	if err != nil || len(rawPriv) != ed25519.PrivateKeySize {
		return nil, kerrors.InternalServer("DECRYPT_KEY_FAILED", "failed to decrypt product ed25519 private key")
	}
	privKey := ed25519.PrivateKey(rawPriv)

	count := in.Count
	if count <= 0 {
		count = 1
	}
	if count > 50 {
		return nil, kerrors.BadRequest("INVALID_COUNT", "batch issue count cannot exceed 50")
	}

	var plan *Plan
	if in.PlanID > 0 {
		p, err := uc.plans.GetByID(ctx, in.PlanID)
		if err != nil {
			return nil, err
		}
		plan = p
	}

	kind := strings.TrimSpace(in.Kind)
	durationDays := in.DurationDays
	maxMachines := in.MaxMachines
	maxUses := in.MaxUses
	features := in.Features
	if plan != nil {
		if kind == "" {
			kind = plan.Kind
		}
		if durationDays == 0 && plan.DurationDays > 0 && kind != "perpetual" {
			durationDays = plan.DurationDays
		}
		if maxMachines == 0 {
			maxMachines = plan.MaxMachines
		}
		if maxUses == 0 {
			maxUses = plan.MaxUses
		}
		if len(features) == 0 && len(plan.Features) > 0 {
			features = append([]string(nil), plan.Features...)
		}
	}
	if kind == "" {
		kind = "subscription"
	}
	if !isValidKind(kind) {
		return nil, kerrors.BadRequest("INVALID_KIND", "kind must be trial, subscription, usage, or perpetual")
	}
	if features == nil {
		features = []string{}
	}

	certAlg, err := crypto.NormalizeCertAlg(in.CertAlg)
	if err != nil {
		return nil, kerrors.BadRequest("INVALID_CERT_ALG", err.Error())
	}

	var expiresAt *time.Time
	if durationDays > 0 && kind != "perpetual" {
		t := time.Now().UTC().Add(time.Duration(durationDays) * 24 * time.Hour)
		expiresAt = &t
	}

	actorTenantID, actorUserID := actorFromContext(ctx)
	targetTenantID := in.TenantID
	if targetTenantID <= 0 {
		targetTenantID = actorTenantID
	}
	var issuedBy *int64
	if actorUserID > 0 {
		issuedBy = &actorUserID
	}
	var ownerPtr *int64
	if in.OwnerUserID > 0 {
		v := in.OwnerUserID
		ownerPtr = &v
	}
	var planPtr *int64
	if in.PlanID > 0 {
		v := in.PlanID
		planPtr = &v
	}

	baseName := strings.TrimSpace(in.Name)
	meta := in.Metadata
	if meta == nil {
		meta = map[string]any{}
	}

	accountRef := prod.LegacyAccountID
	if accountRef == "" {
		accountRef = strconv.FormatInt(targetTenantID, 10)
	}
	productRef := prod.LegacyProductID
	if productRef == "" {
		productRef = strconv.FormatInt(prod.ID, 10)
	}
	policyRef := "custom"
	if in.PlanID > 0 {
		policyRef = strconv.FormatInt(in.PlanID, 10)
	}
	var durSec *int64
	if durationDays > 0 && kind != "perpetual" {
		v := int64(durationDays) * 86400
		durSec = &v
	}

	now := time.Now().UTC()
	batch := make([]*License, 0, count)
	for i := int32(0); i < count; i++ {
		licID := idgen.NextId()
		key, err := crypto.SignEd25519LicenseKey(privKey, crypto.SignedKeyPayload{
			Account: crypto.SignedKeyRef{ID: accountRef},
			Product: crypto.SignedKeyRef{ID: productRef},
			Policy:  crypto.SignedKeyPolicyRef{ID: policyRef, Duration: durSec},
			License: crypto.SignedKeyLicenseInfo{
				ID:      strconv.FormatInt(licID, 10),
				Created: now,
				Expiry:  expiresAt,
			},
		})
		if err != nil {
			return nil, kerrors.InternalServer("GENERATE_KEY_FAILED", err.Error())
		}
		displayName := baseName
		if count > 1 && baseName != "" {
			displayName = fmt.Sprintf("%s #%d", baseName, i+1)
		}
		batch = append(batch, &License{
			ID:             licID,
			TenantID:       targetTenantID,
			ProductID:      in.ProductID,
			PlanID:         planPtr,
			OwnerUserID:    ownerPtr,
			IssuedByUserID: issuedBy,
			LicenseKey:     key,
			Kind:           kind,
			Name:           displayName,
			CustomerEmail:  strings.TrimSpace(in.CustomerEmail),
			Status:         LicenseStatusActive,
			MaxMachines:    maxMachines,
			MaxUses:        maxUses,
			Features:       features,
			Fingerprint:    strings.TrimSpace(in.Fingerprint),
			CertAlg:        certAlg,
			ExpiresAt:      expiresAt,
			Metadata:       meta,
		})
	}

	created, err := uc.licenses.CreateBatch(ctx, batch)
	if err != nil {
		return nil, err
	}

	auditLogs := make([]*AuditLog, 0, len(created))
	for _, lic := range created {
		auditLogs = append(auditLogs, &AuditLog{
			TenantID:    lic.TenantID,
			LicenseID:   lic.ID,
			ActorUserID: actorUserID,
			Action:      "issue",
			IP:          in.ClientIP,
			Detail: map[string]any{
				"license_key": lic.LicenseKey,
				"name":        lic.Name,
				"kind":        lic.Kind,
				"cert_alg":    lic.CertAlg,
				"batch_size":  count,
			},
		})
	}
	if err := uc.audits.CreateBatch(ctx, auditLogs); err != nil {
		uc.log.Warn("write issue audit logs failed", "err", err)
	}

	return created, nil
}

func (uc *LicenseUsecase) RenewLicense(ctx context.Context, id int64, extendDays int32, expiresAt *time.Time, perpetual bool, clientIP string) (*License, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_LICENSE_ID", "license id is required")
	}
	lic, err := uc.licenses.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	oldExp := lic.ExpiresAt
	switch {
	case perpetual:
		lic.ExpiresAt = nil
	case expiresAt != nil:
		t := expiresAt.UTC()
		lic.ExpiresAt = &t
	case extendDays > 0:
		base := time.Now().UTC()
		if lic.ExpiresAt != nil && lic.ExpiresAt.After(base) {
			base = lic.ExpiresAt.UTC()
		}
		t := base.Add(time.Duration(extendDays) * 24 * time.Hour)
		lic.ExpiresAt = &t
	default:
		return nil, kerrors.BadRequest("INVALID_RENEW_PARAMS", "extend_days, expires_at, or perpetual is required")
	}

	updated, err := uc.licenses.Update(ctx, lic)
	if err != nil {
		return nil, err
	}

	_, actorUserID := actorFromContext(ctx)
	_ = uc.audits.Create(ctx, &AuditLog{
		TenantID:    updated.TenantID,
		LicenseID:   updated.ID,
		ActorUserID: actorUserID,
		Action:      "renew",
		IP:          clientIP,
		Detail: map[string]any{
			"old_expires_at": oldExp,
			"new_expires_at": updated.ExpiresAt,
			"extend_days":    extendDays,
			"perpetual":      perpetual,
		},
	})
	return updated, nil
}

func (uc *LicenseUsecase) UpdateLicenseStatus(ctx context.Context, id int64, status int16, reason, clientIP string) (*License, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_LICENSE_ID", "license id is required")
	}
	if status != LicenseStatusActive && status != LicenseStatusSuspended && status != LicenseStatusRevoked {
		return nil, kerrors.BadRequest("INVALID_STATUS", "status must be 1 (active), 2 (suspended), or 3 (revoked)")
	}
	lic, err := uc.licenses.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	oldStatus := lic.Status
	lic.Status = status
	updated, err := uc.licenses.Update(ctx, lic)
	if err != nil {
		return nil, err
	}

	action := "restore"
	switch status {
	case LicenseStatusRevoked:
		action = "revoke"
	case LicenseStatusSuspended:
		action = "suspend"
	}
	_, actorUserID := actorFromContext(ctx)
	_ = uc.audits.Create(ctx, &AuditLog{
		TenantID:    updated.TenantID,
		LicenseID:   updated.ID,
		ActorUserID: actorUserID,
		Action:      action,
		IP:          clientIP,
		Detail: map[string]any{
			"old_status": oldStatus,
			"new_status": status,
			"reason":     strings.TrimSpace(reason),
		},
	})
	return updated, nil
}

func (uc *LicenseUsecase) ExportLicenseFile(ctx context.Context, id int64, certAlgOverride, fingerprintOverride, clientIP string) (*ExportLicenseOutput, error) {
	if id <= 0 {
		return nil, kerrors.BadRequest("INVALID_LICENSE_ID", "license id is required")
	}
	lic, err := uc.licenses.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if lic.Status == LicenseStatusRevoked {
		return nil, kerrors.BadRequest("LICENSE_REVOKED", "cannot export revoked license")
	}

	product, err := uc.products.GetByID(ctx, lic.ProductID)
	if err != nil {
		return nil, err
	}
	rawPriv, err := crypto.DecryptBytes(uc.masterKey, product.PrivateKeyEnc)
	if err != nil {
		return nil, kerrors.InternalServer("DECRYPT_KEY_FAILED", err.Error())
	}
	if len(rawPriv) != ed25519.PrivateKeySize {
		return nil, kerrors.InternalServer("INVALID_STORED_KEY", errors.New("corrupted ed25519 private key").Error())
	}

	alg := lic.CertAlg
	if strings.TrimSpace(certAlgOverride) != "" {
		alg = certAlgOverride
	}
	fp := lic.Fingerprint
	if strings.TrimSpace(fingerprintOverride) != "" {
		fp = strings.TrimSpace(fingerprintOverride)
	}

	dataID := strconv.FormatInt(lic.ID, 10)
	if lic.LegacyLicenseID != "" {
		dataID = lic.LegacyLicenseID
	}

	now := time.Now().UTC()
	var (
		content string
		usedAlg string
	)
	if fp != "" {
		productRef := product.LegacyProductID
		if productRef == "" {
			productRef = strconv.FormatInt(product.ID, 10)
		}
		policyID := "policy-" + lic.Kind
		policyName := kindDisplayName(lic.Kind)
		if lic.PlanID != nil && *lic.PlanID > 0 {
			if pl, pErr := uc.plans.GetByID(ctx, *lic.PlanID); pErr == nil && pl != nil {
				policyID = strconv.FormatInt(pl.ID, 10)
				policyName = pl.Name
			}
		}
		statusStr := "ACTIVE"
		if lic.Status == LicenseStatusSuspended {
			statusStr = "SUSPENDED"
		}
		content, usedAlg, err = crypto.SignOfflineMachineFile(alg, ed25519.PrivateKey(rawPriv), crypto.MachineFileInput{
			IssuedAt:    now,
			MachineID:   fmt.Sprintf("mach-%d", lic.ID),
			Fingerprint: fp,
			ProductID:   productRef,
			LicenseID:   dataID,
			LicenseKey:  lic.LicenseKey,
			LicenseName: lic.Name,
			Status:      statusStr,
			Suspended:   lic.Status == LicenseStatusSuspended,
			CreatedAt:   lic.CreatedAt.UTC(),
			ExpiresAt:   lic.ExpiresAt,
			MaxUses:     lic.MaxUses,
			PolicyID:    policyID,
			PolicyName:  policyName,
			Features:    lic.Features,
		}, lic.LicenseKey+fp)
	} else {
		payload := crypto.OfflineLicensePayload{
			Meta: crypto.OfflineLicenseMeta{
				Issued: now,
				Expiry: lic.ExpiresAt,
			},
			Data: crypto.OfflineLicenseData{
				ID:   dataID,
				Type: "licenses",
				Attributes: crypto.OfflineLicenseAttributes{
					Name:        lic.Name,
					Key:         lic.LicenseKey,
					Expiry:      lic.ExpiresAt,
					MaxMachines: lic.MaxMachines,
					MaxUses:     lic.MaxUses,
					Fingerprint: fp,
					Features:    lic.Features,
					Metadata:    lic.Metadata,
					Created:     lic.CreatedAt.UTC(),
					Updated:     lic.UpdatedAt.UTC(),
				},
			},
		}
		content, usedAlg, err = crypto.SignOfflineLicenseFile(alg, ed25519.PrivateKey(rawPriv), payload, lic.LicenseKey)
	}
	if err != nil {
		return nil, kerrors.InternalServer("SIGN_LICENSE_FAILED", err.Error())
	}

	filename := lic.LicenseKey + ".lic"
	if len(lic.LicenseKey) > 64 {
		filename = fmt.Sprintf("license-%d.lic", lic.ID)
	}

	_, actorUserID := actorFromContext(ctx)
	_ = uc.audits.Create(ctx, &AuditLog{
		TenantID:    lic.TenantID,
		LicenseID:   lic.ID,
		ActorUserID: actorUserID,
		Action:      "download_lic",
		IP:          clientIP,
		Detail: map[string]any{
			"license_key": lic.LicenseKey,
			"cert_alg":    usedAlg,
			"fingerprint": fp,
			"mode":        map[bool]string{true: "machine_file", false: "license_file"}[fp != ""],
		},
	})

	return &ExportLicenseOutput{
		LicenseKey: lic.LicenseKey,
		Filename:   filename,
		CertAlg:    usedAlg,
		Content:    content,
	}, nil
}

func (uc *LicenseUsecase) ListCustomerStats(ctx context.Context, page, pageSize int32) ([]*CustomerStat, int32, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	return uc.licenses.ListCustomerStats(ctx, page, pageSize)
}

func (uc *LicenseUsecase) ListUserStats(ctx context.Context) ([]*UserLicenseStat, error) {
	return uc.licenses.ListUserStats(ctx)
}

// === Online Runtime (Keygen LicenseValidationService & Machine Heartbeat aligned) ===

func (uc *LicenseUsecase) validateBaseLicense(ctx context.Context, licenseKey, productSlug string) (*License, *Product, string, string, error) {
	lic, err := uc.licenses.GetByKey(ctx, licenseKey)
	if err != nil {
		if kerrors.IsNotFound(err) {
			return nil, nil, "NOT_FOUND", "does not exist", nil
		}
		return nil, nil, "", "", err
	}
	if lic.Status == LicenseStatusRevoked {
		return lic, nil, "REVOKED", "is revoked", nil
	}
	if lic.Status == LicenseStatusSuspended {
		return lic, nil, "SUSPENDED", "is suspended", nil
	}
	if lic.ExpiresAt != nil && !lic.ExpiresAt.After(time.Now().UTC()) {
		return lic, nil, "EXPIRED", "is expired", nil
	}
	prod, err := uc.products.GetByID(ctx, lic.ProductID)
	if err != nil {
		return lic, nil, "", "", err
	}
	if slug := strings.TrimSpace(productSlug); slug != "" {
		if !strings.EqualFold(prod.Slug, slug) && !strings.EqualFold(prod.LegacyProductID, slug) {
			return lic, prod, "PRODUCT_SCOPE_MISMATCH", "product scope does not match", nil
		}
	}
	return lic, prod, "VALID", "is valid", nil
}

func (uc *LicenseUsecase) ValidateLicense(ctx context.Context, licenseKey, fingerprint, productSlug string) (*ValidateLicenseOutput, error) {
	lic, _, code, msg, err := uc.validateBaseLicense(ctx, licenseKey, productSlug)
	if err != nil {
		return nil, err
	}
	out := &ValidateLicenseOutput{
		Valid:   false,
		Code:    code,
		Message: msg,
	}
	if lic == nil {
		return out, nil
	}
	activeCount, err := uc.machines.CountActiveByLicense(ctx, lic.ID)
	if err != nil {
		return nil, err
	}
	out.LicenseID = lic.ID
	out.Kind = lic.Kind
	out.Licensee = lic.Name
	out.MaxMachines = lic.MaxMachines
	out.ActiveMachines = activeCount
	out.MaxUses = lic.MaxUses
	out.Features = lic.Features
	out.ExpiresAt = lic.ExpiresAt
	if code != "VALID" {
		return out, nil
	}

	if fp := strings.TrimSpace(fingerprint); fp != "" {
		if activeCount == 0 {
			out.Code = "NO_MACHINE"
			out.Message = "fingerprint is not activated (has no associated machine)"
			return out, nil
		}
		m, err := uc.machines.GetByLicenseAndFingerprint(ctx, lic.ID, fp)
		if err != nil {
			return nil, err
		}
		if m == nil || m.Status != MachineStatusActive {
			out.Code = "FINGERPRINT_SCOPE_MISMATCH"
			out.Message = "fingerprint is not activated (does not match any associated machines)"
			return out, nil
		}
	}

	out.Valid = true
	return out, nil
}

func (uc *LicenseUsecase) ActivateMachine(ctx context.Context, in ActivateMachineInput) (*ActivateMachineOutput, error) {
	fp := strings.TrimSpace(in.Fingerprint)
	if fp == "" {
		return &ActivateMachineOutput{
			Activated: false,
			Code:      "FINGERPRINT_SCOPE_REQUIRED",
			Message:   "fingerprint is required",
		}, nil
	}
	lic, _, code, msg, err := uc.validateBaseLicense(ctx, in.LicenseKey, in.ProductSlug)
	if err != nil {
		return nil, err
	}
	if lic == nil || code != "VALID" {
		return &ActivateMachineOutput{
			Activated: false,
			Code:      code,
			Message:   msg,
		}, nil
	}

	existing, err := uc.machines.GetByLicenseAndFingerprint(ctx, lic.ID, fp)
	if err != nil {
		return nil, err
	}
	activeCount, err := uc.machines.CountActiveByLicense(ctx, lic.ID)
	if err != nil {
		return nil, err
	}
	isAlreadyActive := existing != nil && existing.Status == MachineStatusActive
	if !isAlreadyActive && lic.MaxMachines > 0 && activeCount >= lic.MaxMachines {
		return &ActivateMachineOutput{
			Activated:      false,
			Code:           "TOO_MANY_MACHINES",
			Message:        "machine limit exceeded",
			ActiveMachines: activeCount,
			MaxMachines:    lic.MaxMachines,
			Features:       lic.Features,
			ExpiresAt:      lic.ExpiresAt,
		}, nil
	}

	m, err := uc.machines.UpsertActive(ctx, &Machine{
		TenantID:    lic.TenantID,
		LicenseID:   lic.ID,
		Fingerprint: fp,
		Name:        strings.TrimSpace(in.Name),
		Platform:    strings.TrimSpace(in.Platform),
		Arch:        strings.TrimSpace(in.Arch),
		IP:          in.ClientIP,
	})
	if err != nil {
		return nil, err
	}
	if !isAlreadyActive {
		activeCount++
		_ = uc.audits.Create(ctx, &AuditLog{
			TenantID:    lic.TenantID,
			LicenseID:   lic.ID,
			ActorUserID: 0,
			Action:      "activate",
			IP:          in.ClientIP,
			Detail: map[string]any{
				"fingerprint": fp,
				"name":        in.Name,
				"platform":    in.Platform,
				"arch":        in.Arch,
			},
		})
	}

	var offlineCert string
	if in.IssueOfflineCert {
		exported, expErr := uc.ExportLicenseFile(ctx, lic.ID, "", fp, in.ClientIP)
		if expErr == nil && exported != nil {
			offlineCert = exported.Content
		}
	}

	return &ActivateMachineOutput{
		Activated:      true,
		Code:           "VALID",
		Message:        "machine activated",
		Machine:        m,
		ActiveMachines: activeCount,
		MaxMachines:    lic.MaxMachines,
		Features:       lic.Features,
		ExpiresAt:      lic.ExpiresAt,
		OfflineCert:    offlineCert,
	}, nil
}

func (uc *LicenseUsecase) HeartbeatMachine(ctx context.Context, licenseKey, fingerprint, clientIP string) (*HeartbeatOutput, error) {
	now := time.Now().UTC()
	lic, _, code, msg, err := uc.validateBaseLicense(ctx, licenseKey, "")
	if err != nil {
		return nil, err
	}
	if lic == nil || code != "VALID" {
		return &HeartbeatOutput{
			OK:         false,
			Code:       code,
			Message:    msg,
			ServerTime: now,
		}, nil
	}
	m, err := uc.machines.GetByLicenseAndFingerprint(ctx, lic.ID, fingerprint)
	if err != nil {
		return nil, err
	}
	if m == nil || m.Status != MachineStatusActive {
		return &HeartbeatOutput{
			OK:         false,
			Code:       "FINGERPRINT_SCOPE_MISMATCH",
			Message:    "machine is not activated",
			ServerTime: now,
		}, nil
	}
	if err := uc.machines.TouchHeartbeat(ctx, m.ID, clientIP, now); err != nil {
		return nil, err
	}
	return &HeartbeatOutput{
		OK:         true,
		Code:       "VALID",
		Message:    "heartbeat acknowledged",
		ServerTime: now,
		ExpiresAt:  lic.ExpiresAt,
	}, nil
}

func (uc *LicenseUsecase) DeactivateMachine(ctx context.Context, licenseKey, fingerprint, clientIP string) (bool, string, error) {
	lic, err := uc.licenses.GetByKey(ctx, licenseKey)
	if err != nil {
		if kerrors.IsNotFound(err) {
			return false, "license not found", nil
		}
		return false, "", err
	}
	m, err := uc.machines.DeactivateByLicenseAndFingerprint(ctx, lic.ID, fingerprint)
	if err != nil {
		return false, "", err
	}
	if m == nil {
		return false, "machine not found", nil
	}
	_ = uc.audits.Create(ctx, &AuditLog{
		TenantID:    lic.TenantID,
		LicenseID:   lic.ID,
		ActorUserID: 0,
		Action:      "deactivate",
		IP:          clientIP,
		Detail: map[string]any{
			"fingerprint": m.Fingerprint,
			"name":        m.Name,
		},
	})
	return true, "machine deactivated", nil
}

func (uc *LicenseUsecase) ListMachines(ctx context.Context, filter ListMachinesFilter) ([]*Machine, int32, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 200 {
		filter.PageSize = 50
	}
	return uc.machines.List(ctx, filter)
}

func (uc *LicenseUsecase) AdminDeactivateMachine(ctx context.Context, id int64, clientIP string) error {
	if id <= 0 {
		return kerrors.BadRequest("INVALID_MACHINE_ID", "machine id is required")
	}
	m, err := uc.machines.DeactivateByID(ctx, id)
	if err != nil {
		return err
	}
	_, actorUserID := actorFromContext(ctx)
	_ = uc.audits.Create(ctx, &AuditLog{
		TenantID:    m.TenantID,
		LicenseID:   m.LicenseID,
		ActorUserID: actorUserID,
		Action:      "deactivate",
		IP:          clientIP,
		Detail: map[string]any{
			"machine_id":  m.ID,
			"fingerprint": m.Fingerprint,
			"name":        m.Name,
		},
	})
	return nil
}

// === Audit ===

func (uc *LicenseUsecase) ListAuditLogs(ctx context.Context, filter ListAuditLogsFilter) ([]*AuditLog, int32, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 200 {
		filter.PageSize = 20
	}
	return uc.audits.List(ctx, filter)
}

func kindDisplayName(kind string) string {
	switch kind {
	case "trial":
		return "试用授权"
	case "subscription":
		return "期限授权"
	case "usage":
		return "按件授权"
	case "perpetual":
		return "永久授权"
	default:
		return kind
	}
}

func isValidKind(kind string) bool {
	switch kind {
	case "trial", "subscription", "usage", "perpetual":
		return true
	default:
		return false
	}
}
