package abdb

import (
	"context"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type AbKV struct {
	AbParams []AbParam `inject:"params"`
	clients  map[string]*client.ZlabClient
}

func (r *AbKV) InitKV(config map[string]string) (any, error) {
	r.clients = make(map[string]*client.ZlabClient)
	for _, param := range r.AbParams {
		domain := param.Domain
		labClient, err := client.NewClient(domain)
		if err != nil {
			return nil, err
		}
		r.clients[domain] = labClient
	}
	return r, nil
}

func (r *AbKV) Get(ctx context.Context, user Key) (map[string]string, error) {
	res := make(map[string]string)
	for _, param := range r.AbParams {
		cli, ok := r.clients[param.Domain]
		if !ok {
			log.Error(ctx, "domain client not exist")
			continue
		}
		key := param.Domain + ":" + param.ID
		res[key] = cli.GetParam(&model.UserContext{ClientID: user.ClientID, MemberID: user.MemberID}, param.ID, param.Default)
	}
	return res, nil
}

func (r *AbKV) Set(ctx context.Context, user Key, v map[string]string) error {
	return nil
}

func (r *AbKV) Del(ctx context.Context, user Key) error {
	return nil
}

func NewAbKV(abParams []AbParam) *AbKV {
	clients := make(map[string]*client.ZlabClient)
	for _, param := range abParams {
		domain := param.Domain
		labClient, err := client.NewClient(domain)
		if err != nil {
			log.Fatalf(context.Background(), "init lab Client by domain, domain: %s error: %v", domain, err)
		}
		clients[domain] = labClient
	}

	return &AbKV{
		AbParams: abParams,
		clients:  clients,
	}
}
