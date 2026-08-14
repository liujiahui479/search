package rerank

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type DoFilter struct {
	*model.FrameFilterLogic
}

func NewDoFilter(name string, config map[string]string) *DoFilter {
	l := &DoFilter{
		FrameFilterLogic: model.NewFrameFilterLogic(name, config),
	}
	l.FilterFunc = l.Filter
	return l
}

func (m *DoFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	expsAny, ok := requestCtx.DataMap().GetMap(ctx, util.Exps)
	if ok {
		exps := expsAny.(map[string]string)
		if (exps["ecpm_cal_exp_flag"] == "1") || (exps["ecpm_cal_exp_flag"] == "2") {
			return items, nil
		}
	}

	newItems := make([]*model.FrameItem, 0, len(items))
	gf := util.GetGF(ctx, requestCtx)

	zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)
	for _, item := range items {

		productUID, _ := item.GetInt64(ctx, util.ProductIDLong)

		filterTag, ok := item.GetString(ctx, util.FilterTagActivate)
		if ok && filterTag != "" {
			gf.Increament("plutus-predictor.DoFilter.zone.%d.%s.count", zoneID, filterTag)
			continue
		}

		filterTag, ok = item.GetString(ctx, util.FilterTagProductName)
		if ok && filterTag != "" {
			gf.Increament("plutus-predictor.DoFilter.zone.%d.%s.count", zoneID, filterTag)
			continue
		}

		filterTag, ok = item.GetString(ctx, util.FilterTagProductName2)
		if ok && filterTag != "" {
			gf.Increament("plutus-predictor.DoFilter.zone.%d.%s.count", zoneID, filterTag)
			continue
		}

		filterTag, ok = item.GetString(ctx, util.FilterTagKuaishou)
		if ok && filterTag != "" {
			gf.Increament("plutus-predictor.DoFilter.zone.%d.%s.count", zoneID, filterTag)
			continue
		}

		filterTag, ok = item.GetString(ctx, util.FilterTagCreative)
		if ok && filterTag != "" {
			gf.Increament("plutus-predictor.DoFilter.zone.%d.%s.count", zoneID, filterTag)
			continue
		}

		discount, ok := item.GetFloat64(ctx, util.DisCountFreSuppress)
		if !ok {
			discount = 1.0
		}

		gf.EachCount(int64(discount*100), "plutus-predictor.discount.DisCountFreSuppress.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		discount, ok = item.GetFloat64(ctx, util.DisCountNightCost)
		if !ok {
			discount = 1.0
		}
		gf.EachCount(int64(discount*100), "plutus-predictor.discount.DisCountNightCost.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		discount, ok = item.GetFloat64(ctx, util.DisCountKuaishou)
		if !ok {
			discount = 1.0
		}
		gf.EachCount(int64(discount*100), "plutus-predictor.discount.DisCountKuaishou.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		discount, ok = item.GetFloat64(ctx, util.DisCountKuaishouTime)
		if !ok {
			discount = 1.0
		}
		gf.EachCount(int64(discount*100), "plutus-predictor.discount.DisCountKuaishouTime.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		discount, ok = item.GetFloat64(ctx, util.Dis5311)
		if !ok {
			discount = 1.0
		}
		gf.EachCount(int64(discount*100), "plutus-predictor.discount.Dis5311.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		discount, ok = item.GetFloat64(ctx, util.DisClick)
		if !ok {
			discount = 1.0
		}
		gf.EachCount(int64(discount*100), "plutus-predictor.discount.DisClick.%d", productUID)
		item.SetFloat32(ctx, util.EstimateCpmBid, util.GetEstimateCpmBid(ctx, item)*float32(discount))

		costType, _ := item.GetInt32(ctx, util.CostType)
		if costType == util.BidTypeOCPM {
			gf.EachCount(int64(util.GetEstimateCpmBid(ctx, item)), "plutus-predictor.EstimateCpmBid.%d", productUID)
			gf.EachCount(int64(1e9*util.GetModelConvRate(ctx, item)), "plutus-predictor.product_uid_GetModelConvRate.%d", productUID)
			gf.EachCount(int64(util.GetEstimateCpmBid(ctx, item)), "plutus-predictor.ad_id_EstimateCpmBid.%d", util.GetAdID(ctx, item))
			gf.EachCount(int64(1e9*util.GetModelConvRate(ctx, item)), "plutus-predictor.ad_id_GetModelConvRate.%d", util.GetAdID(ctx, item))
			gf.EachCount(int64(util.GetBidOfCpaFloat32(ctx, item)), "plutus-predictor.monitor_bidOfCpa.%d", productUID)
		}

		newItems = append(newItems, item)
	}

	if zoneID == 1620 {
		for _, item := range newItems {
			costType, _ := item.GetInt32(ctx, util.CostType)
			if costType == util.BidTypeCPM {
				gf.Increament("plutus-predictor.1620_cpm_end.count")
			}
		}
	}

	gf.EachCount(int64(len(items)-len(newItems)), "plutus-predictor.DoFilter.Total")
	gf.EachCount(int64(len(items)-len(newItems)), "plutus-predictor.DoFilter.filter")
	gf.EachCount(int64(len(items)), "plutus-predictor.DoFilter.filter_before")

	return newItems, nil
}
