package ordercvrdb

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/go/base/redis"
)

type EcpcOrderCvrKV struct {
	Rdb redis.Client `inject:"redis"`

	WindowSize int `inject:"windowSize"`
}

func (r *EcpcOrderCvrKV) Get(ctx context.Context, keys []int64) (map[int64]float64, error) {
	cmds := make([]*redis.StringSliceCmd, 0, len(keys))
	_, err := r.Rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, key := range keys {
			cmds = append(cmds, p.LRange(ctx, strconv.FormatInt(key, 10), 0, int64(r.WindowSize-1)))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	res := make(map[int64]float64, len(keys))

	for idx, key := range keys {
		vals, err := cmds[idx].Result()
		if err != nil {
			continue
		}
		if len(vals) != r.WindowSize {
			continue
		}
		var sum float64
		for _, val := range vals {
			v, _ := strconv.ParseFloat(val, 64)
			sum += v
		}
		res[key] = sum / float64(len(vals))
	}
	return res, nil
}

func (r *EcpcOrderCvrKV) Set(ctx context.Context, kvs map[int64]float64) error {
	_, err := r.Rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		for k, v := range kvs {
			key := strconv.FormatInt(k, 10)
			_, err := p.LPush(ctx, key, v).Result()
			if err != nil {
				return fmt.Errorf("set ecpc order cvr to redis failed, key: %s, value: %f, err: %w", key, v, err)
			}
			_, err = p.LTrim(ctx, key, 0, int64(r.WindowSize-1)).Result()
			if err != nil {
				return fmt.Errorf("trim ecpc order cvr list failed, key: %s, err: %w", key, err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *EcpcOrderCvrKV) Del(ctx context.Context, keys []int64) error {

	panic("implement me")
}

func NewEcpcOrderCvrKV(rdb redis.Client, redisListSize int) *EcpcOrderCvrKV {
	log.Warnf(context.Background(), "NewEcpcOrderCvrKV: redisListSize: %d", redisListSize)
	return &EcpcOrderCvrKV{
		Rdb:        rdb,
		WindowSize: redisListSize,
	}
}

func (r *EcpcOrderCvrKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}
