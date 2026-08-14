package deliver

import (
	"context"
	"errors"
	"strconv"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
)

// @TYPE: user
type DeliverFreqData struct {
	*target.Logger

	Redis redis.Client `inject:"redis"`
}

func (df *DeliverFreqData) InitLogic(name string, config map[string]string) (any, error) {
	df.Logger = target.NewLogger(name, config)
	df.LogFunc = df.get
	return df, nil
}

func (df *DeliverFreqData) get(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	id := df.getID(user)
	if id == "" {
		return nil
	}
	data, e := df.getDataFromRedis(ctx, requestCtx, id)
	if e != nil {
		log.Errorf(ctx, "DeliverFreqData get from redis error[%s]%s", id, e.Error())
		return nil
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.DeliverXTime = data

	return nil
}

func (df *DeliverFreqData) getDataFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, id string) (map[int64]int64, error) {
	min := requestCtx.GetBizContext().Timestamp.Unix() - 86400
	result, e := df.Redis.ZRangeByScoreWithScores(ctx, df.key(requestCtx, id), &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: "+inf",
	}).Result()

	if e != nil && !errors.Is(e, redis.Nil) {
		return nil, e
	}
	ret := make(map[int64]int64, len(result))
	for _, val := range result {
		ret[cast.ToInt64(val.Member)] = cast.ToInt64(val.Score)
	}
	return ret, nil
}

func (df *DeliverFreqData) getID(user *model.FrameUser) string {
	if user.MemberId() > 0 {
		return strconv.FormatInt(user.MemberId(), 10)
	}
	return user.GetBizUser().UserTrackID
}

func (df *DeliverFreqData) key(_ *model.FrameRequestContext, id string) string {
	return "dfa:" + id
}
