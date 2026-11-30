package service

import (
	"context"
	"time"

	pkgkey "github.com/aqcool/cool-platform/app/core/internal/infra/key"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport"
)

// KeyRotationService 密钥自动轮换服务
type KeyRotationService struct {
	keyManager *pkgkey.KeyManager
	logger     *log.Helper
	ticker     *time.Ticker
	stopChan   chan struct{}
}

// NewKeyRotationService 创建密钥轮换服务
func NewKeyRotationService(keyManager *pkgkey.KeyManager, logger log.Logger) *KeyRotationService {
	return &KeyRotationService{
		keyManager: keyManager,
		logger:     log.NewHelper(logger),
		stopChan:   make(chan struct{}),
	}
}

// Start 启动密钥轮换定时任务
func (s *KeyRotationService) Start(ctx context.Context) error {
	s.ticker = time.NewTicker(1 * time.Hour)
	s.logger.Info("Key rotation service started, checking every hour")

	go func() {
		s.checkRotation(context.Background())
		for {
			select {
			case <-s.ticker.C:
				s.checkRotation(context.Background())
			case <-s.stopChan:
				s.logger.Info("Key rotation service stopped")
				return
			case <-ctx.Done():
				s.logger.Info("Key rotation service stopped (context done)")
				return
			}
		}
	}()

	return nil
}

// Stop 停止密钥轮换定时任务
func (s *KeyRotationService) Stop(ctx context.Context) error {
	if s.ticker != nil {
		s.ticker.Stop()
	}
	close(s.stopChan)

	deleted, err := s.keyManager.CleanupExpiredKeys(ctx)
	if err != nil {
		s.logger.Warnf("Failed to cleanup expired keys: %v", err)
	} else if deleted > 0 {
		s.logger.Infof("Cleaned up %d expired keys", deleted)
	}

	return nil
}

// checkRotation 检查密钥轮换
func (s *KeyRotationService) checkRotation(ctx context.Context) {
	s.logger.Info("Checking key rotation...")

	keyTypes := []pkgkey.KeyType{
		pkgkey.KeyTypeJWT,
		pkgkey.KeyTypeOIDC,
		pkgkey.KeyTypeOAuth,
	}

	for _, keyType := range keyTypes {
		if _, err := s.keyManager.GetOrCreateActiveKey(ctx, 0, keyType); err != nil {
			s.logger.Warnf("Failed to check key rotation for %s: %v", keyType, err)
		}
	}

	deleted, err := s.keyManager.CleanupExpiredKeys(ctx)
	if err != nil {
		s.logger.Warnf("Failed to cleanup expired keys: %v", err)
	} else if deleted > 0 {
		s.logger.Infof("Cleaned up %d expired keys", deleted)
	}

	s.logger.Info("Key rotation check completed")
}

var _ transport.Server = (*KeyRotationService)(nil)