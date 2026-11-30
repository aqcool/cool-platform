package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"

	"log/slog"

	"github.com/aqcool/cool-platform/app/gateway/proxy/debug"
	"github.com/go-kratos/kratos/v3/registry"
	"github.com/google/uuid"
)

var ErrCancelWatch = errors.New("cancel watch")
var globalServiceWatcher = newServiceWatcher()
var LOG = slog.Default().With("source", "servicewatch")

var _initialResolveTimeout = time.Duration(0)

func init() {
	debug.Register("watcher", globalServiceWatcher)

	func() {
		if timeoutVal := os.Getenv("INITIAL_RESOLVE_TIMEOUT"); timeoutVal != "" {
			initialResolveTimeout, err := time.ParseDuration(timeoutVal)
			if err != nil {
				LOG.Error(fmt.Sprintf("Failed to parse INITIAL_RESOLVE_TIMEOUT: %s, err: %+v", timeoutVal, err))
				return
			}
			_initialResolveTimeout = initialResolveTimeout
		}
	}()
}

func uuid4() string {
	return uuid.NewString()
}

func cloneInstances(instances []*registry.ServiceInstance) []*registry.ServiceInstance {
	if len(instances) == 0 {
		return nil
	}
	copied := make([]*registry.ServiceInstance, len(instances))
	copy(copied, instances)
	return copied
}

func instancesSetHash(instances []*registry.ServiceInstance) string {
	copied := cloneInstances(instances)
	sort.Slice(copied, func(i, j int) bool {
		return copied[i].ID < copied[j].ID
	})
	jsBytes, err := json.Marshal(copied)
	if err != nil {
		return ""
	}
	return strconv.FormatUint(uint64(crc32.ChecksumIEEE(jsBytes)), 10)
}

type watcherStatus struct {
	watcher           registry.Watcher
	initializedChan   chan struct{}
	selectedInstances []*registry.ServiceInstance
}

type serviceWatcher struct {
	lock          sync.RWMutex
	watcherStatus map[string]*watcherStatus
	appliers      map[string]map[string]Applier
}

func newServiceWatcher() *serviceWatcher {
	s := &serviceWatcher{
		watcherStatus: make(map[string]*watcherStatus),
		appliers:      make(map[string]map[string]Applier),
	}
	go s.proccleanup()
	return s
}

func (s *serviceWatcher) setSelectedCache(endpoint string, instances []*registry.ServiceInstance) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if ws, ok := s.watcherStatus[endpoint]; ok {
		ws.selectedInstances = cloneInstances(instances)
	}
}

func (s *serviceWatcher) getSelectedCache(endpoint string) ([]*registry.ServiceInstance, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	ws, ok := s.watcherStatus[endpoint]
	if ok {
		return cloneInstances(ws.selectedInstances), true
	}
	return nil, false
}

func (s *serviceWatcher) getAppliers(endpoint string) (map[string]Applier, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	appliers, ok := s.appliers[endpoint]
	if !ok {
		return nil, false
	}
	copied := make(map[string]Applier, len(appliers))
	for id, applier := range appliers {
		copied[id] = applier
	}
	return copied, true
}

type Applier interface {
	Callback([]*registry.ServiceInstance) error
	Canceled() bool
}

func (s *serviceWatcher) Add(ctx context.Context, discovery registry.Discovery, endpoint string, applier Applier) (watcherExisted bool) {
	s.lock.Lock()
	defer s.lock.Unlock()

	existed := func() bool {
		ws, ok := s.watcherStatus[endpoint]
		if ok {
			// this channel is used to notify the caller that the service watcher is initialized and ready to use
			<-ws.initializedChan

			cached := cloneInstances(ws.selectedInstances)
			if len(cached) > 0 && applier != nil {
				LOG.Info(fmt.Sprintf("Using cached %d selected instances on endpoint: %s, hash: %s", len(cached), endpoint, instancesSetHash(cached)))
				applier.Callback(cached)
			}

			return true
		}

		ws = &watcherStatus{
			initializedChan: make(chan struct{}),
		}
		watcher, err := discovery.Watch(ctx, endpoint)
		if err != nil {
			LOG.Error(fmt.Sprintf("Failed to initialize watcher on endpoint: %s, err: %+v", endpoint, err))
			return false
		}
		LOG.Info(fmt.Sprintf("Succeeded to initialize watcher on endpoint: %s", endpoint))
		ws.watcher = watcher
		s.watcherStatus[endpoint] = ws

		// 仅由单一后台协程串行调用 watcher.Next()，避免首次解析超时后出现并发 Next()
		// 与 selectedInstances 无锁竞争。
		initialServicesChan := make(chan []*registry.ServiceInstance)
		initialDone := make(chan struct{})
		go s.watchLoop(endpoint, watcher, initialServicesChan, initialDone)

		func() {
			defer close(ws.initializedChan)
			defer close(initialDone)
			LOG.Info(fmt.Sprintf("Starting to do initialize services discovery on endpoint: %s", endpoint))

			var initialResolveCtx context.Context
			var initialResolveCancel context.CancelFunc
			if _initialResolveTimeout > 0 {
				initialResolveCtx, initialResolveCancel = context.WithTimeout(ctx, _initialResolveTimeout)
			} else {
				initialResolveCtx, initialResolveCancel = context.WithCancel(ctx)
			}
			defer initialResolveCancel()

			select {
			case services, ok := <-initialServicesChan:
				if ok {
					ws.selectedInstances = cloneInstances(services)
					if applier != nil {
						applier.Callback(cloneInstances(services))
					}
				} else {
					ws.selectedInstances = []*registry.ServiceInstance{}
				}
			case <-initialResolveCtx.Done():
				emptyServices := []*registry.ServiceInstance{}
				ws.selectedInstances = emptyServices
				if applier != nil {
					applier.Callback(emptyServices)
				}
				LOG.Warn(fmt.Sprintf("Initial resolve timeout on endpoint: %s, will attempt asynchronously", endpoint))
			}
		}()

		return false
	}()

	LOG.Info(fmt.Sprintf("Add appliers on endpoint: %s", endpoint))
	if applier != nil {
		if _, ok := s.appliers[endpoint]; !ok {
			s.appliers[endpoint] = make(map[string]Applier)
		}
		s.appliers[endpoint][uuid4()] = applier
	}

	return existed
}

