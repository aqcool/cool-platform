package server

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"github.com/aqcool/cool-platform/app/message/internal/conf"
	hatchetclient "github.com/hatchet-dev/hatchet/pkg/client"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
)

type hatchetTaskResult struct {
	Success bool `json:"success"`
}

// HatchetRuntime owns the message service worker and implements the business dispatcher port.
type HatchetRuntime struct {
	enabled          bool
	worker           *hatchet.Worker
	emailTask        *hatchet.StandaloneTask
	smsTask          *hatchet.StandaloneTask
	notificationTask *hatchet.StandaloneTask
	log              *slog.Logger

	mu     sync.Mutex
	cancel context.CancelFunc
}

// NewHatchetRuntime creates Hatchet task declarations and their worker.
func NewHatchetRuntime(
	cfg *conf.Hatchet,
	deliveryWorker *deliverybiz.DeliveryWorker,
	logger *slog.Logger,
) (*HatchetRuntime, error) {
	runtime := &HatchetRuntime{log: logger}
	if cfg == nil {
		return runtime, nil
	}

	token := resolveHatchetToken(cfg.APIToken)
	if !cfg.Enabled && token == "" {
		return runtime, nil
	}
	if token == "" {
		return nil, fmt.Errorf("hatchet is enabled but HATCHET_CLIENT_TOKEN is empty")
	}

	options := []hatchetclient.ClientOpt{hatchetclient.WithToken(token)}
	if cfg.Namespace != "" {
		options = append(options, hatchetclient.WithNamespace(cfg.Namespace))
	}
	if cfg.GRPCAddress != "" {
		host, port, err := splitHostPort(cfg.GRPCAddress)
		if err != nil {
			return nil, err
		}
		options = append(options, hatchetclient.WithHostPort(host, port))
	}

	client, err := hatchet.NewClient(options...)
	if err != nil {
		return nil, fmt.Errorf("create Hatchet client: %w", err)
	}

	workerCfg := cfg.Worker
	if workerCfg == nil {
		workerCfg = conf.DefaultHatchetConfig().Worker
	}
	retries := workerCfg.MaxRetry
	if retries <= 0 {
		retries = 3
	}
	timeout := time.Duration(workerCfg.Timeout) * time.Second
	if timeout <= 0 {
		timeout = time.Minute
	}

	runtime.emailTask = client.NewStandaloneTask(
		"email-send",
		func(ctx hatchet.Context, input deliverybiz.EmailTaskPayload) (*hatchetTaskResult, error) {
			if err := deliveryWorker.ExecuteEmailTask(ctx, input, ctx.RetryCount()); err != nil {
				return nil, err
			}
			return &hatchetTaskResult{Success: true}, nil
		},
		hatchet.WithRetries(retries),
		hatchet.WithRetryBackoff(2, 60),
		hatchet.WithExecutionTimeout(timeout),
	)

	runtime.smsTask = client.NewStandaloneTask(
		"sms-send",
		func(ctx hatchet.Context, input deliverybiz.SMSTaskPayload) (*hatchetTaskResult, error) {
			if err := deliveryWorker.ExecuteSmsTask(ctx, input, ctx.RetryCount()); err != nil {
				return nil, err
			}
			return &hatchetTaskResult{Success: true}, nil
		},
		hatchet.WithRetries(retries),
		hatchet.WithRetryBackoff(2, 60),
		hatchet.WithExecutionTimeout(timeout),
	)

	runtime.notificationTask = client.NewStandaloneTask(
		"notification-push",
		func(ctx hatchet.Context, input deliverybiz.NotificationTaskPayload) (*hatchetTaskResult, error) {
			if err := deliveryWorker.ExecuteNotificationTask(ctx, input); err != nil {
				return nil, err
			}
			return &hatchetTaskResult{Success: true}, nil
		},
		hatchet.WithRetries(retries),
		hatchet.WithExecutionTimeout(timeout),
	)

	cleanupLogsTask := client.NewStandaloneTask(
		"cleanup-send-logs",
		func(ctx hatchet.Context, _ struct{}) (*hatchetTaskResult, error) {
			_, err := deliveryWorker.CleanupExpiredSendLogs(ctx)
			return &hatchetTaskResult{Success: err == nil}, err
		},
		hatchet.WithCron("0 2 * * *"),
		hatchet.WithExecutionTimeout(timeout),
	)
	cleanupCodesTask := client.NewStandaloneTask(
		"cleanup-verification-codes",
		func(ctx hatchet.Context, _ struct{}) (*hatchetTaskResult, error) {
			err := deliveryWorker.CleanupExpiredVerificationCodes(ctx)
			return &hatchetTaskResult{Success: err == nil}, err
		},
		hatchet.WithCron("0 * * * *"),
		hatchet.WithExecutionTimeout(timeout),
	)

	slots := workerCfg.Concurrency
	if slots <= 0 {
		slots = 10
	}
	worker, err := client.NewWorker(
		"message-worker",
		hatchet.WithWorkflows(
			runtime.emailTask,
			runtime.smsTask,
			runtime.notificationTask,
			cleanupLogsTask,
			cleanupCodesTask,
		),
		hatchet.WithSlots(slots),
	)
	if err != nil {
		return nil, fmt.Errorf("create Hatchet worker: %w", err)
	}

	runtime.enabled = true
	runtime.worker = worker
	return runtime, nil
}

