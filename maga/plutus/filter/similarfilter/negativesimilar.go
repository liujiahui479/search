package similarfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

type NegativeSimilarFilter struct {
	*filter.TelemetryFilter
}

func (f *NegativeSimilarFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *NegativeSimilarFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	var irrelevantThreshold float64
	if irrelevant := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Irrelevant; irrelevant != nil {
		irrelevantThreshold = irrelevant.Threshold
	}

	if irrelevantThreshold == 0 {
		return items, nil
	}

	if !zone.IsNegFeedbackZones(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}

	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if plutusModel.GetSimilarScorePtr(ctx, item) == nil || plutusModel.GetSimilarScore(ctx, item) >= irrelevantThreshold {
			ret = append(ret, item)
		}
	}

	return ret, nil
}
