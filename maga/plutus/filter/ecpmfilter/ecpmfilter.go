package ecpmfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

// @TYPE: filter
type EcpmFilter struct {
	*filter.TelemetryFilter

	Ray             *tokendb.MysqlKV `inject:"tokenKV"`
	expCPMThreshold map[string]map[int64]float64

	UserECPMThreshold map[int64]float64 `config:"user_ecpm_threshold"`
	userZoneThreshold []*ZoneThreshold
}

func (f *EcpmFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.filter
	f.expCPMThreshold = f.loadCPMThresholdConfig()
	f.parseZoneThreshold()
	return f, nil
}

func (f *EcpmFilter) loadCPMThresholdConfig() map[string]map[int64]float64 {
	var expCPMThreshold map[string]map[int64]float64
	val := config.GetString("exp_cmp_threshold", "{}")
	err := json.Unmarshal([]byte(val), &expCPMThreshold)
	if err != nil {
		log.Fatalf(context.Background(), "unmarshal exp_cmp_threshold failed: %v, value: %s", err, val)
	}
	return expCPMThreshold
}

func (f *EcpmFilter) parseZoneThreshold() {
	if len(f.UserECPMThreshold) == 0 {
		return
	}
	f.userZoneThreshold = make([]*ZoneThreshold, 0, len(f.UserECPMThreshold))
	for id, th := range f.UserECPMThreshold {
		f.userZoneThreshold = append(f.userZoneThreshold, &ZoneThreshold{
			ZoneID:    id,
			Threshold: th,
		})
	}
}

func (f *EcpmFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	ret := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if f.checkCPMThreshold(requestCtx, item) {
			ret = append(ret, item)
		}
	}
	return ret, nil
}

func (f *EcpmFilter) checkCPMThreshold(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	cpmLimit := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CPMThreshold
	if f.Ray.UserSupport(item.GetBizItem().UserID) != nil {
		cpmLimit = 0
	}

	bizItem := item.GetBizItem()
	if bizItem.BidType == plutusModel.BidTypeOCPC && bizItem.OcpcStatus == plutusModel.OCPCStage2 {
		cpmLimit = 0
		statsd.Count(fmt.Sprintf("plutus-adserver-service.deliver.ecpmlimit.aduserid.%d", bizItem.UserID), 1)
	}

	if f.Ray.EcpmLimit(item.GetBizItem().UserID) {
		cpmLimit = f.getUserThresholdByZone(requestCtx)
	}

	if cpmLimit > 0 {
		return f.getCPM(requestCtx, item) > cpmLimit
	}
	return true
}

func (f *EcpmFilter) getCPM(requestCtx *model.FrameRequestContext, item *model.FrameItem) float64 {
	var cpm float64
	switch item.GetBizItem().BidType {
	case plutusModel.BidTypeCPC, plutusModel.BidTypeOCPC:
		bid := item.GetBizItem().BidPrice
		if item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {
			if estimateBid := plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid; estimateBid > 0 {
				bid = estimateBid
			} else {
				bid = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPCSecondBidFloor
			}
		}
		cpm = plutusItem.PlutusItem(item.GetBizItem().Pandora).Ctr * bid * plutusModel.AdCpmBaseUnit
	case plutusModel.BidTypeCPM, plutusModel.BidTypeOCPM:
		cpm = item.GetBizItem().BidPrice
		if item.GetBizItem().OcpcStatus == plutusModel.OCPCStage2 {
			if estimateCpmBid := plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid; estimateCpmBid > 0 {
				cpm = estimateCpmBid
			} else {
				cpm = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor
			}
		}

	}
	return cpm
}

func (f *EcpmFilter) getUserThresholdByZone(requestCtx *model.FrameRequestContext) float64 {
	for _, zt := range f.userZoneThreshold {
		if zt.ZoneID == requestCtx.GetBizContext().ZoneID {
			return zt.Threshold
		}
	}
	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CPMThreshold
}
