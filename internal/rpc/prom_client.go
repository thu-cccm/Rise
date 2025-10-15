package rpc

import (
	"context"
	"sync"
	"time"

	"nova/internal/conf"
	"nova/internal/kit/cprometheus"

	promclient "github.com/prometheus-operator/prometheus-operator/pkg/client/versioned"
	"sigs.k8s.io/controller-runtime/pkg/client/config"
)

type IPromClient interface {
	Client() (*promclient.Clientset, error)
	CPromClient() (*cprometheus.Client, error)
}

type PromClient struct {
	config          *conf.Bootstrap
	clientOnce      sync.Once
	cPromClientOnce sync.Once
	client          *promclient.Clientset
	cPromClient     *cprometheus.Client
	clientErr       error
	cPromClientErr  error
}

func NewPromClient(ctx context.Context, c *conf.Bootstrap) IPromClient {
	return &PromClient{
		config: c,
	}
}

func (r *PromClient) Client() (*promclient.Clientset, error) {
	r.clientOnce.Do(func() {
		r.client, r.clientErr = promclient.NewForConfig(config.GetConfigOrDie())
	})
	return r.client, r.clientErr
}

func (r *PromClient) CPromClient() (*cprometheus.Client, error) {
	r.cPromClientOnce.Do(func() {
		timeout, err := time.ParseDuration(r.config.Prometheus.Timeout)
		if err != nil {
			r.cPromClientErr = err
			return
		}
		r.cPromClient, r.cPromClientErr = cprometheus.NewClient(r.config.Prometheus.Address, timeout, r.config.Prometheus.Auth)
	})
	return r.cPromClient, r.cPromClientErr
}
