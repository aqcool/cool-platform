package delivery

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/biz"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
	"github.com/aqcool/cool-platform/app/message/internal/infra/email"
	"github.com/aqcool/cool-platform/app/message/internal/infra/sms"
	pkgMiddleware "github.com/aqcool/cool-platform/pkg/middleware"
)

type stubSendLogRepo struct {
	incrementRetryCalled int
	incrementRetryErr    error
	markSendingCalled    int
	markSuccessCalled    int
	markFailedCalled     int
	markFailedErr        error
	lastFailedMsg        string
	deletedBefore        time.Time
	deleteSkippedScope   bool
}

func (s *stubSendLogRepo) Create(context.Context, *ent.SendLog) (*ent.SendLog, error) {
	return nil, nil
}
func (s *stubSendLogRepo) Update(context.Context, *ent.SendLog) (*ent.SendLog, error) {
	return nil, nil
}
func (s *stubSendLogRepo) FindByID(context.Context, int64) (*ent.SendLog, error) { return nil, nil }
func (s *stubSendLogRepo) List(context.Context, int64, ...biz.ListOption) ([]*ent.SendLog, int32, error) {
	return nil, 0, nil
}
func (s *stubSendLogRepo) GetPending(context.Context, int) ([]*ent.SendLog, error) { return nil, nil }
func (s *stubSendLogRepo) MarkAsSending(context.Context, int64) error {
	s.markSendingCalled++
	return nil
}
func (s *stubSendLogRepo) MarkAsSuccess(context.Context, int64, string) error {
	s.markSuccessCalled++
	return nil
}
func (s *stubSendLogRepo) MarkAsFailed(_ context.Context, _ int64, msg string) error {
	s.markFailedCalled++
	s.lastFailedMsg = msg
	return s.markFailedErr
}
func (s *stubSendLogRepo) IncrementRetry(context.Context, int64) error {
	s.incrementRetryCalled++
	return s.incrementRetryErr
}
func (s *stubSendLogRepo) DeleteOlderThan(ctx context.Context, before time.Time) (int64, error) {
	s.deletedBefore = before
	s.deleteSkippedScope = pkgMiddleware.IsTenantScopeSkipped(ctx)
	return 5, nil
}

type stubVerificationCodeRepo struct {
	deleteExpiredCalled bool
	deleteSkippedScope  bool
}

func (s *stubVerificationCodeRepo) Create(context.Context, *ent.VerificationCode) (*ent.VerificationCode, error) {
	return nil, nil
}
func (s *stubVerificationCodeRepo) FindByTarget(context.Context, int64, string, string) (*ent.VerificationCode, error) {
	return nil, nil
}
func (s *stubVerificationCodeRepo) MarkAsUsed(context.Context, int64) error { return nil }
func (s *stubVerificationCodeRepo) DeleteExpired(ctx context.Context) error {
	s.deleteExpiredCalled = true
	s.deleteSkippedScope = pkgMiddleware.IsTenantScopeSkipped(ctx)
	return nil
}

type stubEmailProvider struct {
	err error
}

func (p *stubEmailProvider) Send(context.Context, *email.Email) error        { return p.err }
func (p *stubEmailProvider) SendBatch(context.Context, []*email.Email) error { return p.err }
func (p *stubEmailProvider) GetProviderName() string                         { return "stub" }

type stubSMSProvider struct {
	err error
}

func (p *stubSMSProvider) Send(context.Context, *sms.SMS) error        { return p.err }
func (p *stubSMSProvider) SendBatch(context.Context, []*sms.SMS) error { return p.err }
func (p *stubSMSProvider) SendTemplate(context.Context, []string, string, map[string]string) error {
	return p.err
}
func (p *stubSMSProvider) GetProviderName() string { return "stub" }

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestDeliveryWorker_ExecuteNotificationTask_NilSocketIO(t *testing.T) {
	worker := NewDeliveryWorker(nil, nil, nil, nil, nil, nil, discardLogger())
	err := worker.ExecuteNotificationTask(context.Background(), NotificationTaskPayload{
		NotificationID: 1,
		UserID:         100,
		Title:          "t",
		Content:        "c",
	})
	if err == nil {
		t.Fatal("expected error when socketio server is nil, got nil")
	}
}

func TestDeliveryWorker_ExecuteEmailTask_RetryAndFailure(t *testing.T) {
	sendLogRepo := &stubSendLogRepo{
		incrementRetryErr: errors.New("retry db err"),
		markFailedErr:     errors.New("mark failed db err"),
	}
	emailMgr := email.NewManager()
	emailMgr.RegisterProvider("stub", &stubEmailProvider{err: errors.New("smtp down")})

	worker := NewDeliveryWorker(emailMgr, nil, sendLogRepo, nil, nil, nil, discardLogger())
	err := worker.ExecuteEmailTask(context.Background(), EmailTaskPayload{
		SendLogID: 11,
		To:        []string{"a@example.com"},
		Subject:   "hi",
		Content:   "body",
	}, 2)
	if err == nil {
		t.Fatal("expected email send error, got nil")
	}
	if sendLogRepo.incrementRetryCalled != 1 {
		t.Fatalf("expected IncrementRetry called once, got %d", sendLogRepo.incrementRetryCalled)
	}
	if sendLogRepo.markSendingCalled != 1 {
		t.Fatalf("expected MarkAsSending called once, got %d", sendLogRepo.markSendingCalled)
	}
	if sendLogRepo.markFailedCalled != 1 {
		t.Fatalf("expected MarkAsFailed called once, got %d", sendLogRepo.markFailedCalled)
	}
}

func TestDeliveryWorker_ExecuteSmsTask_Success(t *testing.T) {
	sendLogRepo := &stubSendLogRepo{}
	smsMgr := sms.NewManager()
	smsMgr.RegisterProvider("stub", &stubSMSProvider{})

	worker := NewDeliveryWorker(nil, smsMgr, sendLogRepo, nil, nil, nil, discardLogger())
	err := worker.ExecuteSmsTask(context.Background(), SMSTaskPayload{
		SendLogID: 22,
		Phones:    []string{"13800138000"},
		Content:   "code 123456",
	}, 0)
	if err != nil {
		t.Fatalf("unexpected sms error: %v", err)
	}
	if sendLogRepo.markSendingCalled != 1 || sendLogRepo.markSuccessCalled != 1 {
		t.Fatalf("expected MarkAsSending=1 and MarkAsSuccess=1, got sending=%d success=%d",
			sendLogRepo.markSendingCalled, sendLogRepo.markSuccessCalled)
	}
}

func TestDeliveryWorker_CleanupExpiredRecords(t *testing.T) {
	sendLogRepo := &stubSendLogRepo{}
	verificationRepo := &stubVerificationCodeRepo{}

	worker := NewDeliveryWorker(nil, nil, sendLogRepo, nil, verificationRepo, nil, discardLogger())
	if err := worker.CleanupExpiredRecords(context.Background()); err != nil {
		t.Fatalf("unexpected cleanup error: %v", err)
	}
	if !sendLogRepo.deleteSkippedScope || !verificationRepo.deleteSkippedScope {
		t.Fatal("expected cleanup methods to run with SkipTenantScope")
	}
	if !verificationRepo.deleteExpiredCalled {
		t.Fatal("expected DeleteExpired to be called")
	}
	if time.Since(sendLogRepo.deletedBefore) < 29*24*time.Hour {
		t.Fatalf("expected send log cleanup cutoff around 30 days ago, got %v", sendLogRepo.deletedBefore)
	}
}
