package adxthirddb

import (
	"context"
	"fmt"
	"runtime/debug"
	"slices"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/Security-Platform/go-protos/guardians-go/gen-go/guardians_go_thrift"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxcreativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxorderdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxpreviewdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxtemplaterelation"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/ad"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/adv2"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/albertad"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/materialaudit"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/prefetch"
	filter "git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/prefilter"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/preview"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/requestlog"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/search"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb/track"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxtrafficcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/bidlosscachedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/devicetargetingdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/prefetchdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/usercrowddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/zhuhutemplatedb"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/db/adxctradjdb"
	"git.in.zhihu.com/ad-engine/tower/maga/db/rightslideconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const defaultTimeout = 200

type AdxThird struct {
	AdxClusterRedis         redis.Client                                          `inject:"redis_adx_cluster"`
	AdxCreativeClusterRedis redis.Client                                          `inject:"redis_adx_creative_cluster"`
	DataStatsRedis          redis.Client                                          `inject:"redis_data_stats"`
	AdxAlbertService        albert.DreamAlbertClient                              `inject:"grpc_albert"`
	PreviewCache            *adxpreviewdb.RedisDB                                 `inject:"preview_cache"`
	TrafficControl          *adxtrafficcontroldb.TrafficControl                   `inject:"traffic_control"`
	AdxTemplateRelationKV   db.KV[adxtemplaterelation.Key, string]                `inject:"adx_template_relation_kv"`
	InteractKV              db.KV[string, int64]                                  `inject:"interact_kv"`
	VideoBoardKV            db.KV[int64, *video_board_thrift.VideoMeta]           `inject:"video_board_kv"`
	AdxCreativeKV           db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative] `inject:"adx_creative_kv"`
	CtrAdjRuleKV            *adxctradjdb.MysqlKV                                  `inject:"ctrAdjRuleKV"`
	DmpUserCrowd            db.KV[usercrowddb.Key, bool]                          `inject:"user_crowd_kv"`
	ZhiHuTemplateKV         db.KV[zhuhutemplatedb.Key, *template.ZhiHuTemplate]   `inject:"zhihu_template_kv"`
	PrefetchKV              db.KV[prefetchdb.Key, []*adxItem.Creative]            `inject:"prefetch_kv"`
	Encryptor               db.KV[int64, func(price int64) string]                `inject:"third_encryptor_kv"`
	DeviceTargetingKV       db.KV[devicetargetingdb.Key, int64]                   `inject:"device_targeting_kv"`
	AdxDspKV                db.KV[int64, *adxdsp.AdxDsp]                          `inject:"adx_dsp_kv"`
	AdxOrderKV              db.KV[adxorderdb.Key, []*adxorder.AdxOrder]           `inject:"adx_order_kv"`
	CacheKV                 *bidlosscachedb.RedisKV                               `inject:"bid_loss_cache_kv"`
	AdxPackageTargetKV      db.KV[int64, []string]                                `inject:"adx_package_target_kv"`
	GuardiansService        guardians_go_thrift.EventReceiveService               `inject:"guardians_service"`
	RightSlideConfigKV      db.KV[rightslideconfig.Key, rightslideconfig.Value]   `inject:"rightSlideConfigKV"`
	LuanchDynamics          string                                                `config:"launch_dynamics"`

	prefetchCache    *prefetch.PrefetchCache
	previewCache     *preview.PreviewCache
	preRequestFilter []filter.PreRequestFilter
	adV2             *adv2.AdV2
	oldAd            *ad.Ad
	albertService    *albertad.AlbertService
	materialAudit    *materialaudit.MaterialAudit
}

