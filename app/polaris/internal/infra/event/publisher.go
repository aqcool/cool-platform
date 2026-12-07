package event

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
)

// Publisher 事件发布器接口
type Publisher interface {
	// Publish 发布会话事件
	Publish(ctx context.Context, event *SessionEvent) error

	// PublishAsync 异步发布事件
	PublishAsync(ctx context.Context, event *SessionEvent) error

	// Close 关闭发布器
	Close() error
}

// EventStore 事件存储接口（由数据层实现）
type EventStore interface {
	// Create 创建事件记录
	Create(ctx context.Context, event *SessionEvent) (*SessionEvent, error)

	// CreateBatch 批量创建事件记录
	CreateBatch(ctx context.Context, events []*SessionEvent) error

	// ListBySession 根据会话ID查询事件
	ListBySession(ctx context.Context, sessionID int64, limit int) ([]*SessionEvent, error)

	// ListByUser 根据用户ID查询事件
	ListByUser(ctx context.Context, userID int64, limit int, offset int) ([]*SessionEvent, error)

	// ListByTenant 根据租户ID查询事件
	ListByTenant(ctx context.Context, tenantID int64, limit int, offset int) ([]*SessionEvent, error)
}

// publisher 事件发布器实现
type publisher struct {
	store  EventStore
	logger *slog.Logger

	// 异步队列
	eventChan chan *SessionEvent
	wg        sync.WaitGroup
	closed    bool
	mu        sync.Mutex
}

// NewPublisher 创建事件发布器
func NewPublisher(store EventStore, logger *slog.Logger, bufferSize int) Publisher {
	if bufferSize <= 0 {
		bufferSize = 1000
	}

	p := &publisher{
		store:     store,
		logger:    logger,
		eventChan: make(chan *SessionEvent, bufferSize),
	}

	// 启动异步处理协程
	p.wg.Add(1)
	go p.processAsync()

	return p
}

// Publish 同步发布事件
func (p *publisher) Publish(ctx context.Context, event *SessionEvent) error {
	_, err := p.store.Create(ctx, event)
	if err != nil {
		p.logger.Error(fmt.Sprintf("failed to publish event %s: %v", event.EventType, err))
		return err
	}
	p.logger.Debug(fmt.Sprintf("event published: %s (session=%d, user=%d)",
		event.EventType, event.SessionID, event.UserID))
	return nil
}

// PublishAsync 异步发布事件（非阻塞）
func (p *publisher) PublishAsync(ctx context.Context, event *SessionEvent) error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return ErrPublisherClosed
	}

	select {
	case p.eventChan <- event:
		p.mu.Unlock()
		return nil
	default:
		// 队列满时先释放互斥锁再降级同步写入，避免持锁阻塞其他发布者与 Close()。
		p.mu.Unlock()
		p.logger.Warn("event channel full, fallback to sync publish")
		return p.Publish(ctx, event)
	}
}

// processAsync 异步处理事件
func (p *publisher) processAsync() {
	defer p.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			p.logger.Error(fmt.Sprintf("async event worker panic recovered: %v", r))
		}
	}()

	ctx := context.Background()
	for event := range p.eventChan {
		if err := p.Publish(ctx, event); err != nil {
			// 记录错误但继续处理
			p.logger.Error(fmt.Sprintf("async event publish failed: %v", err))
		}
	}
}

// Close 关闭发布器
func (p *publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true
	close(p.eventChan)
	p.wg.Wait()
	return nil
}

// NoopPublisher 空发布器（用于测试或禁用事件发布）
type NoopPublisher struct{}

// NewNoopPublisher 创建空发布器
func NewNoopPublisher() Publisher {
	return &NoopPublisher{}
}

func (p *NoopPublisher) Publish(ctx context.Context, event *SessionEvent) error {
	return nil
}

func (p *NoopPublisher) PublishAsync(ctx context.Context, event *SessionEvent) error {
	return nil
}

func (p *NoopPublisher) Close() error {
	return nil
}

// 错误定义
var ErrPublisherClosed = &PublisherClosedError{}

type PublisherClosedError struct{}

func (e *PublisherClosedError) Error() string {
	return "publisher is closed"
}
