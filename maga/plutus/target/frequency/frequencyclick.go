package frequency

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/spf13/cast"
)

// @TYPE: user
type FrequencyClick struct {
	*target.Logger

	RedisClient redis.Client `inject:"redis"`
}

func (fc *FrequencyClick) InitLogic(name string, config map[string]string) (any, error) {
	fc.Logger = target.NewLogger(name, config)
	fc.LogFunc = fc.do
	return fc, nil
}

func (fc *FrequencyClick) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	id := fc.getID(user)
	if id == 0 {
		return nil
	}

	advData, uuidData := fc.getData(ctx, requestCtx, id)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdvertiserClick = advData
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductUUIDClick = uuidData
	return nil
}

func (fc *FrequencyClick) getID(user *model.FrameUser) int64 {
	if user.MemberId() > 0 {
		return user.MemberId()
	}
	if oneID := plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID; oneID > 0 {
		return oneID
	}
	return 0
}

func (fc *FrequencyClick) getData(ctx context.Context, requestCtx *model.FrameRequestContext, id int64) (map[int64]int64, map[int64]int64) {
	pipe := fc.RedisClient.Pipeline()
	min := requestCtx.GetBizContext().Timestamp.Truncate(24 * time.Hour).Unix()

	cmds := make([]*redis.ZSliceCmd, 0, 2)
	cmds = append(cmds, pipe.ZRangeByScoreWithScores(ctx, fmt.Sprintf("effect-click-freq-adv:%d", id), &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: "+inf",
	}))
	cmds = append(cmds, pipe.ZRangeByScoreWithScores(ctx, fmt.Sprintf("effect-click-freq-uuid:%d", id), &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: "+inf",
	}))

	_, e := pipe.Exec(ctx)
	if e != nil {
		log.Errorf(ctx, "FrequencyClick get from redis %d [%s]", id, e.Error())
		return nil, nil
	}
	return fc.parseResult(ctx, cmds[0]), fc.parseResult(ctx, cmds[1])
}

func (fc *FrequencyClick) parseResult(ctx context.Context, cmd *redis.ZSliceCmd) map[int64]int64 {
	if cmd == nil {
		return nil
	}
	rst, e := cmd.Result()
	if e != nil {
		log.Errorf(ctx, "FrequencyClick parse result %s, %s", e.Error(), cmd.FullName())
		return nil
	}
	data := make(map[int64]int64, len(rst))
	for _, val := range rst {
		fields := strings.Split(cast.ToString(val.Member), ":")
		if len(fields) == 0 {
			continue
		}
		data[cast.ToInt64(fields[0])]++
	}
	return data
}