func (a *AdxThird) InitKV(_ map[string]string) (any, error) {
	a.prefetchCache = prefetch.NewPrefetchCache(a.PrefetchKV, a.AdxCreativeKV)
	a.previewCache = preview.NewPreviewCache(a.PreviewCache)
	a.preRequestFilter = filter.RegisterPreFilter(a.DataStatsRedis, a.AdxClusterRedis, a.DeviceTargetingKV, a.DmpUserCrowd, a.TrafficControl, a.AdxPackageTargetKV)
	a.oldAd = ad.NewAd(a.AdxCreativeClusterRedis, a.Encryptor, a.RightSlideConfigKV)
	a.adV2 = adv2.NewAdv2(a.InteractKV, a.VideoBoardKV, a.CtrAdjRuleKV, a.LuanchDynamics)
	a.albertService = albertad.NewAlbert(a.AdxAlbertService)
	a.materialAudit = materialaudit.NewMaterialAudit(a.AdxCreativeKV)
	return a, nil
}

func (a *AdxThird) RecallAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) []*model.FrameItem {
	startTime := time.Now()
	zoneID := requestCtx.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf(adxModel.RecallTimingMetricsBucket, thirdInfo.AdxDsp.Name, zoneID), time.Since(startTime))
	}()
	if requestCtx.GetBizContext().Prefetch {
		return a.prefetch(ctx, requestCtx, user, thirdInfo)
	}
	statsd.Increment(fmt.Sprintf(adxModel.RecallCountMetricsBucket, thirdInfo.AdxDsp.Name, zoneID))
	if thirdInfo.PDBThird != nil && thirdInfo.PDBThird.AdID != 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallPDBMetricsBucket, thirdInfo.AdxDsp.Name, thirdInfo.PDBThird.AdID))
	} else if thirdInfo.AdxDsp.System == adxdsp.SystemGlory && thirdInfo.AdxOrder.GetSaleType() == adxorder.SaleTypePD && thirdInfo.AdxOrder.Extension != nil && thirdInfo.AdxOrder.Extension.ADID != nil {
		statsd.Increment(fmt.Sprintf(adxModel.RecallPDMetricsBucket, thirdInfo.AdxDsp.Name, *thirdInfo.AdxOrder.Extension.ADID))
	}
	if thirdInfo.AdxDsp.IsTanxDSP() && thirdInfo.AdxOrder.GetThirdZID() != "" {
		statsd.Increment(fmt.Sprintf(adxModel.RecallTanxMetricsBucket, thirdInfo.AdxOrder.GetThirdZID()))
	}

	if item := a.prefilter(ctx, requestCtx, user, thirdInfo); item != nil {
		return []*model.FrameItem{item}
	}
	return a.getAds(ctx, requestCtx, user, thirdInfo)

}

func (a *AdxThird) prefetchDoRequest(dspID int64) bool {
	switch dspID {
	case adxdsp.DspIDTanxGlory, adxdsp.DspIDTTianGong, adxdsp.DspIDTTanx, adxdsp.DspIDReachMax:
		return true
	}
	return false
}

func (a *AdxThird) prefilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) *model.FrameItem {
	if thirdInfo.AdxOrder.GetSaleType() == adxorder.SaleTypePDB || adxContext.AdxContext(requestCtx.GetBizContext().Pandora).IsTestUser || requestCtx.GetBizContext().Prefetch {
		return nil
	}
	for _, filterFunc := range a.preRequestFilter {
		isFilter, reason := filterFunc(ctx, requestCtx, user, thirdInfo.AdxDsp, thirdInfo.AdxOrder)
		if !isFilter {
			continue
		}
		return a.newItem(requestCtx, thirdInfo, reason)
	}
	return nil
}

