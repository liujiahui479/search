package userdata

import (
	"context"
	"errors"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/spf13/cast"
)

// @TYPE: user
type UUIDClick struct {
	*model.FrameConsumeLogic

	Redis redis.Client `inject:"redis"`
}

func (uc *UUIDClick) InitLogic(name string, config map[string]string) (any, error) {
	uc.FrameConsumeLogic = model.NewFrameConsumeLogic(name, config)
	uc.ConsumeFunc = uc.fetch
	return uc, nil
}

func (uc *UUIDClick) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	id := uc.userID(user)
	if id == "" {
		return nil
	}

	min := requestCtx.GetBizContext().Timestamp.Unix() - 86400
	result, e := uc.Redis.ZRangeByScoreWithScores(ctx, uc.key(id), &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: "+inf",
	}).Result()

	if e != nil && !errors.Is(e, redis.Nil) {
		log.Errorf(ctx, "uuid click ZRangeByScoreWithScores [%s]%s", id, e.Error())
		return nil
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UUIDClick = map[int64]int64{}

	if len(result) == 0 {
		return nil
	}
	data := make(map[int64]int64, len(result))
	for _, val := range result {
		data[cast.ToInt64(val.Member)] = cast.ToInt64(val.Score)
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UUIDClick = data
	return nil
}

func (uc *UUIDClick) userID(user *model.FrameUser) string {
	if user.MemberId() > 0 {
		return strconv.FormatInt(user.MemberId(), 10)
	}
	if oneID := plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID; oneID > 0 {
		return strconv.FormatInt(oneID, 10)
	}
	return user.GetBizUser().UserTrackID
}

func (uc *UUIDClick) key(id string) string {
	return "ad-effect:click:uuid:" + id
}
