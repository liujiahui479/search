package applist

import (
	"context"
	"errors"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: user
type AppListFetch struct {
	*model.FrameConsumeLogic
	RedisClent redis.Client `inject:"redis"`
}

func (f *AppListFetch) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameConsumeLogic = model.NewFrameConsumeLogic(name, config)
	f.ConsumeFunc = f.fetch
	return f, nil
}

func (f *AppListFetch) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if !validRequest(requestCtx, user) {
		return nil
	}

	key := redisKey(requestCtx, user, plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID)
	if key == "" {
		return nil
	}
	appList := f.getFromRedis(ctx, requestCtx, key)
	if len(appList) == 0 {
		return nil
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.LastAppList = appList
	return nil
}

func (f *AppListFetch) getFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, key string) []string {
	ctx, cancel := context.WithTimeout(ctx, time.Millisecond*50)
	defer cancel()
	result, err := f.RedisClent.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(requestCtx.GetBizContext().Timestamp.AddDate(0, 0, -dataDays).Unix(), 10),
		Max: strconv.FormatInt(requestCtx.GetBizContext().Timestamp.Unix(), 10),
	}).Result()

	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Errorf(ctx, "app-list getFromRedis [%s]%s", key, err.Error())
		}
		return nil
	}
	return result
}