func (a *AdxThird) prefetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) []*model.FrameItem {
	if a.prefetchDoRequest(thirdInfo.AdxDsp.ID) {
		return a.getAds(ctx, requestCtx, user, thirdInfo)
	}
	if thirdInfo.AdxDsp.AuditType == adxdsp.AuditTypeNoAudit {
		return []*model.FrameItem{a.newItem(requestCtx, thirdInfo, adxItem.ThirdPrefetchAuditAd)}
	}
	creatives := a.prefetchCache.Get(ctx, requestCtx, thirdInfo.AdxDsp.ID)
	items := make([]*model.FrameItem, 0, len(creatives))
	for _, creative := range creatives {
		item := a.newItem(requestCtx, thirdInfo, adxItem.Ok)
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		pandoraItem.PartyID = thirdInfo.AdxDsp.ID
		pandoraItem.Category = 1
		pandoraItem.AdVerb = thirdInfo.ZhiHuTemplate.AdVerb
		pandoraItem.Template = thirdInfo.ZhiHuTemplate.Name
		pandoraItem.ID = thirdInfo.AdxOrder.ID
		pandoraItem.AdxDsp = thirdInfo.AdxDsp
		pandoraItem.AdxOrder = thirdInfo.AdxOrder
		pandoraItem.Name = thirdInfo.AdxDsp.Name
		pandoraItem.Type = typeconv.ToPointer(adxItem.AdTypeAd)
		pandoraItem.BusinessUnit = assigner_engine_thrift.BusinessUnit_Third
		if thirdInfo.AdxDsp.IsBrand() {
			pandoraItem.BusinessUnit = assigner_engine_thrift.BusinessUnit_Brand
		}
		if pandoraItem.PDBThird != nil && pandoraItem.PDBThird.AdID > 0 {
			pandoraItem.ID = pandoraItem.PDBThird.AdID
		}
		pandoraItem.Creatives = []*adxItem.Creative{creative}
		err := a.adV2.FillAdV2(ctx, requestCtx, user, pandoraItem, thirdInfo)
		if err != nil {
			pandoraItem.Reason = adxItem.ThirdCreativeEmpty
		}
		items = append(items, item)
	}
	return items
}

func (a *AdxThird) getAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) []*model.FrameItem {
	var items []*model.FrameItem
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "getAds panic: %v %s", r, debug.Stack())
		}
	}()
	defer func() {
		if adxCtx.PreviewCreativeKey == "" {
			a.TrafficControl.IncrReq(a.trafficIncrParam(thirdInfo))
		}
		if !requestCtx.GetBizContext().Prefetch && len(items) > 0 {
			requestlog.NewRequestLog(thirdInfo).BuildRequestLog(requestCtx, user, items[0])
		}
		if requestCtx.GetBizContext().Preview != nil && adxCtx.MockPreviewCreativeKey != "" {
			adxCtx.MockPreviewCreativeKey = ""
		}
		if requestCtx.GetBizContext().Preview != nil && adxCtx.PreviewCreativeKey != "" {
			adxCtx.PreviewCreativeKey = ""
		}
	}()

	timeout := a.thirdTimeout(requestCtx, thirdInfo.AdxDsp)
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Millisecond)
	defer cancel()
	var response *albert.BidResponse
	var err error
	if adxCtx.MockPreviewCreativeKey != "" {
		response, err = a.previewCache.GetMockPreviewResponse(ctx, adxCtx.MockPreviewCreativeKey)
	} else if adxCtx.PreviewCreativeKey != "" {
		response, err = a.previewCache.GetPreviewResponse(ctx, adxCtx.PreviewDate, adxCtx.PreviewCreativeKey, thirdInfo.AdxOrder.DealID)
	} else {
		response, err = a.getAlbertAdsWithGuardians(ctx, requestCtx, user, thirdInfo, timeout)
		if err != nil {
			statsd.Increment(fmt.Sprintf(adxModel.RecallTimeoutMetricsBucket, thirdInfo.AdxDsp.Name, requestCtx.GetBizContext().ZoneID))
		}
	}

	if response == nil || len(response.GetBids()) == 0 {
		items = []*model.FrameItem{a.newItem(requestCtx, thirdInfo, adxItem.NormalBlankAd)}
		return items
	}

	if a.needFilterThirdGuardians(ctx, requestCtx, user, thirdInfo) {
		items = []*model.FrameItem{a.newItem(requestCtx, thirdInfo, adxItem.ThirdGuardians)}
		return items
	}
	items = a.constructResponse(ctx, requestCtx, user, response, thirdInfo)

	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverByDealIDMetricsBucket, thirdInfo.AdxDsp.Name, requestCtx.GetBizContext().ZoneID, pandoraItem.AdxOrder.DealID))
	}

	if len(items) > 0 {
		statsd.Increment(fmt.Sprintf(adxModel.RecallDeliverMetricsBucket, thirdInfo.AdxDsp.Name, requestCtx.GetBizContext().ZoneID))
		if adxCtx.PreviewCreativeKey == "" {
			go func() {
				a.previewCache.SetPreviewResponse(context.Background(), requestCtx, user, response, items[0], thirdInfo.AdxOrder.DealID)

				a.addPrefetch(items, thirdInfo.ZhiHuTemplate, requestCtx.GetBizContext().ZoneID, thirdInfo.AdxDsp.ID)
			}()
			a.TrafficControl.IncrDeliver(a.trafficIncrParam(thirdInfo))
		}
	}
	return items
}

