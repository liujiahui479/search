package pctcvrfilter

import (
	"context"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"

	"git.in.zhihu.com/go/cafe/config"
)

// @TYPE: filter

const (
	MinPCTCVR = 0.00005
	MaxPCTCVR = 0.00025
)

type PctcvrFilter struct {
	*telemetry.TelemetryFilter
}

func (f *PctcvrFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	f.TelemetryFunc = f.filter
	return f, nil
}

func (f *PctcvrFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID != zone.AdZoneZhiMengFeed && requestCtx.GetBizContext().ZoneID != zone.AdZoneNuwa {
		return items, nil
	}
	if requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_mb"] == "1" {
		return items, nil
	}

	threshold, _ := strconv.ParseFloat(config.GetStringByNamespace(apollo.Application, "pctcvr_threshold", "0.00002"), 64)

	res := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if threshold <= 0 || pandoraItem.ModelConvRate <= 0 {
			res = append(res, item)
			continue
		}

		if pandoraItem.ModelConvRate < threshold {
			if len(pandoraItem.CreativeInfo.S2SImpTracks) > 0 {
				pandoraItem.Deliver.NoClick = true
			} else {
				continue
			}
		}
		res = append(res, item)
	}
	return res, nil
}

func (f *PctcvrFilter) getThreshold(requestCtx *model.FrameRequestContext, item *model.FrameItem) float64 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.Deliver.UserDeliverConf.PCTCVR != 0 {
		return pandoraItem.Deliver.UserDeliverConf.PCTCVR
	}

	adData := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Data[item.GetBizItem().UserID]
	if adData == nil || adData.YesterdayUser == nil {
		return MinPCTCVR
	}
	data := adData.YesterdayUser
	if data.Install5209 == 0 || data.View5209 == 0 {
		return MinPCTCVR
	}

	yesterdayPCTCVR := data.Install5209 / data.View5209 * 2
	if yesterdayPCTCVR < MinPCTCVR {
		return MinPCTCVR
	}
	if yesterdayPCTCVR > MaxPCTCVR {
		return MaxPCTCVR
	}
	return yesterdayPCTCVR
}
