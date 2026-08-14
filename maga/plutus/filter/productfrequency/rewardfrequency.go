package productfrequency

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type RewardProductFrequency struct {
	*filter.Logger
}

func (r *RewardProductFrequency) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = filter.NewLogger(name, config)
	r.LogFunc = r.filter
	return r, nil
}

func (r *RewardProductFrequency) filter(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppRewardSelfWelfare {
		return items, nil
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	download := pandoraCtx.RewardProductUUIDConversionDownload
	tuneup := pandoraCtx.RewardProductUUIDConversionTuneup
	if len(download) == 0 && len(tuneup) == 0 {
		return items, nil
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		productUUID := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
		if _, inDownload := download[productUUID]; inDownload {
			continue
		}
		if _, inTuneup := tuneup[productUUID]; inTuneup {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}
