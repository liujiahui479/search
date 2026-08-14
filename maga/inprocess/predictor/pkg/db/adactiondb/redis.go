package adactiondb

import (
	"context"
	"errors"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
)

type Key struct {
	AdID     int64
	RedisKey string
}

type adActionKV struct {
	rdb redis.Client
}

func NewAdActionKV(rdb redis.Client) *adActionKV {
	return &adActionKV{
		rdb: rdb,
	}
}

//nolint:misspell
func (c *adActionKV) Get(ctx context.Context, keys []Key) (map[Key]*ad.AdActionStatisticMetric, error) {
	cmds := make([]*redis.SliceCmd, 0, len(keys))
	_, err := c.rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, key := range keys {
			cmds = append(cmds, p.HMGet(ctx, key.RedisKey, "views", "clicks", "installations", "install_successs", "costs", "formSubmits", "x_submits", "x_asks", "regeds", "payments", "impressions", "x_wxcopys"))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(cmds) != len(keys) {
		return nil, errors.New("not equal")
	}
	result := make(map[Key]*ad.AdActionStatisticMetric, len(keys))
	for idx, cmd := range cmds {
		action := &ad.AdActionStatisticMetric{}
		list, err := cmd.Result()
		if err != nil {
			continue
		}
		if len(list) != 12 {
			continue
		}
		action.View = convertInt64(list[0])
		action.Click = convertInt64(list[1])
		action.Installation = convertInt64(list[2])
		action.InstallSuccess = convertInt64(list[3])
		action.Cost = convertFloat64(list[4])
		{
			v1 := convertInt64(list[5])
			v11 := int64(0)
			if v1 != nil {
				v11 = *v1
			}
			v2 := convertInt64(list[6])
			v22 := int64(0)
			if v2 != nil {
				v22 = *v2
			}
			v3 := v11 + v22
			action.FormSubmit = &v3
		}
		action.XAsk = convertInt64(list[7])
		action.Reged = convertInt64(list[8])
		action.Payment = convertInt64(list[9])
		action.Impression = convertInt64(list[10])
		action.WxFollow = convertInt64(list[11])

		result[keys[idx]] = action
	}
	return result, nil
}

func (c *adActionKV) Set(ctx context.Context, kvs map[Key]*ad.AdActionStatisticMetric) error {
	return nil
}

func (c *adActionKV) Del(ctx context.Context, keys []Key) error {
	return nil
}

func convertInt64(a interface{}) *int64 {
	t1, ok := a.(string)
	if ok {
		t2, err := strconv.ParseInt(t1, 10, 64)
		if err == nil {
			return &t2
		}
	}
	t2 := int64(0)
	return &t2
}

func convertFloat64(a interface{}) *float64 {
	t1, ok := a.(string)
	if ok {
		t2, err := strconv.ParseFloat(t1, 64)
		if err == nil {
			return &t2
		}
	}
	t2 := float64(0)
	return &t2
}
