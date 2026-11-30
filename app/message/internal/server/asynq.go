package server

import (
	"context"
	"time"

	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/task"
	"github.com/aqcool/cool-platform/app/message/internal/infra/centrifugo"
	"github.com/aqcool/cool-platform/app/message/internal/infra/email"
	"github.com/aqcool/cool-platform/app/message/internal/infra/sms"

	"github.com/go-kratos/kratos/v2/log"
)

// NewAsynqServer creates a new Asynq task server.
func NewAsynqServer(
	c *conf.Asynq,
	emailManager *email.Manager,
	smsManager *sms.Manager,
	centrifugoClient *centrifugo.Client,
	logger log.Logger,
) *task.Server {
	cfg := &task.Config{
		RedisAddr:        c.RedisAddr,
		RedisPassword:    c.RedisPassword,
		RedisDB:          int(c.RedisDb),
		Concurrency:      int(c.Concurrency),
		MaxRetry:         int(c.MaxRetry),
		Timeout:          time.Duration(c.TimeoutSeconds) * time.Second,
		RetryDelay:       time.Duration(c.RetryDelaySeconds) * time.Second,
		SchedulerEnabled: c.Scheduler.Enabled,
	}

	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 10
	}
	if cfg.MaxRetry <= 0 {
		cfg.MaxRetry = 3
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 300000000000 // 5 minutes
	}
	if cfg.RetryDelay <= 0 {
		cfg.RetryDelay = 60000000000 // 1 minute
	}

	server := task.NewServer(cfg, logger)

	// Register task handlers
	// Note: In production, pass actual repos
	emailHandler := task.NewEmailTaskHandler(emailManager, nil, nil, logger)
	smsHandler := task.NewSMSTaskHandler(smsManager, nil, nil, logger)
	notificationHandler := task.NewNotificationTaskHandler(centrifugoClient, nil, logger)
	cleanupHandler := task.NewCleanupTaskHandler(nil, nil, logger)

	server.RegisterHandler(task.TypeEmailSend, emailHandler.Handle)
	server.RegisterHandler(task.TypeSMSSend, smsHandler.Handle)
	server.RegisterHandler(task.TypeNotificationPush, notificationHandler.Handle)
	server.RegisterHandler(task.TypeCleanupLogs, cleanupHandler.HandleLogs)
	server.RegisterHandler(task.TypeCleanupCodes, cleanupHandler.HandleCodes)

	// Schedule periodic cleanup tasks
	if c.Scheduler.Enabled {
		if err := task.SchedulePeriodicCleanup(server); err != nil {
			log.NewHelper(logger).Errorf("Failed to schedule periodic cleanup: %v", err)
		}
	}

	return server
}

// NewAsynqClient creates a new Asynq task client.
func NewAsynqClient(c *conf.Asynq, logger log.Logger) *task.Client {
	cfg := &task.Config{
		RedisAddr:     c.RedisAddr,
		RedisPassword: c.RedisPassword,
		RedisDB:       int(c.RedisDb),
		MaxRetry:      int(c.MaxRetry),
		Timeout:       time.Duration(c.TimeoutSeconds) * time.Second,
		RetryDelay:    time.Duration(c.RetryDelaySeconds) * time.Second,
	}

	if cfg.MaxRetry <= 0 {
		cfg.MaxRetry = 3
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 300000000000 // 5 minutes
	}

	return task.NewClient(cfg, logger)
}