func (a *AdxThird) trafficIncrParam(thirdInfo *third.ThirdInfo) *adxtrafficcontroldb.ControlParam {
	return &adxtrafficcontroldb.ControlParam{
		DspName:          thirdInfo.AdxDsp.Name,
		DspID:            thirdInfo.AdxDsp.ID,
		DealID:           strconv.FormatInt(thirdInfo.AdxOrder.DealID, 10),
		TrafficThreshold: thirdInfo.AdxOrder.TrafficCtrl,
	}
}

func (a *AdxThird) addPrefetch(items []*model.FrameItem, zhiHuTemplate *template.ZhiHuTemplate, zoneID, dspID int64) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "addPrefetch panic: %v %s", r, debug.Stack())
		}
	}()
	if !adxModel.IsLaunchZone(zoneID) {
		return
	}
	var fullScreen bool
	if zhiHuTemplate != nil {
		fullScreen = zhiHuTemplate.Info.GetFullScreen()
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.Reason != adxItem.Ok {
			continue
		}
		if len(adxIt.Creatives) == 0 {
			continue
		}
		a.prefetchCache.Set(adxIt.Creatives, zoneID, dspID, fullScreen)
	}
}

func (a *AdxThird) constructResponse(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, response *albert.BidResponse, thirdInfo *third.ThirdInfo) []*model.FrameItem {
	items := make([]*model.FrameItem, 0, len(response.GetBids()))
	creativeID := make([]string, 0, len(response.GetBids()))
	modelCtx := requestCtx.GetBizContext()
	searchHighlight := search.NewHighLight(ctx, modelCtx.Search.SearchWords, modelCtx.Search.Query, modelCtx.ZoneID)
	tracker := track.NewTrack(thirdInfo)
	for _, seatBid := range response.GetBids() {
		if seatBid.GetCreativeId() == "" {
			items = append(items, a.newItem(requestCtx, thirdInfo, adxItem.ThirdNoCreativeID))
			continue
		}
		if slices.Contains(creativeID, seatBid.GetCreativeId()) {
			continue
		}
		tplID := a.getTplID(seatBid.Material, modelCtx.ZoneID)
		if thirdInfo.ZhiHuTemplate == nil {
			thirdInfo.ZhiHuTemplate = a.getAdxTemplate(ctx, requestCtx, tplID, thirdInfo.AdxDsp.System)
		}
		if thirdInfo.ZhiHuTemplate == nil {
			items = append(items, a.newItem(requestCtx, thirdInfo, adxItem.ThirdNoTemplate))
			continue
		}
		creativeID = append(creativeID, seatBid.GetCreativeId())
		auditStatus, humanAuditStatus := a.creativeAudit(ctx, seatBid, thirdInfo.AdxOrder, thirdInfo.AdxDsp)
		if !auditStatus {
			items = append(items, a.newItem(requestCtx, thirdInfo, adxItem.ThirdManualAudit))
			continue
		}

		item := a.newItem(requestCtx, thirdInfo, adxItem.Ok)
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)

		a.oldAd.FillAd(ctx, requestCtx, user, seatBid, item, thirdInfo, humanAuditStatus)
		tracker.FillTracks(requestCtx, user, item)
		searchHighlight.FillSearchWordRed(item)
		err := a.adV2.FillAdV2(ctx, requestCtx, user, pandoraItem, thirdInfo)
		if err != nil {
			items = append(items, a.newItem(requestCtx, thirdInfo, adxItem.ThirdCreativeEmpty))
			continue
		}
		pandoraItem.OriginalBid = seatBid
		items = append(items, item)
	}
	return items
}

