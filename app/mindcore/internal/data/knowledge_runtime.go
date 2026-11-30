package data

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	knowledgebiz "github.com/aqcool/cool-platform/app/mindcore/internal/biz/knowledge"
	"github.com/aqcool/cool-platform/app/mindcore/internal/conf"
	"github.com/google/uuid"
	hatchetclient "github.com/hatchet-dev/hatchet/pkg/client"
	hatchet "github.com/hatchet-dev/hatchet/sdks/go"
)

const (
	knowledgeIngestionWorkflow   = "knowledge-ingestion"
	localIngestionMaxConcurrency = 4
)

type knowledgeIngestionDispatcher struct {
	enabled    bool
	client     *hatchet.Client
	processor  *knowledgeIngestionProcessor
	sem        chan struct{}
	timeout    time.Duration
	stopCtx    context.Context
	stopCancel context.CancelFunc
	log        *slog.Logger
}

type knowledgeIngestionTaskResult struct {
	Operation   knowledgebiz.KnowledgeIngestionOperation `json:"operation"`
	KnowledgeID int64                                    `json:"knowledge_id"`
	ItemID      int64                                    `json:"item_id,omitempty"`
	ChunkID     int64                                    `json:"chunk_id,omitempty"`
}

// NewKnowledgeIngestionDispatcher starts both sides of the Hatchet contract:
// the producer used by the usecase and the worker executing the same workflow.
// Hatchet remains the sole owner of task state, retries and run history.
func NewKnowledgeIngestionDispatcher(
	cfg *conf.Hatchet,
	processor *knowledgeIngestionProcessor,
	logger *slog.Logger,
) (knowledgebiz.KnowledgeIngestionDispatcher, func(), error) {
	workerConfig := conf.DefaultHatchetConfig().Worker
	if cfg != nil && cfg.Worker != nil {
		workerConfig = cfg.Worker
	}
	timeoutSeconds := workerConfig.Timeout
	if timeoutSeconds <= 0 {
		timeoutSeconds = 300
	}
	stopCtx, stopCancel := context.WithCancel(context.Background())
	d := &knowledgeIngestionDispatcher{
		processor:  processor,
		sem:        make(chan struct{}, localIngestionMaxConcurrency),
		timeout:    time.Duration(timeoutSeconds) * time.Second,
		stopCtx:    stopCtx,
		stopCancel: stopCancel,
		log:        logger.With("module", "data/knowledge-hatchet"),
	}
	if cfg == nil || !cfg.Enabled {
		// 轻量或政企部署未启用 Hatchet 时，退回进程内有界并发异步执行，避免入库与清理任务静默丢失。
		d.log.Info("Hatchet is disabled; using bounded in-process knowledge ingestion worker", "concurrency", localIngestionMaxConcurrency)
		return d, stopCancel, nil
	}
	token := strings.TrimSpace(os.Getenv("HATCHET_CLIENT_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(cfg.APIToken)
	}
	if token == "" {
		stopCancel()
		return nil, nil, fmt.Errorf("hatchet is enabled but HATCHET_CLIENT_TOKEN is empty")
	}
	opts := []hatchetclient.ClientOpt{hatchetclient.WithToken(token)}
	if cfg.Namespace != "" {
		opts = append(opts, hatchetclient.WithNamespace(cfg.Namespace))
	}
	if cfg.GRPCAddress != "" {
		host, port, err := splitHatchetAddress(cfg.GRPCAddress)
		if err != nil {
			stopCancel()
			return nil, nil, err
		}
		opts = append(opts, hatchetclient.WithHostPort(host, port))
	}
	client, err := hatchet.NewClient(opts...)
	if err != nil {
		stopCancel()
		return nil, nil, fmt.Errorf("create Hatchet client: %w", err)
	}

	workerCount := max(workerConfig.Count, 1)
	concurrency := max(workerConfig.Concurrency, 1)
	retries := max(workerConfig.MaxRetry, 0)

	workflow := client.NewWorkflow(knowledgeIngestionWorkflow)
	workflow.NewTask(
		"ingest",
		func(ctx hatchet.Context, input knowledgebiz.KnowledgeIngestionPayload) (*knowledgeIngestionTaskResult, error) {
			if err := processor.Process(ctx, input); err != nil {
				return nil, err
			}
			return &knowledgeIngestionTaskResult{
				Operation: input.Operation, KnowledgeID: input.KnowledgeID,
				ItemID: input.ItemID, ChunkID: input.ChunkID,
			}, nil
		},
		hatchet.WithRetries(retries),
		hatchet.WithExecutionTimeout(time.Duration(timeoutSeconds)*time.Second),
	)
	worker, err := client.NewWorker(
		"mindcore-knowledge-worker",
		hatchet.WithWorkflows(workflow),
		hatchet.WithSlots(workerCount*concurrency),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("create Hatchet knowledge worker: %w", err)
	}
	stopWorker, err := worker.Start()
	if err != nil {
		return nil, nil, fmt.Errorf("start Hatchet knowledge worker: %w", err)
	}
	d.enabled, d.client = true, client
	cleanup := func() {
		if err := stopWorker(); err != nil {
			d.log.Error("stop Hatchet knowledge worker", "err", err)
		}
	}
	d.log.Info("Hatchet knowledge worker started", "slots", workerCount*concurrency)
	return d, cleanup, nil
}

func (d *knowledgeIngestionDispatcher) EnqueueKnowledgeIngestion(ctx context.Context, payload knowledgebiz.KnowledgeIngestionPayload) (string, error) {
	if err := validateKnowledgeIngestionPayload(payload); err != nil {
		return "", err
	}
	if !d.enabled || d.client == nil {
		if d.processor == nil {
			return "", fmt.Errorf("knowledge ingestion processor is not configured")
		}
		runID := "local-" + uuid.NewString()
		go d.runLocal(runID, payload)
		return runID, nil
	}
	metadata := map[string]string{
		"operation":    string(payload.Operation),
		"tenant_id":    strconv.FormatInt(payload.TenantID, 10),
		"knowledge_id": strconv.FormatInt(payload.KnowledgeID, 10),
	}
	if payload.ItemID > 0 {
		metadata["item_id"] = strconv.FormatInt(payload.ItemID, 10)
	}
	if payload.ChunkID > 0 {
		metadata["chunk_id"] = strconv.FormatInt(payload.ChunkID, 10)
	}
	ref, err := d.client.RunNoWait(ctx, knowledgeIngestionWorkflow, payload, hatchet.WithRunMetadata(metadata))
	if err != nil {
		return "", err
	}
	return ref.RunId, nil
}

func (d *knowledgeIngestionDispatcher) runLocal(runID string, payload knowledgebiz.KnowledgeIngestionPayload) {
	baseCtx := d.stopCtx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	if d.sem != nil {
		select {
		case d.sem <- struct{}{}:
			defer func() { <-d.sem }()
		case <-baseCtx.Done():
			if d.log != nil {
				d.log.Warn("local knowledge ingestion cancelled before start",
					"run_id", runID, "operation", payload.Operation,
					"knowledge_id", payload.KnowledgeID, "item_id", payload.ItemID, "chunk_id", payload.ChunkID)
			}
			return
		}
	}
	defer func() {
		if r := recover(); r != nil && d.log != nil {
			d.log.Error("local knowledge ingestion panicked",
				"run_id", runID, "operation", payload.Operation,
				"knowledge_id", payload.KnowledgeID, "item_id", payload.ItemID, "chunk_id", payload.ChunkID,
				"panic", r, "stack", string(debug.Stack()))
		}
	}()
	timeout := d.timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	taskCtx, cancel := context.WithTimeout(baseCtx, timeout)
	defer cancel()
	if err := d.processor.Process(taskCtx, payload); err != nil && d.log != nil {
		d.log.Error("local knowledge ingestion failed",
			"run_id", runID, "operation", payload.Operation,
			"knowledge_id", payload.KnowledgeID, "item_id", payload.ItemID, "chunk_id", payload.ChunkID,
			"err", err)
	}
}

func splitHatchetAddress(address string) (string, int, error) {
	parts := strings.Split(strings.TrimSpace(address), ":")
	if len(parts) != 2 || parts[0] == "" {
		return "", 0, fmt.Errorf("invalid Hatchet gRPC address %q", address)
	}
	port, err := strconv.Atoi(parts[1])
	if err != nil || port <= 0 {
		return "", 0, fmt.Errorf("invalid Hatchet gRPC address %q", address)
	}
	return parts[0], port, nil
}
