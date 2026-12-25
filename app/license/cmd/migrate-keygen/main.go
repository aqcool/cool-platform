package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/license"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/migrate"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/product"
	"github.com/aqcool/cool-platform/app/license/internal/infra/crypto"
	_ "github.com/lib/pq"
	"github.com/yitter/idgenerator-go/idgen"
)

// MigrationPayload 描述从旧 Keygen 导出的一次性迁移 JSON 结构。
type MigrationPayload struct {
	TenantID        int64              `json:"tenant_id"`
	LegacyAccountID string             `json:"legacy_account_id"`
	Ed25519PrivKey  string             `json:"ed25519_private_key"`
	Products        []MigrationProduct `json:"products"`
}

type MigrationProduct struct {
	Name            string             `json:"name"`
	Slug            string             `json:"slug"`
	LegacyProductID string             `json:"legacy_product_id"`
	Ed25519PrivKey  string             `json:"ed25519_private_key,omitempty"`
	Plans           []MigrationPlan    `json:"plans"`
	Licenses        []MigrationLicense `json:"licenses"`
}

type MigrationPlan struct {
	Name         string   `json:"name"`
	Kind         string   `json:"kind"`
	DurationDays int32    `json:"duration_days"`
	MaxMachines  int32    `json:"max_machines"`
	MaxUses      int32    `json:"max_uses"`
	Features     []string `json:"features"`
	PriceCents   int32    `json:"price_cents"`
}

type MigrationLicense struct {
	TenantID        int64          `json:"tenant_id"`
	LicenseKey      string         `json:"license_key"`
	Kind            string         `json:"kind"`
	Name            string         `json:"name"`
	CustomerEmail   string         `json:"customer_email"`
	Status          int16          `json:"status"`
	MaxMachines     int32          `json:"max_machines"`
	MaxUses         int32          `json:"max_uses"`
	Features        []string       `json:"features"`
	Fingerprint     string         `json:"fingerprint"`
	CertAlg         string         `json:"cert_alg"`
	LegacyLicenseID string         `json:"legacy_license_id"`
	ExpiresAt       *time.Time     `json:"expires_at"`
	Metadata        map[string]any `json:"metadata"`
}