func (s *serviceWatcher) watchLoop(endpoint string, watcher registry.Watcher, initialServicesChan chan<- []*registry.ServiceInstance, initialDone <-chan struct{}) {
	first := true
	for {
		services, err := watcher.Next()
		if err != nil {
			if first {
				first = false
				close(initialServicesChan)
			}
			if errors.Is(err, context.Canceled) {
				LOG.Warn(fmt.Sprintf("The watch process on: %s has been canceled", endpoint))
				return
			}
			LOG.Error(fmt.Sprintf("Failed to watch on endpoint: %s, err: %+v, the watch process will attempt again after 1 second", endpoint, err))
			time.Sleep(time.Second)
			continue
		}
		if first {
			first = false
			LOG.Info(fmt.Sprintf("Succeeded to do initialize services discovery on endpoint: %s, %d services, hash: %s", endpoint, len(services), instancesSetHash(services)))
			select {
			case initialServicesChan <- services:
				continue
			case <-initialDone:
				// 首次解析已超时，转为常规异步缓存更新与回调，避免首帧实例列表丢失。
			}
		}
		if len(services) == 0 {
			LOG.Warn(fmt.Sprintf("Empty services on endpoint: %s, this most likely no available instance in discovery", endpoint))
			continue
		}
		LOG.Info(fmt.Sprintf("Received %d services on endpoint: %s, hash: %s", len(services), endpoint, instancesSetHash(services)))
		s.setSelectedCache(endpoint, services)
		s.doCallback(endpoint, services)
	}
}

func (s *serviceWatcher) doCallback(endpoint string, services []*registry.ServiceInstance) {
	type applierEntry struct {
		id      string
		applier Applier
	}
	var snapshot []applierEntry
	s.lock.RLock()
	for id, applier := range s.appliers[endpoint] {
		snapshot = append(snapshot, applierEntry{id: id, applier: applier})
	}
	s.lock.RUnlock()

	canceled := 0
	for _, entry := range snapshot {
		if err := entry.applier.Callback(cloneInstances(services)); err != nil {
			if errors.Is(err, ErrCancelWatch) {
				canceled += 1
				LOG.Warn(fmt.Sprintf("appliers on endpoint: %s, id: %s is canceled, will delete later", endpoint, entry.id))
				continue
			}
			LOG.Error(fmt.Sprintf("Failed to call appliers on endpoint: %q: %+v", endpoint, err))
		}
	}
	if canceled <= 0 {
		return
	}
	LOG.Warn(fmt.Sprintf("There are %d canceled appliers on endpoint: %q, will be deleted later in cleanup proc", canceled, endpoint))
}

func (s *serviceWatcher) proccleanup() {
	doCleanup := func() {
		s.lock.RLock()
		endpoints := make([]string, 0, len(s.appliers))
		for endpoint := range s.appliers {
			endpoints = append(endpoints, endpoint)
		}
		s.lock.RUnlock()

		for _, endpoint := range endpoints {
			var cleanup []string
			func() {
				s.lock.RLock()
				defer s.lock.RUnlock()
				for id, applier := range s.appliers[endpoint] {
					if applier.Canceled() {
						cleanup = append(cleanup, id)
						LOG.Warn(fmt.Sprintf("applier on endpoint: %s, id: %s is canceled, will be deleted later", endpoint, id))
						continue
					}
				}
			}()
			if len(cleanup) <= 0 {
				continue
			}
			LOG.Info(fmt.Sprintf("Cleanup appliers on endpoint: %q with keys: %+v", endpoint, cleanup))
			func() {
				s.lock.Lock()
				defer s.lock.Unlock()
				appliers := s.appliers[endpoint]
				for _, id := range cleanup {
					delete(appliers, id)
				}
				LOG.Info(fmt.Sprintf("Succeeded to clean %d appliers on endpoint: %q, now %d appliers are available", len(cleanup), endpoint, len(appliers)))
			}()
		}
	}

	const interval = time.Second * 30
	for {
		LOG.Info(fmt.Sprintf("Start to cleanup appliers on all endpoints for every %s", interval.String()))
		time.Sleep(interval)
		doCleanup()
	}
}

func (s *serviceWatcher) DebugHandler() http.Handler {
	debugMux := http.NewServeMux()
	debugMux.HandleFunc("/debug/watcher/nodes", func(w http.ResponseWriter, r *http.Request) {
		service := r.URL.Query().Get("service")
		nodes, _ := s.getSelectedCache(service)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nodes)
	})
	debugMux.HandleFunc("/debug/watcher/appliers", func(w http.ResponseWriter, r *http.Request) {
		service := r.URL.Query().Get("service")
		appliers, _ := s.getAppliers(service)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(appliers)
	})
	return debugMux
}

func AddWatch(ctx context.Context, registry registry.Discovery, endpoint string, applier Applier) bool {
	return globalServiceWatcher.Add(ctx, registry, endpoint, applier)
}
