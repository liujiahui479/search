package abdb

import (
	"context"
	"git.in.zhihu.com/data/zlab-go/client"
	"git.in.zhihu.com/data/zlab-go/client/model"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type HyperAbKV struct {
	AbParams []AbParam `inject:"params"`
	clients  map[string]*client.ZlabClient
}

func (r *HyperAbKV) InitKV(config map[string]string) (any, error) {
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

func NewHyperAbKV(abParams []AbParam) *HyperAbKV {
	clients := make(map[string]*client.ZlabClient)
	for _, param := range abParams {
		domain := param.Domain
		labClient, err := client.NewClient(domain)
		if err != nil {
			log.Fatalf(context.Background(), "init lab Client by domain, domain: %s error: %v", domain, err)
		}
		clients[domain] = labClient
	}

	return &HyperAbKV{
		AbParams: abParams,
		clients:  clients,
	}
}

func (r *HyperAbKV) Get(ctx context.Context, user Key) (map[string]*HyperExpVal, error) {
	res := make(map[string]*HyperExpVal, len(r.AbParams))
	for _, param := range r.AbParams {
		cli, ok := r.clients[param.Domain]
		if !ok {
			log.Error(ctx, "domain client not exist")
			continue
		}
		key := param.Domain + ":" + param.ID
		res[key] = r.parseDetail(param, cli.GetParamDetail(&model.UserContext{ClientID: user.ClientID, MemberID: user.MemberID}, param.ID))
	}

	return res, nil
}

func (r *HyperAbKV) parseDetail(param AbParam, detail *model.Detail) *HyperExpVal {
	hyperExpVal := &HyperExpVal{
		ExpVal:    param.Default,
		ValDetail: "",
	}
	if detail == nil {
		return hyperExpVal
	}

	if expVal, ok := detail.Params[param.ID]; ok && expVal != "" {
		hyperExpVal.ExpVal = expVal
	}
	hyperExpVal.ValDetail = detail.HyperParams
	return hyperExpVal
}

func (r *HyperAbKV) Set(ctx context.Context, user Key, v map[string]*HyperExpVal) error {
	return nil
}

func (r *HyperAbKV) Del(ctx context.Context, user Key) error {
	return nil
}
