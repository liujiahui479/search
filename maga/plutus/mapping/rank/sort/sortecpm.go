package sort

import (
	"context"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type SortEcpmLogic struct {
	*mapping.Logger
}

func (p *SortEcpmLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = mapping.NewLogger(name, config)
	p.LogFunc = p.sort
	return p, nil
}

func (p *SortEcpmLogic) sort(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		plutusModel.SetFreqEcpm(ctx, item, p.getECPM(ctx, item))
	}
	p.sortFreqECPM(ctx, items)
	if zone.IsRewardZone(requestCtx.GetBizContext().ZoneID) {
		p.sortByDeeplink(ctx, items)
	}
	return items, nil
}

func (p *SortEcpmLogic) sortByDeeplink(ctx context.Context, items []*model.FrameItem) {
	sort.SliceStable(items, func(i, j int) bool {
		ci := plutusModel.GetCreativeInfo(ctx, items[i])
		cj := plutusModel.GetCreativeInfo(ctx, items[j])
		iHasDeeplink := ci != nil && ci.Deeplink != ""
		jHasDeeplink := cj != nil && cj.Deeplink != ""
		if iHasDeeplink != jHasDeeplink {
			return iHasDeeplink
		}
		if iHasDeeplink && jHasDeeplink {
			return plutusModel.GetFreqEcpm(ctx, items[i]) > plutusModel.GetFreqEcpm(ctx, items[j])
		}
		return false
	})
}

func (p *SortEcpmLogic) getECPM(ctx context.Context, item *model.FrameItem) int64 {
	if ecpmScore := int64(plutusModel.GetEcpmScore(ctx, item)); ecpmScore > 0 {
		return ecpmScore
	}
	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeCPC, plutusModel.BidTypeOCPC:
		if plutusModel.GetPerformancePreferred(ctx, item) != plutusModel.PerformancePreferredBottom {
			return int64(plutusModel.GetPrice(ctx, item) * plutusModel.GetCtr(ctx, item) * plutusModel.AdCpmBaseUnit)
		}
	case plutusModel.BidTypeCPM, plutusModel.BidTypeOCPM:
		return int64(plutusModel.GetPrice(ctx, item) * plutusModel.AdCpmBaseUnit)
	}
	return 0
}

func (p *SortEcpmLogic) sortFreqECPM(ctx context.Context, items []*model.FrameItem) {
	sort.Slice(items, func(i, j int) bool {
		return plutusModel.GetFreqEcpm(ctx, items[i]) > plutusModel.GetFreqEcpm(ctx, items[j])
	})
}
