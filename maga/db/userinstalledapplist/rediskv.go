package userinstalledapplist

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
	"github.com/spf13/cast"
)

type RedisKV struct {
	Cache cache.Cache  `inject:"cache"`
	Redis redis.Client `inject:"redis"`
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewCache[Key, []string](r.Cache, r)
	}
	return r, nil
}

func (r *RedisKV) Get(ctx context.Context, k Key) ([]string, error) {
	if k.UserID == 0 || k.Platform == "" {
		return nil, nil
	}
	key := fmt.Sprintf("ad-adx:member-applist:platform:%d", k.UserID)
	data, err := r.Redis.HMGet(ctx, key, k.Platform).Result()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) != 1 {
		return nil, nil
	}
	appList := cast.ToString(data[0])
	if appList == "" {
		return nil, nil
	}
	installApplist := strings.Split(appList, ",")
	switch k.Platform {
	case "ios", "ipad":
		installApplist = r.getIOSPackageNameForSchema(installApplist)
	}
	return installApplist, nil
}

func (r *RedisKV) getIOSPackageNameForSchema(schemas []string) []string {
	if len(schemas) == 0 {
		return schemas
	}
	bundleIDs := make([]string, 0, len(schemas))
	for _, schema := range schemas {
		if bundleID, ok := iosSchemaToBundleID[strings.ToLower(schema)]; ok {
			bundleIDs = append(bundleIDs, bundleID)
		}
	}
	return bundleIDs
}

func (r *RedisKV) Set(context.Context, Key, []string) error {
	return nil
}

func (r *RedisKV) Del(context.Context, Key) error {
	return nil
}
