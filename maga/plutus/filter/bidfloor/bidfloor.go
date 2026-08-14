package bidfloor

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type BidFloorFilter struct {
	*filter.TelemetryFilter
	TokenKV *tokendb.MysqlKV `inject:"tokenKV"`
}

func (bf *BidFloorFilter) InitLogic(name string, config map[string]string) (any, error) {
	bf.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	bf.TelemetryFilterFunc = bf.Filter
	return bf, nil
}

func (bf *BidFloorFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	cpcBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
	cpmBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor
	results := make([]*model.FrameItem, 0, len(items))
	notBidFloor := bf.TokenKV.NotBidFloor()
	for _, item := range items {
		if bf.check(ctx, item, cpcBidFloor, cpmBidFloor, notBidFloor) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (bf *BidFloorFilter) check(ctx context.Context, item *model.FrameItem, cpcBidFloor, cpmBidFloor float64, notBidFloor []int64) bool {
	var bidFloor, bidPrice float64
	indexAd := plutusModel.GetIndexAd(ctx, item)
	itemBidType := plutusModel.GetBidType(ctx, item)
	itemBidPrice := plutusModel.GetBidPrice(ctx, item)
	itemOCPCStatus := plutusModel.GetOcpcStatus(ctx, item)
	itemConversionPrice := indexAd.GetConversionPrice()

	if slices.Contains(notBidFloor, item.GetBizItem().UserID) {
		return true
	}

	switch itemBidType {
	case plutusModel.BidTypeCPC:
		bidFloor = cpcBidFloor
		bidPrice = itemBidPrice
	case plutusModel.BidTypeOCPC:
		bidFloor = cpcBidFloor
		bidPrice = bf.ocpcStage(itemOCPCStatus, itemConversionPrice, itemBidPrice)
	case plutusModel.BidTypeCPM:
		bidFloor = cpmBidFloor
		bidPrice = itemBidPrice
	case plutusModel.BidTypeOCPM:
		bidFloor = cpmBidFloor
		bidPrice = bf.ocpcStage(itemOCPCStatus, itemConversionPrice, itemBidPrice)
	default:
		log.Errorf(ctx, "bidfloor filter bidType not found: %v", itemBidType)
		return false
	}
	return !(bidPrice < bidFloor)
}

func (bf *BidFloorFilter) ocpcStage(itemOCPCStatus int64, itemConversionPrice, itemBidPrice float64) float64 {
	if itemOCPCStatus == plutusModel.OCPCStage2 {
		return itemConversionPrice
	}
	return itemBidPrice
}
