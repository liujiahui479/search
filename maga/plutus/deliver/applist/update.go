package applist

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: user
type AppListUpdate struct {
	*model.FrameConsumeLogic
	RedisClent redis.Client `inject:"redis"`
}

func (u *AppListUpdate) InitLogic(name string, config map[string]string) (any, error) {
	u.FrameConsumeLogic = model.NewFrameConsumeLogic(name, config)
	u.ConsumeFunc = u.update
	return u, nil
}

func (u *AppListUpdate) update(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if !validRequest(requestCtx, user) {
		return nil
	}

	key := redisKey(requestCtx, user, plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID)
	if key == "" {
		return nil
	}
	installed := user.GetBizUser().InstalledAPPList
	if len(installed) == 0 {
		return nil
	}
	if requestCtx.GetBizContext().BundleID != "" {
		installed = append(installed, requestCtx.GetBizContext().BundleID)
	}

	u.updateRedis(context.Background(), requestCtx, key, installed)
	return nil
}

func (u *AppListUpdate) updateRedis(ctx context.Context, requestCtx *model.FrameRequestContext, key string, installed []string) error {
	score := float64(requestCtx.GetBizContext().Timestamp.Unix())
	data := make([]*redis.Z, 0, len(installed))
	for _, app := range installed {
		data = append(data, &redis.Z{
			Score:  score,
			Member: app,
		})
	}
	pipe := u.RedisClent.Pipeline()
	pipe.ZAdd(ctx, key, data...)
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(requestCtx.GetBizContext().Timestamp.AddDate(0, 0, -dataDays).Unix(), 10))
	pipe.Expire(ctx, key, time.Hour*24*dataDays)
	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Errorf(ctx, "app-list updateRedis [%s]%s", key, err.Error())
	}
	return nil
}
