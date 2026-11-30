package config

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"

	"log/slog"

	yaml "gopkg.in/yaml.v3"
)

type OnChange func() error

type ConfigLoader interface {
	Load(context.Context) (*Gateway, error)
	Watch(OnChange)
	Close()
}

type FileLoader struct {
	confPath           string
	confSHA256         string
	priorityDirectory  string
	priorityConfigHash map[string]string
	watchCancel        context.CancelFunc
	watchOnce          sync.Once
	lock               sync.RWMutex
	onChangeHandlers   []OnChange
}

func NewFileLoader(confPath string, priorityDirectory string) (*FileLoader, error) {
	fl := &FileLoader{
		confPath:          confPath,
		priorityDirectory: priorityDirectory,
	}
	if err := fl.initialize(); err != nil {
		return nil, err
	}
	return fl, nil
}

func (f *FileLoader) initialize() error {
	if f.priorityDirectory != "" {
		if err := os.MkdirAll(f.priorityDirectory, 0755); err != nil {
			return err
		}
	}
	sha256hex, pfHash, err := f.configSHA256()
	if err != nil {
		return err
	}
	f.confSHA256 = sha256hex
	slog.Info(fmt.Sprintf("the initial config file sha256: %s", sha256hex))
	f.priorityConfigHash = pfHash
	slog.Info(fmt.Sprintf("the initial priority config file sha256 map: %+v", f.priorityConfigHash))

	return nil
}

func sha256sum(in []byte) string {
	sum := sha256.Sum256(in)
	return hex.EncodeToString(sum[:])
}

func (f *FileLoader) configSHA256() (string, map[string]string, error) {
	configData, err := os.ReadFile(f.confPath)
	if err != nil {
		return "", nil, err
	}
	hash := sha256sum(configData)
	phHash, err := f.priorityConfigSHA256()
	if err != nil {
		return "", nil, fmt.Errorf("hash priority config: %w", err)
	}
	return hash, phHash, nil
}

func (f *FileLoader) priorityConfigSHA256() (map[string]string, error) {
	if f.priorityDirectory == "" {
		return map[string]string{}, nil
	}
	entrys, err := os.ReadDir(f.priorityDirectory)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, e := range entrys {
		if e.IsDir() {
			continue
		}
		if filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		configData, err := os.ReadFile(filepath.Join(f.priorityDirectory, e.Name()))
		if err != nil {
			return nil, err
		}
		out[e.Name()] = sha256sum(configData)
	}
	return out, nil
}

