package packagelabeldb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	redisKeyFmt    = "package_label_%d"
	reloadInterval = time.Hour
	maxRetry       = 3
)

type PackageLabel struct {
	PackageName     string `json:"packageName"`
	PID             string `json:"pId"`
	FirstLevelLabel string `json:"firstLevelLabel"`
}

type PackageLabelKV struct {
	Redis redis.Client `inject:"redis"`

	data map[string]*PackageLabel
}

func (kv *PackageLabelKV) InitKV(_ map[string]string) (any, error) {
	kv.load(context.Background())
	go kv.asyncLoad()
	return kv, nil
}

func (kv *PackageLabelKV) Get(pID string) *PackageLabel {
	return kv.data[pID]
}

func (kv *PackageLabelKV) asyncLoad() {
	for {
		time.Sleep(reloadInterval)
		kv.load(context.Background())
	}
}

func (kv *PackageLabelKV) load(ctx context.Context) {
	data := make(map[string]*PackageLabel)
	for n := 0; ; n++ {
		key := fmt.Sprintf(redisKeyFmt, n)

		val, stop, err := kv.getWithRetry(ctx, key)
		if err != nil {
			log.Errorf(ctx, "packagelabel: get key=%s failed after %d retries: %v", key, maxRetry, err)
			continue
		}
		if stop {
			break
		}

		var items []*PackageLabel
		if jsonErr := json.Unmarshal([]byte(val), &items); jsonErr != nil {
			log.Errorf(ctx, "packagelabel: unmarshal key=%s err=%v", key, jsonErr)
			continue
		}
		for _, item := range items {
			if item != nil && item.PID != "" {
				data[item.PID] = item
			}
		}
	}
	kv.data = data
}

func (kv *PackageLabelKV) getWithRetry(ctx context.Context, key string) (val string, stop bool, err error) {
	for attempt := range maxRetry {
		val, err = kv.Redis.Get(ctx, key).Result()
		if err == nil {
			return val, val == "", nil
		}
		if errors.Is(err, redis.Nil) {
			return "", true, nil
		}
		log.Warnf(ctx, "packagelabel: get key=%s attempt=%d/%d err=%v", key, attempt+1, maxRetry, err)
	}
	return "", false, err
}
