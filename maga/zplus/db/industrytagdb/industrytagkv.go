package industrytagdb

import (
	"context"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/cafe/config"
)

const (
	apolloKeyContentTag   = "content_tag"
	apolloNamespaceCustom = "custom"
	kvsLen                = 2
)

type IndustryTagKV struct {
	data map[int64]int64
}

func NewIndustryTagKV() *IndustryTagKV {
	kv := &IndustryTagKV{}
	kv.getFromApollo()
	return kv
}

func (kv *IndustryTagKV) InitKV(config map[string]string) (any, error) {
	kv.getFromApollo()
	return kv, nil
}

func (kv *IndustryTagKV) getFromApollo() {
	val := config.GetString(apolloKeyContentTag, "")
	if val == "" {
		return
	}

	parseFunc := func(data string) map[int64]int64 {
		resp := make(map[int64]int64)
		for _, splitedVal := range strings.Split(data, ",") {
			kvs := strings.Split(splitedVal, ":")
			if len(kvs) != kvsLen {
				continue
			}

			key, _ := strconv.ParseInt(kvs[0], 10, 64)
			v, _ := strconv.ParseInt(kvs[1], 10, 64)
			resp[key] = v
		}

		return resp
	}
	kv.data = parseFunc(val)
	config.MonitorNamespace(apolloNamespaceCustom, func(key string, changeType config.ChangeType, change *config.Change) {
		if key == apolloKeyContentTag && changeType == config.MODIFY {
			parseFunc(change.NewValue)
		}
	})
}

func (kv *IndustryTagKV) Get(ctx context.Context, key int64) (int64, error) {
	return kv.data[key], nil
}

func (kv *IndustryTagKV) Set(ctx context.Context, key int64, val int64) error {
	return nil
}

func (kv *IndustryTagKV) Del(ctx context.Context, key int64) error {
	return nil
}
