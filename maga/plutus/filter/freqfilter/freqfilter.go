package freqfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverfrequencydb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type FreqFilter struct {
	*filter.TelemetryFilter

	Strategy      TypeStrategy                `config:"strategy"`
	XGConfig      *xgconfig.XGConfig          `inject:"xg_config"`
	DeliverFreqKV *deliverfrequencydb.MysqlKV `inject:"deliverFrequencyKV"`
}

func (ff *FreqFilter) InitLogic(name string, config map[string]string) (any, error) {
	ff.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	ff.TelemetryFilterFunc = ff.Filter
	return ff, nil
}

func (ff *FreqFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppRewardSelfWelfare {
		return items, nil
	}

	bizContext := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizContext.Pandora)

	if len(pandoraCtx.ProductUIDDeliverX) == 0 {
		return items, nil
	}

	st := ff.Strategy.Strategy(pandoraCtx.FrequencyType, bizContext.ZoneID)
	if st == nil {
		return items, nil
	}

	if st.MaxDeliverX > 0 && !ff.checkMaxDeliverX(pandoraCtx.ProductUIDDeliverX, st.MaxDeliverX) {
		return nil, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if ff.check(ctx, requestCtx, item, st, bizContext.Timestamp.Unix(), pandoraCtx.ProductUIDDeliverX, pandoraCtx.FrequencyType) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (ff *FreqFilter) check(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, st *Strategy, now int64, productDeliverX map[int64][]int64, freqType int64) bool {
	uuid := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
	deliverX := productDeliverX[uuid]
	if len(deliverX) == 0 {
		return true
	}

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid &&
		ff.XGConfig.NewInstallRetargetConfig()[pandoraItem.IndexAd.GetProductUUID()] != nil &&
		slices.Contains(pandoraCtx.NewInstallRetargetData.PackageNameList, pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)) {
		return true
	}

	productInterval := st.ProductInteval
	productMax := st.ProductMax
	if rst := ff.DeliverFreqKV.ProductStrategy(ctx, uuid, freqType); rst != nil {
		if rst.Interval > 0 {
			productInterval = int64(rst.Interval)
		}
		if rst.Times > 0 {
			productMax = rst.Times
		}
	}

	if productInterval > 0 && deliverX[len(deliverX)-1]+productInterval > now {
		return false
	}
	if productMax > 0 && len(deliverX) >= productMax {
		return false
	}
	return true
}

func (ff *FreqFilter) checkMaxDeliverX(data map[int64][]int64, maxDeliverX int) bool {
	if maxDeliverX == 0 || len(data) == 0 {
		return true
	}

	if len(data) >= maxDeliverX {
		return false
	}

	count := 0
	for _, dx := range data {
		count += len(dx)
	}
	return count < maxDeliverX
}
