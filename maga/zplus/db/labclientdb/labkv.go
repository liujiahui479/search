package labclientdb

import (
	"context"
	"fmt"
	"sync"

	"git.in.zhihu.com/data/zlab-go/client"
)

type LabClientKV struct {
	clients map[string]*client.ZlabClient
	lock    sync.RWMutex
}

func (r *LabClientKV) InitKV(config map[string]string) (any, error) {
	r.clients = make(map[string]*client.ZlabClient)
	return r, nil
}

func New() *LabClientKV {
	return &LabClientKV{
		clients: make(map[string]*client.ZlabClient),
	}
}

func (r *LabClientKV) Get(ctx context.Context, domain string) (*client.ZlabClient, error) {

	if cli, ok := r.getFromCache(domain); ok {
		return cli, nil
	}

	r.lock.Lock()
	defer r.lock.Unlock()

	if cli, ok := r.clients[domain]; ok {
		return cli, nil
	}

	newClient, err := client.NewClient(domain)
	if err != nil {
		return nil, fmt.Errorf("init lab domain client err: %w", err)
	}
	r.clients[domain] = newClient
	return newClient, nil
}

func (r *LabClientKV) getFromCache(domain string) (*client.ZlabClient, bool) {
	r.lock.RLock()
	defer r.lock.RUnlock()
	cli, ok := r.clients[domain]
	return cli, ok
}

func (r *LabClientKV) Set(ctx context.Context, k string, v *client.ZlabClient) error {

	panic("implement me")
}

func (r *LabClientKV) Del(ctx context.Context, k string) error {

	panic("implement me")
}
