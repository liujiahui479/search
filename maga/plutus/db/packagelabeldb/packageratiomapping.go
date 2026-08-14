package packagelabeldb

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const packageRatioMappingKey = "package_ratio_mapping"

type PackageRatioMappingKV struct {
	Redis redis.Client `inject:"redis"`

	data []string
}

func (kv *PackageRatioMappingKV) InitKV(_ map[string]string) (any, error) {
	kv.load(context.Background())
	go kv.asyncLoad()
	return kv, nil
}

func (kv *PackageRatioMappingKV) Get(k int) string {
	if k < 0 || k >= len(kv.data) {
		return ""
	}
	return kv.data[k]
}

func (kv *PackageRatioMappingKV) asyncLoad() {
	for {
		time.Sleep(reloadInterval)
		kv.load(context.Background())
	}
}

func (kv *PackageRatioMappingKV) load(ctx context.Context) {
	val, err := kv.Redis.Get(ctx, packageRatioMappingKey).Result()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf(ctx, "packageratiomapping: get key=%s err=%v", packageRatioMappingKey, err)
		}
		return
	}
	if val == "" {
		return
	}
	var data []string
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		log.Errorf(ctx, "packageratiomapping: unmarshal key=%s err=%v", packageRatioMappingKey, err)
		return
	}
	kv.data = data
}
