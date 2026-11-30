package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent/verificationcode"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/yitter/idgenerator-go/idgen"
)

// verificationCodeRepo implements biz.VerificationCodeRepo.
type verificationCodeRepo struct {
	data *Data
	log  *log.Helper
}

// NewVerificationCodeRepo creates a new VerificationCodeRepo.
func NewVerificationCodeRepo(data *Data, logger log.Logger) biz.VerificationCodeRepo {
	return &verificationCodeRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

// Create creates a new verification code.
func (r *verificationCodeRepo) Create(ctx context.Context, vc *ent.VerificationCode) (*ent.VerificationCode, error) {
	po, err := r.data.db.VerificationCode.Create().
		SetID(idgen.NextId()).
		SetTenantID(vc.TenantID).
		SetChannel(vc.Channel).
		SetTarget(vc.Target).
		SetCode(vc.Code).
		SetPurpose(vc.Purpose).
		SetUsed(vc.Used).
		SetExpiresAt(vc.ExpiresAt).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return po, nil
}

// FindByTarget finds a verification code by target.
func (r *verificationCodeRepo) FindByTarget(ctx context.Context, tenantID int64, target, purpose string) (*ent.VerificationCode, error) {
	po, err := r.data.db.VerificationCode.Query().
		Where(
			verificationcode.TenantIDEQ(tenantID),
			verificationcode.TargetEQ(target),
			verificationcode.PurposeEQ(purpose),
			verificationcode.UsedEQ(false),
			verificationcode.ExpiresAtGT(time.Now()),
		).
		Order(verificationcode.ByCreatedAt(sql.OrderDesc())).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrVerificationCodeExpired
		}
		return nil, err
	}
	return po, nil
}

// MarkAsUsed marks a verification code as used.
func (r *verificationCodeRepo) MarkAsUsed(ctx context.Context, id int64) error {
	return r.data.db.VerificationCode.UpdateOneID(id).
		SetUsed(true).
		Exec(ctx)
}

// DeleteExpired deletes expired verification codes.
func (r *verificationCodeRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.data.db.VerificationCode.Delete().
		Where(verificationcode.ExpiresAtLT(time.Now())).
		Exec(ctx)
	return err
}

// convertVerificationCode converts an ent.VerificationCode to biz.VerificationCode.
