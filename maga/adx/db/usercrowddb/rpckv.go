package usercrowddb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/rpc/dmpprod"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type RPCKV struct {
	Cache  cache.Cache        `inject:"cache"`
	Client *dmpprod.RPCClient `inject:"grpc"`
}

func (r *RPCKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, bool](r.Cache, r)
	}
	return r, nil
}

func (r *RPCKV) Get(ctx context.Context, key Key) (bool, error) {
	resp, err := r.Client.GetCrowdQuery(ctx, key.MemberID, []string{key.CrowdID})
	if err != nil || resp.Data == nil {
		return false, fmt.Errorf("user core rpc fail, error: %w", err)
	}
	for crowd, inCrowds := range resp.Data {
		if crowd == key.CrowdID {
			return inCrowds, nil
		}
	}
	return false, nil
}

func (r *RPCKV) Set(_ context.Context, _ Key, _ bool) error {
	return nil
}

func (r *RPCKV) Del(_ context.Context, _ Key) error {
	return nil
}
