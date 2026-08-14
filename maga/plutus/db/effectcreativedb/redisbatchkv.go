package effectcreativedb

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	redigo "github.com/go-redis/redis/v8"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type CreativeEffectRollingBatchKV struct {
	RedisClient redis.Client `inject:"Redis"`
	Cache       cache.Cache  `inject:"cache"`
}

func (k *CreativeEffectRollingBatchKV) InitKV(config map[string]string) (any, error) {

	if k.Cache.Capacity > 0 {
		return cache.NewBatchCache[int64, *CreativeRollingStats](k.Cache, k)
	}
	return k, nil
}

func (*CreativeEffectRollingBatchKV) parseCreativeRollingHMGetVals(vals []interface{}) (*CreativeRollingStats, error) {
	if len(vals) != len(creativeRollingRedisFields) {
		return nil, fmt.Errorf("effectcreativedb: HMGet len=%d want %d", len(vals), len(creativeRollingRedisFields))
	}
	return &CreativeRollingStats{
		View1D:        cast.ToInt64(vals[0]),
		View3D:        cast.ToInt64(vals[1]),
		View7D:        cast.ToInt64(vals[2]),
		View30D:       cast.ToInt64(vals[3]),
		Click1D:       cast.ToInt64(vals[4]),
		Click3D:       cast.ToInt64(vals[5]),
		Click7D:       cast.ToInt64(vals[6]),
		Click30D:      cast.ToInt64(vals[7]),
		Install1D:     cast.ToInt64(vals[8]),
		Install3D:     cast.ToInt64(vals[9]),
		Install7D:     cast.ToInt64(vals[10]),
		Install30D:    cast.ToInt64(vals[11]),
		Payment1D:     cast.ToInt64(vals[12]),
		Payment3D:     cast.ToInt64(vals[13]),
		Payment7D:     cast.ToInt64(vals[14]),
		Payment30D:    cast.ToInt64(vals[15]),
		Cost1D:        cast.ToFloat64(vals[16]),
		Cost3D:        cast.ToFloat64(vals[17]),
		Cost7D:        cast.ToFloat64(vals[18]),
		Cost30D:       cast.ToFloat64(vals[19]),
		PaymentAmt1D:  cast.ToFloat64(vals[20]),
		PaymentAmt3D:  cast.ToFloat64(vals[21]),
		PaymentAmt7D:  cast.ToFloat64(vals[22]),
		PaymentAmt30D: cast.ToFloat64(vals[23]),
		View1H:        cast.ToInt64(vals[24]),
		View3H:        cast.ToInt64(vals[25]),
		Click1H:       cast.ToInt64(vals[26]),
		Click3H:       cast.ToInt64(vals[27]),
		Install1H:     cast.ToInt64(vals[28]),
		Install3H:     cast.ToInt64(vals[29]),
		Payment1H:     cast.ToInt64(vals[30]),
		Payment3H:     cast.ToInt64(vals[31]),
		Cost1H:        cast.ToFloat64(vals[32]),
		Cost3H:        cast.ToFloat64(vals[33]),
		PaymentAmt1H:  cast.ToFloat64(vals[34]),
		PaymentAmt3H:  cast.ToFloat64(vals[35]),
	}, nil
}

func (k *CreativeEffectRollingBatchKV) Get(ctx context.Context, creativeIDs []int64) (map[int64]*CreativeRollingStats, error) {
	seen := make(map[int64]struct{}, len(creativeIDs))
	uniq := make([]int64, 0, len(creativeIDs))
	for _, id := range creativeIDs {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniq = append(uniq, id)
	}
	if len(uniq) == 0 {
		return map[int64]*CreativeRollingStats{}, nil
	}

	out := make(map[int64]*CreativeRollingStats, len(uniq))
	for start := 0; start < len(uniq); start += batchHMGetPageSize {
		end := start + batchHMGetPageSize
		if end > len(uniq) {
			end = len(uniq)
		}
		chunk := uniq[start:end]
		cmds := make([]*redigo.SliceCmd, 0, len(chunk))
		_, err := k.RedisClient.Pipelined(ctx, func(p redis.Pipeliner) error {
			for _, id := range chunk {
				key := fmt.Sprintf(redisKeyFmt, strconv.FormatInt(id, 10))
				cmds = append(cmds, p.HMGet(ctx, key, creativeRollingRedisFields...))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		for i, id := range chunk {
			if i >= len(cmds) {
				break
			}
			vals, err := cmds[i].Result()
			if err != nil {
				continue
			}
			st, err := k.parseCreativeRollingHMGetVals(vals)
			if err != nil {
				continue
			}
			out[id] = st
		}
	}
	return out, nil
}

func (*CreativeEffectRollingBatchKV) Set(_ context.Context, _ map[int64]*CreativeRollingStats) error {
	return nil
}

func (*CreativeEffectRollingBatchKV) Del(_ context.Context, _ []int64) error {
	return nil
}