func main() {
	var (
		dsn       = flag.String("dsn", "", "PostgreSQL DSN for license database")
		filePath  = flag.String("file", "", "Path to Keygen export JSON file")
		masterKey = flag.String("master-key", os.Getenv("LICENSE_MASTER_KEY"), "32-byte LICENSE_MASTER_KEY")
		dryRun    = flag.Bool("dry-run", false, "Validate input and keys without writing to DB")
	)
	flag.Parse()

	if *filePath == "" {
		log.Fatal("-file is required")
	}
	parsedMaster, err := crypto.ParseMasterKey(*masterKey)
	if err != nil {
		log.Fatalf("invalid master key: %v", err)
	}

	raw, err := os.ReadFile(*filePath)
	if err != nil {
		log.Fatalf("read migration file: %v", err)
	}
	var payload MigrationPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		log.Fatalf("parse migration json: %v", err)
	}

	// 预先校验私钥解析与加密
	for _, prod := range payload.Products {
		privInput := prod.Ed25519PrivKey
		if privInput == "" {
			privInput = payload.Ed25519PrivKey
		}
		_, pubHex, err := crypto.ParseEd25519PrivateKey(privInput)
		if err != nil {
			log.Fatalf("product %s invalid ed25519 private key: %v", prod.Slug, err)
		}
		log.Printf("validated product=%s pubkey=%s plans=%d licenses=%d", prod.Slug, pubHex, len(prod.Plans), len(prod.Licenses))
	}
	if *dryRun {
		log.Println("dry-run validation succeeded")
		return
	}
	if *dsn == "" {
		log.Fatal("-dsn is required when not using -dry-run")
	}

	idgen.SetIdGenerator(idgen.NewIdGeneratorOptions(3))
	drv, err := sql.Open("postgres", *dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	client := ent.NewClient(ent.Driver(drv))
	defer client.Close()

	ctx := context.Background()
	if err := client.Schema.Create(ctx, migrate.WithForeignKeys(true)); err != nil {
		log.Fatalf("schema create: %v", err)
	}

	for _, prod := range payload.Products {
		privInput := prod.Ed25519PrivKey
		if privInput == "" {
			privInput = payload.Ed25519PrivKey
		}
		privKey, pubHex, err := crypto.ParseEd25519PrivateKey(privInput)
		if err != nil {
			log.Fatalf("parse key for %s: %v", prod.Slug, err)
		}
		encPriv, err := crypto.EncryptBytes(parsedMaster, privKey)
		if err != nil {
			log.Fatalf("encrypt key for %s: %v", prod.Slug, err)
		}

		pRow, err := client.Product.Query().
			Where(product.TenantIDEQ(payload.TenantID), product.SlugEQ(prod.Slug), product.DeletedAtIsNil()).
			Only(ctx)
		if ent.IsNotFound(err) {
			b := client.Product.Create().
				SetID(idgen.NextId()).
				SetTenantID(payload.TenantID).
				SetName(prod.Name).
				SetSlug(prod.Slug).
				SetSigningAlg("ed25519").
				SetPublicKey(pubHex).
				SetPrivateKeyEnc(encPriv).
				SetStatus(1)
			if payload.LegacyAccountID != "" {
				b.SetLegacyAccountID(payload.LegacyAccountID)
			}
			if prod.LegacyProductID != "" {
				b.SetLegacyProductID(prod.LegacyProductID)
			}
			pRow, err = b.Save(ctx)
			if err != nil {
				log.Fatalf("create product %s: %v", prod.Slug, err)
			}
			log.Printf("created product %s (id=%d)", prod.Slug, pRow.ID)
		} else if err != nil {
			log.Fatalf("query product %s: %v", prod.Slug, err)
		}

		for _, pl := range prod.Plans {
			features := pl.Features
			if features == nil {
				features = []string{}
			}
			_, err := client.Plan.Create().
				SetID(idgen.NextId()).
				SetTenantID(payload.TenantID).
				SetProductID(pRow.ID).
				SetName(pl.Name).
				SetKind(pl.Kind).
				SetDurationDays(pl.DurationDays).
				SetMaxMachines(pl.MaxMachines).
				SetMaxUses(pl.MaxUses).
				SetFeatures(features).
				SetPriceCents(pl.PriceCents).
				SetStatus(1).
				Save(ctx)
			if err != nil {
				log.Printf("skip/warn plan %s: %v", pl.Name, err)
			}
		}

		for _, lic := range prod.Licenses {
			exists, err := client.License.Query().Where(license.LicenseKeyEQ(lic.LicenseKey)).Exist(ctx)
			if err != nil {
				log.Fatalf("check license %s: %v", lic.LicenseKey, err)
			}
			if exists {
				log.Printf("skip existing license %s", lic.LicenseKey)
				continue
			}
			alg, err := crypto.NormalizeCertAlg(lic.CertAlg)
			if err != nil {
				alg = crypto.AlgBase64Ed25519
			}
			status := lic.Status
			if status == 0 {
				status = 1
			}
			features := lic.Features
			if features == nil {
				features = []string{}
			}
			meta := lic.Metadata
			if meta == nil {
				meta = map[string]any{}
			}
			licTenantID := lic.TenantID
			if licTenantID <= 0 {
				licTenantID = payload.TenantID
			}
			licID := idgen.NextId()
			b := client.License.Create().
				SetID(licID).
				SetTenantID(licTenantID).
				SetProductID(pRow.ID).
				SetLicenseKey(lic.LicenseKey).
				SetKind(lic.Kind).
				SetName(lic.Name).
				SetCustomerEmail(lic.CustomerEmail).
				SetStatus(status).
				SetMaxMachines(lic.MaxMachines).
				SetMaxUses(lic.MaxUses).
				SetFeatures(features).
				SetFingerprint(lic.Fingerprint).
				SetCertAlg(alg).
				SetNillableExpiresAt(lic.ExpiresAt).
				SetMetadata(meta)
			if lic.LegacyLicenseID != "" {
				b.SetLegacyLicenseID(lic.LegacyLicenseID)
			}
			if _, err := b.Save(ctx); err != nil {
				log.Fatalf("create license %s: %v", lic.LicenseKey, err)
			}
			_, _ = client.AuditLog.Create().
				SetID(idgen.NextId()).
				SetTenantID(licTenantID).
				SetLicenseID(licID).
				SetActorUserID(0).
				SetAction("migrate").
				SetIP("127.0.0.1").
				SetDetail(map[string]any{
					"legacy_license_id": lic.LegacyLicenseID,
					"license_key":       lic.LicenseKey,
				}).
				Save(ctx)
			fmt.Printf("migrated license %s -> id=%d\n", lic.LicenseKey, licID)
		}
	}
	log.Println("migration completed")
}
