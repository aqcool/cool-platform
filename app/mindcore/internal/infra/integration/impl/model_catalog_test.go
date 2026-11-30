package impl

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func resetModelsDevCacheForTest() {
	modelsDevCache.Lock()
	defer modelsDevCache.Unlock()
	modelsDevCache.loadedAt = time.Time{}
	modelsDevCache.failedAt = time.Time{}
	modelsDevCache.items = nil
	modelsDevCache.refreshing = false
}

func TestRefreshModelsDevCatalog_PanicRecoveryAndCooldown(t *testing.T) {
	resetModelsDevCacheForTest()
	origFetch := fetchModelsDevCatalogFunc
	t.Cleanup(func() {
		fetchModelsDevCatalogFunc = origFetch
		resetModelsDevCacheForTest()
	})

	var calls atomic.Int32
	fetchModelsDevCatalogFunc = func(context.Context) (map[string]modelsDevProvider, error) {
		calls.Add(1)
		panic("simulated network client panic")
	}

	modelsDevCache.Lock()
	modelsDevCache.refreshing = true
	modelsDevCache.Unlock()

	// panic 必须被 recover，且复位 refreshing 并写入失败冷却时间戳
	refreshModelsDevCatalog()

	modelsDevCache.Lock()
	refreshing := modelsDevCache.refreshing
	failedAt := modelsDevCache.failedAt
	modelsDevCache.Unlock()

	if refreshing {
		t.Fatal("expected refreshing to be reset to false after panic")
	}
	if failedAt.IsZero() {
		t.Fatal("expected failedAt to be recorded after panic")
	}
	if calls.Load() != 1 {
		t.Fatalf("expected 1 fetch attempt, got %d", calls.Load())
	}

	// 冷却期内再次查询不应触发外网拉取
	fetchModelsDevCatalogFunc = func(context.Context) (map[string]modelsDevProvider, error) {
		calls.Add(1)
		return nil, errors.New("should not be called during cooldown")
	}
	result, err := lookupModelsDevProvider(context.Background(), "xiaomi")
	if err != nil {
		t.Fatalf("lookupModelsDevProvider returned error: %v", err)
	}
	if len(result) == 0 {
		t.Fatal("expected built-in catalog metadata to remain available during cooldown")
	}
	time.Sleep(20 * time.Millisecond)
	if calls.Load() != 1 {
		t.Fatalf("expected no additional fetch during cooldown, got %d calls", calls.Load())
	}
}

func TestLookupModelsDevProvider_OfflineModeSkipsOutboundFetch(t *testing.T) {
	resetModelsDevCacheForTest()
	t.Setenv(offlineModeEnv, "true")
	origFetch := fetchModelsDevCatalogFunc
	t.Cleanup(func() {
		fetchModelsDevCatalogFunc = origFetch
		resetModelsDevCacheForTest()
	})

	var calls atomic.Int32
	fetchModelsDevCatalogFunc = func(context.Context) (map[string]modelsDevProvider, error) {
		calls.Add(1)
		return nil, errors.New("offline mode should skip outbound fetch")
	}

	result, err := lookupModelsDevProvider(context.Background(), "xiaomi")
	if err != nil {
		t.Fatalf("lookupModelsDevProvider returned error: %v", err)
	}
	if len(result) == 0 {
		t.Fatal("expected built-in xiaomi catalog in offline mode")
	}
	time.Sleep(20 * time.Millisecond)
	if calls.Load() != 0 {
		t.Fatalf("expected 0 outbound calls in offline mode, got %d", calls.Load())
	}
}