func (a *AdxThird) BuildItemsFromCache(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	bid *albert.Bid,
	thirdInfo *third.ThirdInfo,
) []*model.FrameItem {
	return a.constructResponse(ctx, requestCtx, user, &albert.BidResponse{Bids: []*albert.Bid{bid}}, thirdInfo)
}

func (a *AdxThird) RecallFromCache(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	_ *third.ThirdInfo,
) []*model.FrameItem {
	if a.CacheKV == nil {
		return nil
	}
	key := a.CacheKV.BuildCacheKey(requestCtx, user)
	if !key.IsValid() {
		return nil
	}
	cached, err := a.CacheKV.Get(ctx, key)
	if err != nil {
		statsd.Increment("ad-assigner.bid_loss_cache.read.error")
		log.Errorf(ctx, "RecallFromCache: Get err: %v", err)
		return nil
	}
	if cached == nil {
		statsd.Increment("ad-assigner.bid_loss_cache.read.miss")
		return nil
	}
	statsd.Increment("ad-assigner.bid_loss_cache.read.hit")

	dsp, err := a.AdxDspKV.Get(ctx, cached.DspID)
	if err != nil || dsp == nil {
		log.Errorf(ctx, "RecallFromCache: AdxDspKV Get dspID=%d err=%v", cached.DspID, err)
		return nil
	}

	orderZoneID := cached.ZoneID
	if orderZoneID == 0 {
		orderZoneID = requestCtx.GetBizContext().ZoneID
	}
	orders, err := a.AdxOrderKV.Get(ctx, adxorderdb.Key{ZoneID: orderZoneID})
	if err != nil {
		log.Errorf(ctx, "RecallFromCache: AdxOrderKV Get err=%v", err)
		return nil
	}
	var order *adxorder.AdxOrder
	for _, o := range orders {
		if o.ID == cached.OrderID {
			order = o
			break
		}
	}
	if order == nil {
		return nil
	}

	thirdInfo := &third.ThirdInfo{AdxDsp: dsp, AdxOrder: order}
	items := a.BuildItemsFromCache(ctx, requestCtx, user, cached.Bid, thirdInfo)
	for _, item := range items {
		pandoraIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		pandoraIt.IsFromCache = true
	}
	if len(items) > 0 {
		requestlog.NewRequestLog(thirdInfo).BuildRequestLog(requestCtx, user, items[0])
	}
	return items
}

func (a *AdxThird) creativeAudit(ctx context.Context, seatBid *albert.Bid, order *adxorder.AdxOrder, dsp *adxdsp.AdxDsp) (bool, bool) {
	if order.IsMachineAudit() {
		return true, false
	}
	if !a.materialAudit.Enable(dsp) {
		return true, false
	}
	if dsp.TransferClass != "rtb" {
		return true, false
	}
	auditCreative := a.materialAudit.AuditCreative(ctx, dsp, seatBid.GetCreativeId())
	if a.materialAudit.IsValid(auditCreative, dsp) {
		a.materialAudit.ReplaceCreative(auditCreative, seatBid, order)
		return true, true
	}
	return false, true
}

