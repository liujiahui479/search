package negativefeedback

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type NegativeFeedbackFilterLogic struct {
	*filter.TelemetryFilter
}

func NewNegativeFeedbackFilterLogic(name string, config map[string]string) *NegativeFeedbackFilterLogic {
	f := &NegativeFeedbackFilterLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (nf *NegativeFeedbackFilterLogic) InitLogic(name string, config map[string]string) (any, error) {
	nf.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	nf.TelemetryFilterFunc = nf.Filter
	return nf, nil
}

func (nf *NegativeFeedbackFilterLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		return items, nil
	}
	if !zone.IsNegFeedbackZones(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}

	creativeClose := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CreativeClose
	disinclineProductClose := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DisinclineProductClose
	productClose := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NegativeFeedbackProductClose
	results := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if nf.check(item, creativeClose, disinclineProductClose, productClose) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (nf *NegativeFeedbackFilterLogic) check(item *model.FrameItem, creativeClose map[int64]int64, disinclineProductClose map[int64]struct{}, productClose map[int64]int64) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	id := pandoraItem.IndexAd.GetProductUUID()

	if _, ok := disinclineProductClose[id]; ok {
		return false
	}

	if _, ok := productClose[id]; ok {
		return false
	}

	if _, ok := creativeClose[id]; ok {
		return false
	}
	return true
}
