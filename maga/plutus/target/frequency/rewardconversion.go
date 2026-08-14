package frequency

import (
	"context"
	"fmt"
	"strconv"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverxfrequencydb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
)

// @TYPE: user
type RewardConversion struct {
	*target.Logger

	Rdb *deliverxfrequencydb.RedisDB `inject:"redis"`
}

func (r *RewardConversion) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = target.NewLogger(name, config)
	r.LogFunc = r.do
	return r, nil
}

func (r *RewardConversion) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppRewardSelfWelfare {
		return nil
	}
	if user.MemberId() <= 0 {
		return nil
	}
	memberID := strconv.FormatInt(user.MemberId(), 10)
	downloadKey := fmt.Sprintf("reward:frequency:download:%s", memberID)
	tuneupKey := fmt.Sprintf("reward:frequency:tuneup:%s", memberID)
	download, tuneup, e := r.Rdb.GetReward(ctx, downloadKey, tuneupKey)
	if e != nil {
		log.Errorf(ctx, "get reward conversion data error:[%s] %s", memberID, e.Error())
		return nil
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraCtx.RewardProductUUIDConversionDownload = download
	pandoraCtx.RewardProductUUIDConversionTuneup = tuneup
	return nil
}
