package abdb

import (
	"context"

	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/zae"
)

type AbKV struct {
	AbParams []AbParam `inject:"params"`
	clients  map[string]*client.ZlabClient
}

func NewAbKV(abParams []AbParam) *AbKV {
	prodEnv := zae.IsProdEnv()
	clients := make(map[string]*client.ZlabClient)
	for _, param := range abParams {
		domain := param.Domain
		if labClient, err := client.NewClient(domain); err == nil {
			clients[domain] = labClient
		} else if prodEnv {
			log.Fatalf(context.Background(), "init lab Client by domain, domain: %s error: %v", domain, err)
		}
	}

	return &AbKV{
		AbParams: abParams,
		clients:  clients,
	}
}

func (r *AbKV) InitKV(config map[string]string) (any, error) {
	prodEnv := zae.IsProdEnv()
	r.clients = make(map[string]*client.ZlabClient)
	for _, param := range r.AbParams {
		domain := param.Domain
		if labClient, err := client.NewClient(domain); err == nil {
			r.clients[domain] = labClient
		} else if prodEnv {
			log.Fatalf(context.Background(), "init lab Client by domain, domain: %s error: %v", domain, err)
		}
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
