package peaction

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
)

type peActionKV struct {
	rdb redis.Client
}

func (p *peActionKV) Get(ctx context.Context, keys []string) (map[string]*ad.AdStatisticMetricEntry, error) {
	cmds := make([]*redis.SliceCmd, 0, len(keys))
	_, err := p.rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, key := range keys {
			cmds = append(cmds, p.HMGet(ctx, key, "impressions", "views", "clicks"))
		}
		return nil
	})
	if len(cmds) != len(keys) {
		return nil, fmt.Errorf("not equal")
	}
	if err != nil {
		return nil, err
	}

	result := make(map[string]*ad.AdStatisticMetricEntry, len(keys))
	for index, cmd := range cmds {
		a, err := cmd.Result()
		if err != nil {
			continue
		}
		if len(a) != 3 {
			continue
		}
		peAction := &ad.AdStatisticMetricEntry{}

		impressions1, ok := a[0].(string)
		if ok {
			impressions2, err := strconv.ParseInt(impressions1, 10, 64)
			if err == nil {
				peAction.Impressions = &impressions2
			}
		}

		view1, ok := a[1].(string)
		if ok {
			view2, err := strconv.ParseInt(view1, 10, 64)
			if err == nil {
				peAction.View = &view2
			}
		}

		click1, ok := a[2].(string)
		if ok {
			click2, err := strconv.ParseInt(click1, 10, 64)
			if err == nil {
				peAction.Click = &click2
			}
		}
		result[keys[index]] = peAction
	}

	return result, nil
}

func (p *peActionKV) Set(ctx context.Context, kvs map[string]*ad.AdStatisticMetricEntry) error {
	return nil
}

func (p *peActionKV) Del(ctx context.Context, keys []string) error {
	return nil
}

func NewPeActionKV(rdb redis.Client) *peActionKV {
	return &peActionKV{
		rdb: rdb,
	}
}
