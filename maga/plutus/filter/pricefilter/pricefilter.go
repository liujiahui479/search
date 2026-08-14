package pricefilter

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

// @TYPE: filter
type PriceFilter struct {
	*filter.TelemetryFilter
}

func (p *PriceFilter) InitLogic(name string, config map[string]string) (any, error) {
	p.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	p.TelemetryFilterFunc = p.Filter
	return p, nil
}

func (p *PriceFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	items = p.deliverFilter(requestCtx, items)

	if !zone.IsZhiMengZone(requestCtx.GetBizContext().ZoneID) {
		return items, nil
	}
	isConfigRatio := p.isChannelRatio(requestCtx.GetBizContext().Headers["zm-channel-ratio"])
	if !isConfigRatio {
		return items, nil
	}
	cpmBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor
	cpcBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor
	ocpmSecondBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor
	ocpcSecondBidFloor := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPCSecondBidFloor

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		price := plutusModel.GetPrice(ctx, item)
		mixBidFloor := p.getBidFloor(ctx, item, ocpmSecondBidFloor, cpmBidFloor, ocpcSecondBidFloor, cpcBidFloor)
		if price < mixBidFloor {
			statsd.TimeInMilliseconds(fmt.Sprintf("%s.rank.dream", zae.Service()), price*float64(text.N10W))
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (p *PriceFilter) isChannelRatio(headerRatio string) bool {
	if headerRatio == "" {
		return false
	}
	ratio, _ := strconv.ParseFloat(headerRatio, 64)
	return ratio > 0
}

func (p *PriceFilter) getBidFloor(ctx context.Context, item *model.FrameItem, ocpmSecondBidFloor, cpmBidFloor, ocpcSecondBidFloor, cpcBidFloor float64) float64 {
	bidType := plutusModel.GetBidType(ctx, item)
	if bidType == plutusModel.BidTypeCPM || bidType == plutusModel.BidTypeOCPM {
		if plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
			return ocpmSecondBidFloor / plutusModel.AdCpmBaseUnit
		}
		return cpmBidFloor / plutusModel.AdCpmBaseUnit
	} else if bidType == plutusModel.BidTypeOCPC && plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2 {
		return ocpcSecondBidFloor
	}
	return cpcBidFloor
}

func (p *PriceFilter) deliverFilter(requestCtx *model.FrameRequestContext, items []*model.FrameItem) []*model.FrameItem {
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandorItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		cfg := pandorItem.Deliver.UserDeliverConf
		if cfg == nil || cfg.TargetCPM <= 0 || cfg.MaxCostThreshold <= 0 {
			result = append(result, item)
			continue
		}
		threshold := p.getCostThreshold(requestCtx, item.GetBizItem().UserID, cfg.TargetCPM, cfg.MaxCostThreshold)
		statsd.TimeInMilliseconds(fmt.Sprintf("%s.rank.cost_threshold.%d.time", zae.Service(), item.GetBizItem().UserID), threshold*float64(text.N100W))
		if pandorItem.Price < threshold {
			continue
		}
		result = append(result, item)
	}
	return result
}

func (p *PriceFilter) getCostThreshold(requestCtx *model.FrameRequestContext, id int64, target float64, max float64) float64 {
	data := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Data[id]
	if data == nil || data.User == nil {
		return 0
	}
	ratio := 1 - (data.User.View5311+data.User.View5208+data.User.View5209+data.User.ViewCPA)/data.User.View
	return min(target/ratio/plutusModel.AdCpmBaseUnit, max/plutusModel.AdCpmBaseUnit)
}
