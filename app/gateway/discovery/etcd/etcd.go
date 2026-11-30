package etcd

import (
	"net/url"
	"strings"

	"github.com/aqcool/cool-platform/app/gateway/discovery"
	"github.com/go-kratos/kratos/contrib/registry/etcd/v3"
	"github.com/go-kratos/kratos/v3/registry"
	clientv3 "go.etcd.io/etcd/client/v3"
)

func init() {
	discovery.Register("etcd", New)
}

func New(dsn *url.URL) (registry.Discovery, error) {
	// 解析 etcd 端点
	// 格式: etcd://127.0.0.1:2379?username=xxx&password=xxx
	endpoints := strings.Split(dsn.Host, ",")
	if len(endpoints) == 0 {
		endpoints = []string{"127.0.0.1:2379"}
	}

	cfg := clientv3.Config{
		Endpoints: endpoints,
	}

	// 从查询参数获取认证信息
	username := dsn.Query().Get("username")
	password := dsn.Query().Get("password")
	if username != "" && password != "" {
		cfg.Username = username
		cfg.Password = password
	}

	client, err := clientv3.New(cfg)
	if err != nil {
		return nil, err
	}

	return etcd.New(client), nil
}
