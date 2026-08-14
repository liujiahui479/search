package reducebottom

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/reduce"
)

type ReduceItem2BottomLogic struct {
	*reduce.Logger
}

func NewReduceItem2BottomLogic(name string, config map[string]string) *ReduceItem2BottomLogic {
	res := &ReduceItem2BottomLogic{
		Logger: reduce.NewLogger(name, config),
	}
	res.LogFunc = res.reduce
	return res
}

func (p *ReduceItem2BottomLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = reduce.NewLogger(name, config)
	p.LogFunc = p.reduce
	return p, nil
}

func (p *ReduceItem2BottomLogic) reduce(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {

	baseItems, bottomItems, retentionItems := p.findItems(ctx, itemLists)

	if p.isNewInstallRetarget(baseItems) {
		return baseItems, nil
	}
	if len(retentionItems) > 0 {
		return retentionItems, nil
	}

	if len(baseItems) >= int(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdCount) {
		return baseItems, nil
	}

	if len(bottomItems) == 0 {
		return baseItems, nil
	}

	ret := p.bottom(ctx, requestCtx, baseItems, bottomItems)
	return ret, nil
}

func (p *ReduceItem2BottomLogic) findItems(ctx context.Context, itemLists [][]*model.FrameItem) (base, bottom, retention []*model.FrameItem) {
	for _, itemList := range itemLists {
		if len(itemList) > 0 {
			if plutusModel.GetBottom(ctx, itemList[0]) {
				bottom = itemList
			} else if plutusItem.PlutusItem(itemList[0].GetBizItem().Pandora).Retention.Mark {
				retention = itemList
			} else {
				base = itemList
			}
		}
	}
	return base, bottom, retention
}

func (p *ReduceItem2BottomLogic) bottom(ctx context.Context, requestCtx *model.FrameRequestContext, baseItems []*model.FrameItem, bottomItems []*model.FrameItem) []*model.FrameItem {
	adCount := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdCount
	if p.isNoBottom(ctx, requestCtx) {
		return baseItems
	}
	ret := make([]*model.FrameItem, 0, adCount)
	ret = append(ret, baseItems...)
	productAds, turboAds := p.splitItems(ctx, bottomItems)

	if len(turboAds) > 0 {
		for len(ret) < adCount {
			if c := p.selectTurboWinner(ctx, requestCtx, turboAds); c != nil {
				ret = append(ret, c)
			} else {
				break
			}
		}
	}

	if len(productAds) == 0 || len(ret) == adCount {
		return ret
	}

	for _, productAd := range productAds {
		if len(ret) == adCount {
			break
		}

		item := p.selectWinner(productAd)
		if item == nil {
			break
		}
		plutusModel.SetCtr(ctx, item, float64(plutusModel.GetCreativeID(ctx, item)))
		plutusModel.SetPrice(ctx, item, p.getPrice(ctx, requestCtx, item))
		plutusModel.SetSuggestion(ctx, item, plutusModel.RankSuggestionBottom)
		ret = append(ret, item)
	}

	return ret
}

func (p *ReduceItem2BottomLogic) isNoBottom(ctx context.Context, requestCtx *model.FrameRequestContext) bool {
	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType == zone.HomePageRecommend
}

func (p *ReduceItem2BottomLogic) splitItems(
	ctx context.Context,
	items []*model.FrameItem,
) (
	productAds map[int64][]*model.FrameItem,
	turboAds []*model.FrameItem,
) {
	productAds = make(map[int64][]*model.FrameItem, len(items))
	turboAds = make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		if IsTurboUser(plutusModel.GetUserID(ctx, item)) {
			turboAds = append(turboAds, item)
		} else {
			productAds[plutusModel.GetIndexAd(ctx, item).GetProductUID()] = append(productAds[plutusModel.GetIndexAd(ctx, item).GetProductUID()], item)
		}
	}
	return productAds, turboAds
}

func (p *ReduceItem2BottomLogic) selectWinner(items []*model.FrameItem) *model.FrameItem {
	var adWinner *model.FrameItem
	count := 0
	for _, item := range items {

		count++
		if rand.Intn(count) == 0 {
			adWinner = item
		}
	}
	return adWinner
}

func (p *ReduceItem2BottomLogic) getPrice(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) float64 {
	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeCPC:
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
	case plutusModel.BidTypeCPM, plutusModel.BidTypeOCPM:
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor / plutusModel.AdCpmBaseUnit
		}
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor / plutusModel.AdCpmBaseUnit
	case plutusModel.BidTypeOCPC:
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPCSecondBidFloor
		}
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
	}
	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
}

func (p *ReduceItem2BottomLogic) isNewInstallRetarget(items []*model.FrameItem) bool {
	for _, item := range items {
		return plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark
	}
	return false
}
