package task

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
)

const (
	// Task types
	TypeEmailSend        = "email:send"
	TypeSMSSend          = "sms:send"
	TypeNotificationPush = "notification:push"
	TypeCleanupLogs      = "cleanup:logs"
	TypeCleanupCodes     = "cleanup:verification_codes"
)

// Config is the task queue configuration.
type Config struct {
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	Concurrency      int
	MaxRetry         int
	Timeout          time.Duration
	RetryDelay       time.Duration
	SchedulerEnabled bool
}

// Server wraps asynq.Server.
type Server struct {
	server    *asynq.Server
	mux       *asynq.ServeMux
	scheduler *asynq.Scheduler
	log       *log.Helper
}

// NewServer creates a new task server.
func NewServer(cfg *Config, logger log.Logger) *Server {
	logHelper := log.NewHelper(logger)

	// Create Redis connection
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	// Create server with config
	serverCfg := asynq.Config{
		Concurrency: cfg.Concurrency,
		Queues: map[string]int{
			"critical": 6,
			"default":  3,
			"low":      1,
		},
		RetryDelayFunc: func(n int, e error, t *asynq.Task) time.Duration {
			if cfg.RetryDelay > 0 {
				return cfg.RetryDelay
			}
			return time.Duration(n) * time.Minute
		},
		IsFailure: func(err error) bool {
			return err != nil
		},
	}

	server := asynq.NewServer(redisOpt, serverCfg)
	mux := asynq.NewServeMux()

	var scheduler *asynq.Scheduler
	if cfg.SchedulerEnabled {
		scheduler = asynq.NewScheduler(redisOpt, nil)
	}

	return &Server{
		server:    server,
		mux:       mux,
		scheduler: scheduler,
		log:       logHelper,
	}
}

// RegisterHandler registers a task handler.
func (s *Server) RegisterHandler(taskType string, handler func(context.Context, *asynq.Task) error) {
	s.mux.HandleFunc(taskType, handler)
}

// Start starts the task server.
func (s *Server) Start() error {
	s.log.Info("Starting task server...")

	if s.scheduler != nil {
		if err := s.scheduler.Run(); err != nil {
			s.log.Errorf("Failed to start scheduler: %v", err)
			return err
		}
		s.log.Info("Task scheduler started")
	}

	if err := s.server.Start(s.mux); err != nil {
		s.log.Errorf("Failed to start server: %v", err)
		return err
	}

	s.log.Info("Task server started")
	return nil
}

// Shutdown shuts down the task server.
func (s *Server) Shutdown() {
	s.log.Info("Shutting down task server...")
	s.server.Shutdown()
	if s.scheduler != nil {
		s.scheduler.Shutdown()
	}
	s.log.Info("Task server stopped")
}

// Client is the task client for enqueuing tasks.
type Client struct {
	client *asynq.Client
	log    *log.Helper
	config *Config
}

// NewClient creates a new task client.
func NewClient(cfg *Config, logger log.Logger) *Client {
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}

	return &Client{
		client: asynq.NewClient(redisOpt),
		log:    log.NewHelper(logger),
		config: cfg,
	}
}

// Close closes the client.
func (c *Client) Close() error {
	return c.client.Close()
}

// Enqueue enqueues a task.
func (c *Client) Enqueue(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	// Set default options
	defaultOpts := []asynq.Option{
		asynq.MaxRetry(c.config.MaxRetry),
		asynq.Timeout(c.config.Timeout),
		asynq.Queue("default"),
	}
	opts = append(defaultOpts, opts...)

	info, err := c.client.Enqueue(task, opts...)
	if err != nil {
		c.log.Errorf("Failed to enqueue task: %v", err)
		return nil, err
	}

	c.log.Infof("Enqueued task: %s, ID: %s", task.Type(), info.ID)
	return info, nil
}

// EnqueueUnique enqueues a unique task.
func (c *Client) EnqueueUnique(task *asynq.Task, ttl time.Duration, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	opts = append(opts, asynq.Unique(ttl))
	return c.Enqueue(task, opts...)
}

// EnqueueDelayed enqueues a task with delay.
func (c *Client) EnqueueDelayed(task *asynq.Task, delay time.Duration, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	opts = append(opts, asynq.ProcessIn(delay))
	return c.Enqueue(task, opts...)
}

// EnqueuePeriodic enqueues a periodic task using scheduler.
func (s *Server) EnqueuePeriodic(task *asynq.Task, cronSpec string) error {
	if s.scheduler == nil {
		return fmt.Errorf("scheduler is not enabled")
	}

	_, err := s.scheduler.Register(cronSpec, task)
	if err != nil {
		s.log.Errorf("Failed to register periodic task: %v", err)
		return err
	}

	s.log.Infof("Registered periodic task: %s, schedule: %s", task.Type(), cronSpec)
	return nil
}

// NewTask creates a new task with payload.
func NewTask(taskType string, payload interface{}) (*asynq.Task, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}
	return asynq.NewTask(taskType, data), nil
}

// ParsePayload parses task payload.
func ParsePayload(task *asynq.Task, v interface{}) error {
	if err := json.Unmarshal(task.Payload(), v); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}
	return nil
}
