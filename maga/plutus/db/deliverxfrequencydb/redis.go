package deliverxfrequencydb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
)

type RedisDB struct {
	RedisClient redis.Client `inject:"redis"`
	ZMFreqRedis redis.Client `inject:"zm_freq_redis"`
	RewardRedis redis.Client `inject:"reward_redis"`
}

func (rdb *RedisDB) InitKV(config map[string]string) (any, error) {
	return rdb, nil
}

func (rdb *RedisDB) Get(ctx context.Context, keys []string) ([]map[int64][]int64, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	pipe := rdb.RedisClient.Pipeline()
	cmds := make([]*redis.StringSliceCmd, 0, len(keys))
	for _, k := range keys {
		cmds = append(cmds, pipe.LRange(ctx, k, -1000, -1))
	}
	_, e := pipe.Exec(ctx)

	if errors.Is(e, redis.Nil) {
		return nil, nil
	}

	if e != nil {
		return nil, e
	}
	ret := make([]map[int64][]int64, 0, len(cmds))
	minTimestamp := time.Now().Add(-time.Hour * 24).Unix()
	for _, cmd := range cmds {
		vals, e := cmd.Result()
		if e != nil {
			if errors.Is(e, redis.Nil) {
				ret = append(ret, map[int64][]int64{})
			} else {
				return nil, e
			}
			continue
		}
		data, e := rdb.parseValue(vals, minTimestamp)
		if e != nil {
			return nil, e
		}
		ret = append(ret, data)
	}
	return ret, nil
}

func (rdb *RedisDB) GetZMFreq(ctx context.Context, keys string) (map[int64][]int64, error) {
	if keys == "" {
		return nil, nil
	}

	vals, e := rdb.ZMFreqRedis.LRange(ctx, keys, -1000, -1).Result()
	if errors.Is(e, redis.Nil) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}

	minTimestamp := time.Now().Add(-time.Hour * 24).Unix()
	data, e := rdb.parseValue(vals, minTimestamp)
	if e != nil {
		return nil, e
	}

	return data, nil
}

func (rdb *RedisDB) GetReward(ctx context.Context, downloadKey, tuneupKey string) (download map[int64][]int64, tuneup map[int64][]int64, err error) {
	now := time.Now()
	pipe := rdb.RewardRedis.Pipeline()
	downloadCmd := pipe.ZRangeByScoreWithScores(ctx, downloadKey, &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-time.Hour*24*30).Unix(), 10),
		Max: "+inf",
	})
	tuneupCmd := pipe.ZRangeByScoreWithScores(ctx, tuneupKey, &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-time.Hour*24).Unix(), 10),
		Max: "+inf",
	})
	_, e := pipe.Exec(ctx)
	if e != nil && !errors.Is(e, redis.Nil) {
		return nil, nil, e
	}
	download, e = rdb.parseZSetValue(downloadCmd)
	if e != nil {
		return nil, nil, e
	}
	tuneup, e = rdb.parseZSetValue(tuneupCmd)
	if e != nil {
		return nil, nil, e
	}

	return download, tuneup, nil
}

func (rdb *RedisDB) parseZSetValue(cmd *redis.ZSliceCmd) (map[int64][]int64, error) {
	if cmd == nil {
		return map[int64][]int64{}, nil
	}
	vals, e := cmd.Result()
	if e != nil {
		if errors.Is(e, redis.Nil) {
			return map[int64][]int64{}, nil
		}
		return nil, e
	}
	data := make(map[int64][]int64, len(vals))
	for _, val := range vals {
		member, ok := val.Member.(string)
		if !ok {
			continue
		}
		id, e := strconv.ParseInt(member, 10, 64)
		if e != nil {
			continue
		}
		data[id] = append(data[id], int64(val.Score))
	}
	return data, nil
}

func (rdb *RedisDB) parseValue(vals []string, minTimestamp int64) (map[int64][]int64, error) {
	data := make(map[int64][]int64, len(vals))
	for _, val := range vals {
		vs := strings.Split(val, "|")
		if len(vs) != 2 {
			return nil, fmt.Errorf("invalid value: %s", val)
		}
		id, e := strconv.ParseInt(vs[0], 10, 64)
		if e != nil {
			return nil, e
		}
		timestamp, e := strconv.ParseInt(vs[1], 10, 64)
		if e != nil {
			return nil, e
		}
		if timestamp > minTimestamp {
			data[id] = append(data[id], timestamp)
		}
	}
	return data, nil
}