// NewEmailManager creates a new email manager.
func NewEmailManager(c *conf.Email, logger log.Logger) *email.Manager {
	manager := email.NewManager()

	// Register SMTP provider
	if c.Smtp != nil && c.Smtp.Host != "" {
		provider := email.NewSMTPProvider(email.SMTPConfig{
			Host:        c.Smtp.Host,
			Port:        int(c.Smtp.Port),
			Username:    c.Smtp.Username,
			Password:    c.Smtp.Password,
			FromAddress: c.Smtp.FromAddress,
			FromName:    c.Smtp.FromName,
			UseTLS:      c.Smtp.UseTls,
		})
		manager.RegisterProvider("smtp", provider)
	}

	// Register SendGrid provider
	if c.Sendgrid != nil && c.Sendgrid.ApiKey != "" {
		provider := email.NewSendGridProvider(email.SendGridConfig{
			APIKey:      c.Sendgrid.ApiKey,
			FromAddress: c.Sendgrid.FromAddress,
			FromName:    c.Sendgrid.FromName,
		})
		manager.RegisterProvider("sendgrid", provider)
	}

	// Register Aliyun provider
	if c.Aliyun != nil && c.Aliyun.AccessKeyId != "" {
		provider := email.NewAliyunProvider(email.AliyunEmailConfig{
			AccessKeyID:     c.Aliyun.AccessKeyId,
			AccessKeySecret: c.Aliyun.AccessKeySecret,
			Region:          c.Aliyun.Region,
			FromAddress:     c.Aliyun.FromAddress,
			FromName:        c.Aliyun.FromName,
		})
		manager.RegisterProvider("aliyun", provider)
	}

	// Set default provider
	if c.Provider != "" {
		manager.SetDefaultProvider(c.Provider)
	}

	return manager
}

// NewSMSManager creates a new SMS manager.
func NewSMSManager(c *conf.SMS, logger log.Logger) *sms.Manager {
	manager := sms.NewManager()

	// Register Aliyun provider
	if c.Aliyun != nil && c.Aliyun.AccessKeyId != "" {
		provider := sms.NewSimpleAliyunProvider(sms.AliyunConfig{
			AccessKeyID:     c.Aliyun.AccessKeyId,
			AccessKeySecret: c.Aliyun.AccessKeySecret,
			Region:          c.Aliyun.Region,
			SignName:        c.Aliyun.SignName,
		})
		manager.RegisterProvider("aliyun", provider)
	}

	// Register Tencent provider
	if c.Tencent != nil && c.Tencent.SecretId != "" {
		provider := sms.NewTencentProvider(sms.TencentConfig{
			SecretID:  c.Tencent.SecretId,
			SecretKey: c.Tencent.SecretKey,
			Region:    c.Tencent.Region,
			AppID:     c.Tencent.AppId,
			SignName:  c.Tencent.SignName,
		})
		manager.RegisterProvider("tencent", provider)
	}

	// Register Huawei provider
	if c.Huawei != nil && c.Huawei.AppKey != "" {
		provider := sms.NewHuaweiProvider(sms.HuaweiConfig{
			AppKey:    c.Huawei.AppKey,
			AppSecret: c.Huawei.AppSecret,
			Region:    c.Huawei.Region,
			Sender:    c.Huawei.Sender,
		})
		manager.RegisterProvider("huawei", provider)
	}

	// Set default provider
	if c.Provider != "" {
		manager.SetDefaultProvider(c.Provider)
	}

	return manager
}

// NewCentrifugoClient creates a new Centrifugo client.
func NewCentrifugoClient(c *conf.Centrifugo, logger log.Logger) *centrifugo.Client {
	cfg := centrifugo.Config{
		APIURL:         c.ApiUrl,
		APIKey:         c.ApiKey,
		TokenSecret:    c.TokenSecret,
		TokenExpire:    time.Duration(c.TokenExpireSeconds) * time.Second,
		EnablePresence: c.EnablePresence,
		EnableHistory:  c.EnableHistory,
		HistorySize:    int(c.HistorySize),
		HistoryTTL:     time.Duration(c.HistoryTtlSeconds) * time.Second,
	}

	return centrifugo.NewClient(cfg)
}

// NewCentrifugoTokenGenerator creates a token generator for Centrifugo clients.
func NewCentrifugoTokenGenerator(c *conf.Centrifugo) *centrifugo.TokenGenerator {
	return centrifugo.NewTokenGenerator(c.TokenSecret, time.Duration(c.TokenExpireSeconds)*time.Second)
}

// TaskServerWrapper wraps task.Server for lifecycle management.
type TaskServerWrapper struct {
	server *task.Server
}

// NewTaskServerWrapper creates a new wrapper.
func NewTaskServerWrapper(server *task.Server) *TaskServerWrapper {
	return &TaskServerWrapper{server: server}
}

// Start starts the task server.
func (w *TaskServerWrapper) Start(ctx context.Context) error {
	return w.server.Start()
}

// Stop stops the task server.
func (w *TaskServerWrapper) Stop(ctx context.Context) error {
	w.server.Shutdown()
	return nil
}
