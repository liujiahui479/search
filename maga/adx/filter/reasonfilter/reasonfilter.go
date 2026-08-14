package reasonfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: filter
type ReasonFilter struct {
	*filter.TelemetryFilter
	serviceName string
}

func (r *ReasonFilter) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	r.TelemetryFilterFunc = r.Filter
	r.serviceName = zae.Service()
	return r, nil
}

const adxFilterReason = "%s.adx_filter.zone.%d.deal.%d.%s.count"

func (r *ReasonFilter) Filter(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		if pandoraItem.Reason == adxItem.Ok {
			results = append(results, item)
			continue
		}
		if pandoraItem.AdxOrder != nil {
			statsd.Increment(fmt.Sprintf(adxFilterReason, r.serviceName, requestCtx.GetBizContext().ZoneID, pandoraItem.AdxOrder.DealID, pandoraItem.Reason))
			adxCtx.SafeDeliverInfo.SetAdxRequestLogReason(pandoraItem.Reason, pandoraItem.AdxOrder.DealID, pandoraItem.IsFromCache)
		}
		if requestCtx.GetBizContext().Prefetch {
			continue
		}
		name := pandoraItem.ReasonName
		if name == "" {
			name = "unknown"
		}
		statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonFilter, zoneID, name, pandoraItem.Reason))
		if pandoraItem.PDBThird != nil && pandoraItem.PDBThird.AdID != 0 {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonOrderFilter, zoneID, name, "reason_pdb", pandoraItem.PDBThird.AdID, pandoraItem.Reason))
		} else if r.isGloryPD(item) {
			statsd.Increment(fmt.Sprintf(adxModel.ThirdReasonOrderFilter, zoneID, name, "reason_pd", *pandoraItem.AdxOrder.Extension.ADID, pandoraItem.Reason))
		}
	}
	return results, nil
}

func (r *ReasonFilter) isGloryPD(item *model.FrameItem) bool {
	pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
	if pandoraItem.AdxDsp == nil || pandoraItem.AdxDsp.System != adxdsp.SystemGlory {
		return false
	}
	if pandoraItem.AdxOrder == nil || pandoraItem.AdxOrder.GetSaleType() != adxorder.SaleTypePD {
		return false
	}
	return pandoraItem.AdxOrder.Extension != nil && pandoraItem.AdxOrder.Extension.ADID != nil
}