// NewTaskDispatcher exposes Hatchet through the business dispatcher port.
func NewTaskDispatcher(runtime *HatchetRuntime) deliverybiz.TaskDispatcher {
	return runtime
}

func (r *HatchetRuntime) EnqueueEmail(ctx context.Context, payload deliverybiz.EmailTaskPayload) error {
	if !r.enabled || r.emailTask == nil {
		return deliverybiz.ErrTaskDispatcherUnavailable
	}
	_, err := r.emailTask.RunNoWait(ctx, payload, hatchet.WithRunMetadata(taskMetadata(payload.TenantID)))
	return err
}

func (r *HatchetRuntime) EnqueueSMS(ctx context.Context, payload deliverybiz.SMSTaskPayload) error {
	if !r.enabled || r.smsTask == nil {
		return deliverybiz.ErrTaskDispatcherUnavailable
	}
	_, err := r.smsTask.RunNoWait(ctx, payload, hatchet.WithRunMetadata(taskMetadata(payload.TenantID)))
	return err
}

func (r *HatchetRuntime) EnqueueNotification(ctx context.Context, payload deliverybiz.NotificationTaskPayload) error {
	if !r.enabled || r.notificationTask == nil {
		return deliverybiz.ErrTaskDispatcherUnavailable
	}
	_, err := r.notificationTask.RunNoWait(ctx, payload, hatchet.WithRunMetadata(taskMetadata(payload.TenantID)))
	return err
}

// Start implements the Kratos server lifecycle.
func (r *HatchetRuntime) Start(ctx context.Context) error {
	r.mu.Lock()
	runCtx, cancel := context.WithCancel(ctx)
	r.cancel = cancel
	r.mu.Unlock()

	if !r.enabled {
		r.log.Info("Hatchet worker disabled")
		<-runCtx.Done()
		return nil
	}
	r.log.Info("starting Hatchet worker")
	return r.worker.StartBlocking(runCtx)
}

// Stop implements the Kratos server lifecycle.
func (r *HatchetRuntime) Stop(context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
		r.cancel = nil
	}
	return nil
}

func resolveHatchetToken(configured string) string {
	if token := os.Getenv("HATCHET_CLIENT_TOKEN"); token != "" {
		return token
	}
	if strings.HasPrefix(configured, "${") {
		return ""
	}
	return configured
}

func splitHostPort(address string) (string, int, error) {
	index := strings.LastIndex(address, ":")
	if index <= 0 || index == len(address)-1 {
		return "", 0, fmt.Errorf("invalid Hatchet gRPC address %q", address)
	}
	port, err := strconv.Atoi(address[index+1:])
	if err != nil {
		return "", 0, fmt.Errorf("invalid Hatchet gRPC address %q: %w", address, err)
	}
	return address[:index], port, nil
}

func taskMetadata(tenantID int64) map[string]string {
	if tenantID == 0 {
		return nil
	}
	return map[string]string{"tenant_id": strconv.FormatInt(tenantID, 10)}
}