func (a *AdxThird) newItem(requestCtx *model.FrameRequestContext, thirdInfo *third.ThirdInfo, reason string) *model.FrameItem {
	item := adxItem.NewAdxItem(requestCtx, reason, thirdInfo.AdxDsp.Name)
	adxPandora := adxItem.AdxItem(item.GetBizItem().Pandora)
	adxPandora.PDBThird = thirdInfo.PDBThird
	adxPandora.AdxOrder = thirdInfo.AdxOrder
	adxPandora.SaleType = thirdInfo.AdxOrder.GetSaleType()
	adxPandora.IsThird = true
	adxPandora.PVID = typeconv.ToPointer(requestCtx.GetCommonContext().RequestId())
	return item
}

func (a *AdxThird) thirdTimeout(requestCtx *model.FrameRequestContext, dsp *adxdsp.AdxDsp) int64 {
	zoneTimeout := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).AdxAdZone.Info.HTTPTimeout
	dspTimeout := dsp.Info.DspTimeout()
	if dsp.ID == adxdsp.DspIDMeiTuan {
		return 415
	}

	if zoneTimeout > 0 && dspTimeout > 0 && dspTimeout < zoneTimeout {
		return dspTimeout
	}
	if zoneTimeout > 0 {
		return zoneTimeout
	}
	if dspTimeout > 0 {
		return dspTimeout
	}
	return defaultTimeout
}

func (a *AdxThird) getTplID(material *albert.Material, zoneID int64) int64 {
	materialType := material.GetMaterialType()
	if adzone.AdZoneID(zoneID) == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		switch materialType {
		case albert.MaterialType_MATERIAL_TYPE_VIDEO:
			return template.TemplateIDVideoAppLaunch
		case albert.MaterialType_MATERIAL_TYPE_GIF_IMAGE:
			return template.TemplateIDGIFAppLaunch
		}
		return template.TemplateIDImageAppLaunch
	}
	switch materialType {
	case albert.MaterialType_INTERACT_TYPE_TEXT:
		return template.TemplateIDFeedText
	case albert.MaterialType_INTERACT_TYPE_MULTIPLE_IMAGE:
		return template.TemplateIDFeedMultiImage
	case albert.MaterialType_MATERIAL_TYPE_IMAGE:
		return template.TemplateIDFeedBigImage
	case albert.MaterialType_MATERIAL_TYPE_SMALL_IMAGE:
		return template.TemplateIDFeedImage
	case albert.MaterialType_MATERIAL_TYPE_VIDEO:
		return template.TemplateIDFeedVideo
	}
	return template.TemplateIDUnknown
}

func (a *AdxThird) getAdxTemplate(ctx context.Context, requestCtx *model.FrameRequestContext, tplID, system int64) *template.ZhiHuTemplate {
	templateName, _ := a.AdxTemplateRelationKV.Get(ctx, adxtemplaterelation.Key{
		System:        system,
		ZoneID:        requestCtx.GetBizContext().ZoneID,
		AdxTemplateID: tplID,
		Location:      requestCtx.GetBizContext().Location,
	})
	if templateName == "" {
		return nil
	}
	adxTemplate, _ := a.ZhiHuTemplateKV.Get(ctx, zhuhutemplatedb.Key{
		System:       system,
		TemplateName: templateName,
	})
	return adxTemplate
}

func (a *AdxThird) getAlbertAdsWithGuardians(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo, timeout int64) (*albert.BidResponse, error) {
	var adsResponse *albert.BidResponse
	var err error

	if !a.needThirdGuardians(ctx, requestCtx, user, thirdInfo) {
		return a.albertService.GetAds(ctx, requestCtx, user, thirdInfo, timeout)
	} else {
		wg := sync.WaitGroup{}
		wg.Add(2)
		go func() {
			defer wg.Done()
			adsResponse, err = a.albertService.GetAds(ctx, requestCtx, user, thirdInfo, timeout)
		}()
		go func() {
			defer wg.Done()
			a.ThirdGuardians(ctx, requestCtx, user, thirdInfo)
		}()
		wg.Wait()
		return adsResponse, err
	}
}