func (f *FileLoader) Load(_ context.Context) (*Gateway, error) {
	slog.Info(fmt.Sprintf("loading config file: %s", f.confPath))

	configData, err := os.ReadFile(f.confPath)
	if err != nil {
		return nil, err
	}

	out := &Gateway{}
	if err := yaml.Unmarshal(configData, out); err != nil {
		return nil, err
	}

	if err := f.mergePriorityConfig(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (f *FileLoader) mergePriorityConfig(dst *Gateway) error {
	if f.priorityDirectory == "" {
		return nil
	}
	entrys, err := os.ReadDir(f.priorityDirectory)
	if err != nil {
		return err
	}
	replaceOrPrependEndpoint := MakeReplaceOrPrependEndpointFn(dst.Endpoints)
	for _, e := range entrys {
		if e.IsDir() {
			continue
		}
		if filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		cfgPath := filepath.Join(f.priorityDirectory, e.Name())
		pCfg, err := f.parsePriorityConfig(cfgPath)
		if err != nil {
			return fmt.Errorf("parse priority config %s: %w", cfgPath, err)
		}
		for _, ep := range pCfg.Endpoints {
			dst.Endpoints = replaceOrPrependEndpoint(dst.Endpoints, ep)
		}
		slog.Info(fmt.Sprintf("succeeded to merge priority config: %s, %d endpoints effected", cfgPath, len(pCfg.Endpoints)))
	}
	return nil
}

func (f *FileLoader) parsePriorityConfig(cfgPath string) (*PriorityConfig, error) {
	configData, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	out := &PriorityConfig{}
	if err := yaml.Unmarshal(configData, out); err != nil {
		return nil, err
	}
	return out, nil
}

func MakeReplaceOrPrependEndpointFn(origin []*Endpoint) func([]*Endpoint, *Endpoint) []*Endpoint {
	keyFn := func(e *Endpoint) string {
		return fmt.Sprintf("%s-%s", e.Method, e.Path)
	}
	index := map[string]int{}
	for i, e := range origin {
		index[keyFn(e)] = i
	}
	return func(dst []*Endpoint, item *Endpoint) []*Endpoint {
		idx, ok := index[keyFn(item)]
		if !ok {
			return append([]*Endpoint{item}, dst...)
		}
		dst[idx] = item
		return dst
	}
}

func (f *FileLoader) Watch(fn OnChange) {
	slog.Info("add config file change event handler")
	f.lock.Lock()
	f.onChangeHandlers = append(f.onChangeHandlers, fn)
	f.lock.Unlock()

	// 监听器只能在首个 reload handler 就绪后启动，避免启动期间把一次
	// 配置变化当成“已处理”却没有任何消费者应用它。
	f.watchOnce.Do(func() {
		watchCtx, cancel := context.WithCancel(context.Background())
		f.lock.Lock()
		f.watchCancel = cancel
		f.lock.Unlock()
		go f.watchproc(watchCtx)
	})
}

func (f *FileLoader) executeLoader() error {
	slog.Info("execute config loader")
	f.lock.RLock()
	defer f.lock.RUnlock()

	var chainedError error
	for _, fn := range f.onChangeHandlers {
		if err := fn(); err != nil {
			slog.Error(fmt.Sprintf("execute config loader error on handler: %+v: %+v", fn, err))
			chainedError = errors.New(err.Error())
		}
	}
	return chainedError
}

func (f *FileLoader) watchproc(ctx context.Context) {
	slog.Info("start watch config file")
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second * 5):
		}
		func() {
			sha256hex, pfHash, err := f.configSHA256()
			if err != nil {
				slog.Error(fmt.Sprintf("watch config file error: %+v", err))
				return
			}
			if sha256hex != f.confSHA256 || !reflect.DeepEqual(pfHash, f.priorityConfigHash) {
				slog.Info(fmt.Sprintf("config file changed, reload config, last sha256: %s, new sha256: %s, last pfHash: %+v, new pfHash: %+v", f.confSHA256, sha256hex, f.priorityConfigHash, pfHash))
				if err := f.executeLoader(); err != nil {
					slog.Error(fmt.Sprintf("execute config loader error with new sha256: %s: %+v, config digest will not be changed until all loaders are succeeded", sha256hex, err))
					return
				}
				f.confSHA256 = sha256hex
				f.priorityConfigHash = pfHash
				return
			}
		}()
	}
}

func (f *FileLoader) Close() {
	f.lock.RLock()
	cancel := f.watchCancel
	f.lock.RUnlock()
	if cancel != nil {
		cancel()
	}
}

type InspectFileLoader struct {
	ConfPath           string            `json:"confPath"`
	ConfSHA256         string            `json:"confSha256"`
	PriorityConfigHash map[string]string `json:"priorityConfigHash"`
	OnChangeHandlers   int64             `json:"onChangeHandlers"`
}

func (f *FileLoader) DebugHandler() http.Handler {
	debugMux := http.NewServeMux()
	debugMux.HandleFunc("/debug/config/inspect", func(rw http.ResponseWriter, r *http.Request) {
		out := &InspectFileLoader{
			ConfPath:           f.confPath,
			ConfSHA256:         f.confSHA256,
			PriorityConfigHash: f.priorityConfigHash,
			OnChangeHandlers:   int64(len(f.onChangeHandlers)),
		}
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(out)
	})
	debugMux.HandleFunc("/debug/config/load", func(rw http.ResponseWriter, r *http.Request) {
		out, err := f.Load(context.Background())
		if err != nil {
			rw.WriteHeader(http.StatusInternalServerError)
			_, _ = rw.Write([]byte(err.Error()))
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(out)
	})
	debugMux.HandleFunc("/debug/config/version", func(rw http.ResponseWriter, r *http.Request) {
		out, err := f.Load(context.Background())
		if err != nil {
			rw.WriteHeader(http.StatusInternalServerError)
			_, _ = rw.Write([]byte(err.Error()))
			return
		}
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(map[string]any{
			"version": out.Version,
		})
	})
	return debugMux
}
