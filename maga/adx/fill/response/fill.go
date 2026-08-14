package response

import (
	"context"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/fill/response/deliverlog"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: fill
type Fill struct {
	*model.FrameMappingLogic

	deliverLog *deliverlog.DeliverLog
}

func (f *Fill) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	f.MappingFunc = f.FillResponse

	f.deliverLog = deliverlog.NewDeliverLog()
	return f, nil
}

func (f *Fill) FillResponse(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	response := &assigner_thrift.Response{
		Code:      1,
		RequestID: requestCtx.GetCommonContext().RequestId(),
	}
	defer func() {
		requestCtx.GetBizContext().Response = response
		f.labDebug(requestCtx, response)
	}()
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraContext.RewardCode > 0 {
		response.Code = pandoraContext.RewardCode
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	if len(items) == 0 {
		thirdSDKInfos := f.fillThirdSDKInfos(requestCtx)
		if len(thirdSDKInfos) > 0 {
			response.Adjson = typeconv.ToPointer(f.buildAdJSONString(ctx, requestCtx, thirdSDKInfos, zoneID))
		}
		return nil
	}

	f.deliverLog.DeliverLog(requestCtx, user, items)

	pandoraItem := adxItem.AdxItem(items[0].GetBizItem().Pandora)
	response.AdPosition = f.getAdPosition(requestCtx, pandoraItem.AdPosition)
	adSlotPositions := requestCtx.GetBizContext().AdSlotPositions
	if len(adSlotPositions) == 0 {
		response.Adjson = f.buildAdJSON(ctx, requestCtx, items, zoneID)
		response.Ext = f.buildExt(ctx, pandoraItem.NewAd, requestCtx)
	}
	if len(adSlotPositions) > 0 || adxModel.IsDreamZone(zoneID) {
		response.NewAds_ = f.buildNewAds(ctx, requestCtx, items, zoneID)
	}

	if zoneID == int64(adzone.AdZoneID_ADZONE_APP_VIDEO_BLACK_FEED) {
		return nil
	}
	ads := f.buildAds(requestCtx, items, zoneID)
	if len(ads) > 0 {
		response.Ads = ads
	}
	return nil
}

func (f *Fill) labDebug(requestCtx *model.FrameRequestContext, response *assigner_thrift.Response) {
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneID != 8 && zoneID != 7 {
		return
	}
	groupValue, ok := requestCtx.GetCommonContext().AbMap()["recommend_strategy_member_domain:rm_ad_change"]
	if ok {
		statsd.TimeInMilliseconds(fmt.Sprintf("ad-assigner.ad_change.group.%s.zone.%v.old_ad.len", groupValue, zoneID), float64(len(response.Ads)))
		statsd.TimeInMilliseconds(fmt.Sprintf("ad-assigner.ad_change.group.%s.zone.%v.new_ad.len", groupValue, zoneID), float64(len(response.NewAds_)))
		statsd.TimeInMilliseconds(fmt.Sprintf("ad-assigner.ad_change.group.%s.zone.%v.position.len", groupValue, zoneID), float64(response.GetAdPosition()))

		if len(response.GetNewAds_()) > 0 {
			statsd.TimeInMilliseconds(fmt.Sprintf("ad-assigner.ad_change.group.%s.zone.%v.first_ecpm.value", groupValue, zoneID), float64(response.GetNewAds_()[0].GetExt().GetEcpm()))
		}
	}
	if groupValue == "1" || groupValue == "2" {
		for i := 0; i < len(response.NewAds_); i++ {
			statsd.Increment(fmt.Sprintf("ad-assigner.ad_change.group.%s.zone.%v.new_ad.incr.count", groupValue, zoneID))
		}
	}
}

func (f *Fill) buildAds(requestCtx *model.FrameRequestContext, items []*model.FrameItem, zoneID int64) []*assigner_thrift.Ad {
	ads := make([]*assigner_thrift.Ad, 0, len(items))
	for _, item := range items {
		ad := f.buildAd(requestCtx, adxItem.AdxItem(item.GetBizItem().Pandora), adxModel.IsNext(zoneID), zoneID)
		if ad == nil {
			continue
		}
		ads = append(ads, ad)
	}
	return ads
}

func (f *Fill) buildNewAds(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, zoneID int64) []*assigner_thrift.Ad2 {
	newAds := make([]*assigner_thrift.Ad2, 0, len(items))
	for _, item := range items {
		ad2 := &assigner_thrift.Ad2{}
		aj := f.buildAdJSON(ctx, requestCtx, []*model.FrameItem{item}, zoneID)
		if aj != nil {
			ad2.JSON = typeconv.ToValue(aj)
		}
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		ad2.Ext = f.buildExt(ctx, adxIt.NewAd, requestCtx)
		newAds = append(newAds, ad2)
	}
	return newAds
}

func (f *Fill) buildAdJSON(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem, zoneID int64) *string {
	isNext := adxModel.IsNext(zoneID)
	adxIt := adxItem.AdxItem(items[0].GetBizItem().Pandora)
	if isNext && adxIt.PartyID == adxItem.PartyIDZplus {
		return nil
	}
	adsV2s := make([]*ad_v2.AdV2, 0, len(items))
	for _, item := range items {
		adsV2s = append(adsV2s, adxItem.AdxItem(item.GetBizItem().Pandora).NewAd.GetAdsV2()...)
	}
	thirdSDKInfos := f.fillThirdSDKInfos(requestCtx)
	if len(thirdSDKInfos) > 0 {
		adsV2s = append(adsV2s, thirdSDKInfos...)
	}
	return typeconv.ToPointer(f.buildAdJSONString(ctx, requestCtx, adsV2s, zoneID))
}

func (f *Fill) fillThirdSDKInfos(requestCtx *model.FrameRequestContext) []*ad_v2.AdV2 {
	thirdSDKInfos := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).ThirdSDKInfo
	adV2s := make([]*ad_v2.AdV2, 0, len(thirdSDKInfos))
	if len(thirdSDKInfos) == 0 {
		return adV2s
	}
	for _, thirdSDKInfo := range thirdSDKInfos {
		adV2s = append(adV2s, &ad_v2.AdV2{ThirdSdkInfo: thirdSDKInfo})
	}
	return adV2s
}

func (f *Fill) getAdPosition(requestCtx *model.FrameRequestContext, adPosition *int32) *int32 {
	switch adzone.AdZoneID(requestCtx.GetBizContext().ZoneID) {
	case adzone.AdZoneID_ADZONE_APP_HOT_LIST_3TH:
		return typeconv.ToPointer(int32(3))
	case adzone.AdZoneID_ADZONE_APP_HOT_LIST_8TH:
		return typeconv.ToPointer(int32(8))
	case adzone.AdZoneID_ADZONE_APP_QUESTION_FEED:
		return typeconv.ToPointer(int32(3))
	case adzone.AdZoneID_ADZONE_MOBILE_ANSWER_RECOMMEND:
		return typeconv.ToPointer(int32(3))
	case adzone.AdZoneID_ADZONE_WEB_OA_FEED:
		headers := requestCtx.GetBizContext().Headers
		if len(headers) > 0 {
			headerAdPosition, _ := strconv.ParseInt(headers["ad_position"], 10, 64)
			return typeconv.ToPointer(int32(headerAdPosition))
		}
	}
	return adPosition
}
