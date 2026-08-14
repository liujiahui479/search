package reducebottom

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

//nolint:gochecknoglobals
var turboUser = map[int64]struct{}{
	2860:  {},
	4873:  {},
	6260:  {},
	6823:  {},
	9009:  {},
	9301:  {},
	14574: {},
	17866: {},
	18248: {},
	19388: {},
	21731: {},
	29527: {},
	32890: {},
	33111: {},
	33871: {},
	36290: {},
	30067: {},
	23198: {},
	40480: {},
	42068: {},
}

func IsTurboUser(id int64) bool {
	_, in := turboUser[id]
	return in
}

func (p *ReduceItem2BottomLogic) selectTurboWinner(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	items []*model.FrameItem,
) *model.FrameItem {
	winner := p.selectWinner(items)
	if winner == nil {
		return nil
	}

	plutusModel.SetCtr(ctx, winner, 0)
	plutusModel.SetPrice(ctx, winner, p.getTurboPrice(ctx, requestCtx, winner))
	plutusModel.SetSuggestion(ctx, winner, plutusModel.RankSuggestionBottom)
	return winner
}

const turboPrice = 0.4

func (p *ReduceItem2BottomLogic) getTurboPrice(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) float64 {
	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeCPC:
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor * turboPrice
	case plutusModel.BidTypeCPM, plutusModel.BidTypeOCPM:
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor / plutusModel.AdCpmBaseUnit * turboPrice
		}
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor / 1000 * turboPrice
	case plutusModel.BidTypeOCPC:
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPCSecondBidFloor
		}
		return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor * turboPrice
	}
	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor * turboPrice
}
