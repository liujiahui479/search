package forwarddb

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/utils"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/maps"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
)

type forwardKV[T any] struct {
	name          string
	processingKey string
	hashFields    []string
	mapCast       *MapCast
	cacheClient   redis.Cmdable
	data          map[string]T
}

func NewForwardKV[T any](cacheClient redis.Cmdable, mapCast *MapCast, hashFields []string,
	processingKey, name string,
) *forwardKV[T] {
	kv := &forwardKV[T]{
		name:          name,
		processingKey: processingKey,
		hashFields:    hashFields,
		mapCast:       mapCast,
		cacheClient:   cacheClient,
		data:          make(map[string]T, maxDataCount),
	}

	kv.syncData()
	utils.SafelyGo(func() {
		for {
			time.Sleep(time.Duration(syncIntervalSeconds+rand.Intn(syncRandSeconds)) * time.Second)
			kv.syncData()
		}
	}, func(err error) {
	})

	return kv
}

func (kv *forwardKV[T]) syncData() {
	ctx := context.Background()
	ids, err := kv.getProcessingIDs(ctx)
	if err != nil {
		log.Errorf(ctx, "[SyncDataErr] kv: %s sync data err: %+v", kv.name, err)
		return
	}

	data := kv.getValsByID(ctx, ids)
	statsd.TimeInMilliseconds(metricName(kv.name), float64(len(data)))
	if len(data) > 0 {
		kv.data = data
	}
}

func metricName(name string) string {
	return strings.Join([]string{
		"zplus-engine", "sync",
		"element", name,
	}, ".")
}

func (kv *forwardKV[T]) getProcessingIDs(ctx context.Context) ([]string, error) {
	ids := make([]string, 0, maxProcessingCount)
	var cursor uint64
	for {
		processingIDs, newCursor, err := kv.cacheClient.SScan(ctx, kv.processingKey, cursor, "", sscanCount).Result()
		if err != nil {
			return ids, err
		}

		ids = append(ids, processingIDs...)
		if newCursor == 0 {
			break
		}

		cursor = newCursor
	}

	return ids, nil
}

func (kv *forwardKV[T]) getValsByID(ctx context.Context, ids []string) map[string]T {
	result := make(map[string]T, len(ids))
	pages := slices.Paginate(ids, pageSize)
	for _, subIDs := range pages {
		subVals, err := kv.getValsBySubIDs(ctx, subIDs)
		if err != nil {
			log.Errorf(ctx, "[getCtsByIDErr] kv: %s err: %+v", kv.name, err)
			continue
		}

		result = maps.Merge(result, subVals)
	}

	return result
}

func (kv *forwardKV[T]) getValsBySubIDs(ctx context.Context, ids []string) (map[string]T, error) {
	cmds := make([]*redis.SliceCmd, 0, len(ids))
	_, err := kv.cacheClient.Pipelined(ctx, func(pipeliner redis.Pipeliner) error {
		for _, id := range ids {
			cmds = append(cmds, pipeliner.HMGet(ctx, fmt.Sprintf("%s%s", indexForwardPrefix, id), kv.hashFields...))
		}

		return nil
	})
	if err != nil {
		return map[string]T{}, err
	}

	vals := make(map[string]T, len(cmds))
	for i, cmd := range cmds {
		resp, err := cmd.Result()
		if err != nil || len(resp) != len(kv.hashFields) {
			log.Warnf(ctx, "[getValsBySubIDsErr] kv: %s err: %+v or resp len: %d not equal hash fields len: %d", kv.name, err, len(resp), len(kv.hashFields))
			continue
		}

		var v T
		iVal, err := kv.mapCast.Cast(v, kv.hashFields, resp)
		if err != nil {
			continue
		}

		if val, ok := iVal.(T); ok {
			vals[ids[i]] = val
		}
	}
	return vals, nil
}

func (kv *forwardKV[T]) Get(ctx context.Context, k string) (T, error) {
	return kv.data[k], nil
}

func (kv *forwardKV[T]) Set(ctx context.Context, k string, v T) error {
	return nil
}

func (kv *forwardKV[T]) Del(ctx context.Context, k string) error {
	return nil
}
