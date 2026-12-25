package data

import (
	"context"
	"strings"
	"time"

	"github.com/aqcool/cool-platform/app/license/internal/biz"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/license"
	"github.com/aqcool/cool-platform/app/license/internal/data/ent/machine"
	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/yitter/idgenerator-go/idgen"
)

type machineRepo struct {
	data *Data
}

func NewMachineRepo(data *Data) biz.MachineRepo {
	return &machineRepo{data: data}
}

func (r *machineRepo) List(ctx context.Context, filter biz.ListMachinesFilter) ([]*biz.Machine, int32, error) {
	q := r.data.db.Machine.Query().Where(machine.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(machine.TenantIDEQ(tid))
	}
	if filter.LicenseID > 0 {
		q = q.Where(machine.LicenseIDEQ(filter.LicenseID))
	}
	if filter.ProductID > 0 {
		q = q.Where(machine.HasLicenseWith(license.ProductIDEQ(filter.ProductID)))
	}
	if filter.Status > 0 {
		q = q.Where(machine.StatusEQ(filter.Status))
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	offset := int((filter.Page - 1) * filter.PageSize)
	rows, err := q.WithLicense().
		Order(ent.Desc(machine.FieldUpdatedAt)).
		Offset(offset).
		Limit(int(filter.PageSize)).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]*biz.Machine, 0, len(rows))
	for _, row := range rows {
		out = append(out, toBizMachine(row))
	}
	return out, int32(total), nil
}

func (r *machineRepo) GetByID(ctx context.Context, id int64) (*biz.Machine, error) {
	q := r.data.db.Machine.Query().Where(machine.IDEQ(id), machine.DeletedAtIsNil())
	if tid, scoped := tenantScope(ctx); scoped {
		q = q.Where(machine.TenantIDEQ(tid))
	}
	row, err := q.WithLicense().Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, kerrors.NotFound("MACHINE_NOT_FOUND", "machine not found")
		}
		return nil, err
	}
	return toBizMachine(row), nil
}

func (r *machineRepo) GetByLicenseAndFingerprint(ctx context.Context, licenseID int64, fingerprint string) (*biz.Machine, error) {
	row, err := r.data.db.Machine.Query().
		Where(
			machine.LicenseIDEQ(licenseID),
			machine.FingerprintEqualFold(strings.TrimSpace(fingerprint)),
			machine.DeletedAtIsNil(),
		).
		WithLicense().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return toBizMachine(row), nil
}

func (r *machineRepo) CountActiveByLicense(ctx context.Context, licenseID int64) (int32, error) {
	n, err := r.data.db.Machine.Query().
		Where(
			machine.LicenseIDEQ(licenseID),
			machine.StatusEQ(biz.MachineStatusActive),
			machine.DeletedAtIsNil(),
		).
		Count(ctx)
	return int32(n), err
}

func (r *machineRepo) UpsertActive(ctx context.Context, m *biz.Machine) (*biz.Machine, error) {
	now := time.Now().UTC()
	existing, err := r.GetByLicenseAndFingerprint(ctx, m.LicenseID, m.Fingerprint)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		b := r.data.db.Machine.UpdateOneID(existing.ID).
			SetStatus(biz.MachineStatusActive).
			SetIP(m.IP).
			SetLastHeartbeatAt(now)
		if m.Name != "" {
			b.SetName(m.Name)
		}
		if m.Platform != "" {
			b.SetPlatform(m.Platform)
		}
		if m.Arch != "" {
			b.SetArch(m.Arch)
		}
		if _, err := b.Save(ctx); err != nil {
			return nil, err
		}
		return r.GetByLicenseAndFingerprint(ctx, m.LicenseID, m.Fingerprint)
	}

	id := m.ID
	if id == 0 {
		id = idgen.NextId()
	}
	row, err := r.data.db.Machine.Create().
		SetID(id).
		SetTenantID(m.TenantID).
		SetLicenseID(m.LicenseID).
		SetFingerprint(strings.TrimSpace(m.Fingerprint)).
		SetName(m.Name).
		SetPlatform(m.Platform).
		SetArch(m.Arch).
		SetIP(m.IP).
		SetStatus(biz.MachineStatusActive).
		SetLastHeartbeatAt(now).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toBizMachine(row), nil
}

func (r *machineRepo) TouchHeartbeat(ctx context.Context, id int64, ip string, now time.Time) error {
	b := r.data.db.Machine.UpdateOneID(id).SetLastHeartbeatAt(now)
	if ip != "" {
		b.SetIP(ip)
	}
	_, err := b.Save(ctx)
	return err
}

func (r *machineRepo) DeactivateByID(ctx context.Context, id int64) (*biz.Machine, error) {
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := r.data.db.Machine.UpdateOneID(existing.ID).
		SetStatus(biz.MachineStatusDeactivated).
		Save(ctx); err != nil {
		return nil, err
	}
	existing.Status = biz.MachineStatusDeactivated
	return existing, nil
}

func (r *machineRepo) DeactivateByLicenseAndFingerprint(ctx context.Context, licenseID int64, fingerprint string) (*biz.Machine, error) {
	existing, err := r.GetByLicenseAndFingerprint(ctx, licenseID, fingerprint)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, nil
	}
	if _, err := r.data.db.Machine.UpdateOneID(existing.ID).
		SetStatus(biz.MachineStatusDeactivated).
		Save(ctx); err != nil {
		return nil, err
	}
	existing.Status = biz.MachineStatusDeactivated
	return existing, nil
}

func toBizMachine(row *ent.Machine) *biz.Machine {
	out := &biz.Machine{
		ID:              row.ID,
		TenantID:        row.TenantID,
		LicenseID:       row.LicenseID,
		Fingerprint:     row.Fingerprint,
		Name:            row.Name,
		Platform:        row.Platform,
		Arch:            row.Arch,
		IP:              row.IP,
		Status:          row.Status,
		LastHeartbeatAt: row.LastHeartbeatAt,
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
	if row.Edges.License != nil {
		out.LicenseKey = row.Edges.License.LicenseKey
		out.LicenseName = row.Edges.License.Name
	}
	return out
}
