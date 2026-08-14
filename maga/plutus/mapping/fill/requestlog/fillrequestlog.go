package requestlog

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	uuid "github.com/satori/go.uuid"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	plutusZone "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

// @TYPE: feature
type FillRequestLogLogic struct {
	*model.FrameMappingLogic

	Kafka kafka.Producer `inject:"kafkaProducer"`
}

func (p *FillRequestLogLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	p.MappingFunc = p.fill
	return p, nil
}

func (p *FillRequestLogLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneMAU {
		return nil
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneNuwa {
		p.writeRequestLog(ctx, requestCtx, user)
		return nil
	}

	if len(items) != 0 {
		p.writeAdsLog(ctx, requestCtx, user, items)
	} else {
		p.writeRequestLog(ctx, requestCtx, user)
	}
	return nil
}

func (p *FillRequestLogLogic) buildAdsLog(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, creativeNum, index int) {
	reqMap := p.getRequestMap(ctx, index, requestCtx, user)
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).IsCarousel {
		reqMap["request_id"] = uuid.NewV4().String()
	}
	p.addAdLog(ctx, reqMap, requestCtx, user, item)
	if creativeNum > 1 {
		reqMap["frame_id"] = cast.ToString(index + 1)
	} else {
		reqMap["frame_id"] = "0"
	}
	p.send(requestCtx, reqMap)
}

func (p *FillRequestLogLogic) writeAdsLog(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {
	creativeNum := len(items)
	for index, item := range items {
		p.buildAdsLog(ctx, requestCtx, user, item, creativeNum, index)
		carouselItems := plutusItem.PlutusItem(item.GetBizItem().Pandora).CarouselItems
		for _, carouselItem := range carouselItems {
			p.buildAdsLog(ctx, requestCtx, user, carouselItem, creativeNum, index)
		}
	}

	for i := len(items); i < len(requestCtx.GetBizContext().AdSlotPositions); i++ {
		p.send(requestCtx, p.getRequestMap(ctx, i, requestCtx, user)) //nolint:contextcheck // 每次加载使用独立的 context
	}
}

func (p *FillRequestLogLogic) writeRequestLog(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) {
	if adSlotPositions := requestCtx.GetBizContext().AdSlotPositions; len(adSlotPositions) > 0 {
		for i := range adSlotPositions {
			p.send(requestCtx, p.getRequestMap(ctx, i, requestCtx, user)) //nolint:contextcheck // 每次加载使用独立的 context
		}
	} else {
		p.send(requestCtx, p.getRequestMap(ctx, 0, requestCtx, user)) //nolint:contextcheck // 每次加载使用独立的 context
	}
}

func (p *FillRequestLogLogic) getRequestMap(ctx context.Context, n int, requestCtx *model.FrameRequestContext, user *model.FrameUser) map[string]string {
	reqMap := make(map[string]string, RequestLogFieldNum)
	pandora := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)

	reqMap["action_type"] = p.actionType(pandora.StressTest == "1")
	reqMap["ad_zone_id"] = p.constructAdZoneID(requestCtx)
	reqMap["request_id"] = p.requestID(ctx, requestCtx, n)
	reqMap["request_uid"] = requestCtx.GetBizContext().PVID
	reqMap["time_stamp"] = cast.ToString(requestCtx.GetBizContext().Timestamp.Unix())
	reqMap["network_type"] = cast.ToString(user.GetBizUser().DeviceInfo.Network)
	reqMap["platform"] = cast.ToString(requestCtx.GetBizContext().PlatformType)
	reqMap["uid"] = uuid.NewV4().String()
	reqMap["scroll"] = requestCtx.GetBizContext().Scroll
	reqMap["login_user_id"] = cast.ToString(plutusModel.GetMemberID(ctx, user))
	reqMap["priority"] = cast.ToString(plutusModel.GetMemberID(ctx, user))
	reqMap["user_track_id"] = plutusModel.GetUserTrackID(ctx, user)
	reqMap["user_ip"] = requestCtx.GetBizContext().UserIP
	reqMap["user_ip_v4"] = requestCtx.GetBizContext().UserIPV4
	reqMap["ua"] = requestCtx.GetBizContext().UserAgent
	reqMap["client_version"] = requestCtx.GetBizContext().ClientVersion
	reqMap["exp_name"] = p.abTest(ctx, requestCtx)
	reqMap["search_word"] = pandora.SearchQuery
	reqMap["user_tag"] = p.newUser(pandora.IsNewUser)
	if qi := pandora.ContextQuestionID; qi > 0 {
		reqMap["question_id"] = cast.ToString(qi)
	}
	if ai := pandora.ContextAnswerID; ai > 0 {
		reqMap["answer_id"] = cast.ToString(ai)
	}
	reqMap["event_type"] = pandora.StartType
	reqMap["brush_num"] = cast.ToString(requestCtx.GetBizContext().UserBrushNum)
	reqMap["time_stamp_ms"] = cast.ToString(time.Now().UnixNano() / int64(time.Millisecond))

	reqMap["gender"] = cast.ToString(user.GetBizUser().Gender)
	reqMap["user_level"] = cast.ToString(int64(plutusModel.GetUserType(ctx, user)))
	reqMap["lng_lat"] = p.coordinate(ctx, requestCtx)
	reqMap["IDFA"] = user.GetBizUser().DeviceInfo.IDFA
	reqMap["IMEI"] = user.GetBizUser().DeviceInfo.IMEI
	reqMap["ANDROID_ID"] = user.GetBizUser().DeviceInfo.AndroidID
	reqMap["MAC"] = user.GetBizUser().DeviceInfo.MAC
	reqMap["IDFV"] = requestCtx.GetBizContext().Headers["idfv"]
	reqMap["OS"] = requestCtx.GetBizContext().Headers["os"]
	reqMap["OS_RELEASE"] = user.GetBizUser().DeviceInfo.OsVersion
	reqMap["DEVICE_TYPE"] = requestCtx.GetBizContext().Headers["devicetype"]
	reqMap["MANUFACTURER"] = user.GetBizUser().DeviceInfo.Brand
	reqMap["DEVICE_MODEL"] = user.GetBizUser().DeviceInfo.Model
	reqMap["SCREEN_WIDTH"] = user.GetBizUser().DeviceInfo.ScreenWidth
	reqMap["SCREEN_HEIGHT"] = user.GetBizUser().DeviceInfo.ScreenHeight
	reqMap["OPERATOR_TYPE"] = pandora.OperatorType
	reqMap["location"] = requestCtx.GetBizContext().Headers["ad_position"]
	reqMap["lng_lat_time"] = requestCtx.GetBizContext().Headers["coord_timestamp"]
	reqMap["za_client_id"] = requestCtx.GetBizContext().Headers["udid"]
	reqMap["city_code"] = requestCtx.GetBizContext().Headers["ip_city_code"]
	reqMap["lbs_city_code"] = requestCtx.GetBizContext().Headers["lbs_city_code"]
	reqMap["lbs_poi_name"] = requestCtx.GetBizContext().Headers["lbs_poi_name"]
	reqMap["lbs_raw"] = requestCtx.GetBizContext().Headers["lbs_raw"]
	reqMap["client_code"] = requestCtx.GetBizContext().Headers["versioncode"]
	reqMap["za_request_id"] = requestCtx.GetBizContext().Headers["upstream_request_id"]
	reqMap["OAID"] = user.GetBizUser().DeviceInfo.OAID
	reqMap["tag_ad_auto"] = requestCtx.GetBizContext().Headers["x-ad.setting.cad"]
	reqMap["load_new_ad"] = requestCtx.GetBizContext().Headers["load_new_ad"]
	reqMap["idfa_source"] = requestCtx.GetBizContext().Headers["idfa_src"]
	reqMap["oaid2"] = requestCtx.GetBizContext().Headers["oaid_h"]
	caid1, caid2 := modelUser.CaidsString(user.GetBizUser().DeviceInfo.CAIDs)
	reqMap["caid"] = caid1
	reqMap["caid2"] = caid2
	reqMap["third_zone_id"] = requestCtx.GetBizContext().Headers["zone_id"]
	reqMap["oaid_msa"] = requestCtx.GetBizContext().Headers["oaid_msa"]
	reqMap["idfa2"] = requestCtx.GetBizContext().Headers["idfa2"]
	reqMap["idfa3"] = requestCtx.GetBizContext().Headers["idfa3"]
	reqMap["location"] = pandora.Location
	reqMap["flow_state"] = cast.ToString(int64(pandora.IsNewAderBoost))
	reqMap["page_index"] = pandora.PageIndex
	if adSlots := requestCtx.GetBizContext().AdSlotPositions; n < len(adSlots) {
		reqMap["position_id"] = cast.ToString(adSlots[n])
	}
	reqMap["member_hash_id"] = plutusModel.GetMemberHashID(ctx, user)
	reqMap["noad_reason"] = pandora.NoAd
	reqMap["channel_id"] = cast.ToString(requestCtx.GetBizContext().ChannelID)
	reqMap["zm_session_id"] = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZmSessionID
	reqMap["content_length"] = cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContentLength)
	reqMap["vip_type"] = cast.ToString(plutusModel.GetVIPType(ctx, user))
	reqMap["utm_source"] = p.utmSource(ctx, requestCtx)
	reqMap["oaid_md5"] = user.GetBizUser().DeviceInfo.OAIDMd5
	reqMap["idfa_md5"] = user.GetBizUser().DeviceInfo.IDFAMd5
	reqMap["bundle_id"] = requestCtx.GetBizContext().BundleID
	reqMap["oneid"] = cast.ToString(pandoraUser.OneID)
	reqMap["target"] = p.getTarget(user)
	reqMap["app_type"] = cast.ToString(requestCtx.GetBizContext().AppType)
	reqMap["source_zone_id"] = p.constructSourceZoneID(requestCtx)
	reqMap["install_package"] = strings.Join(user.GetBizUser().InstalledAPPList, ",")

	reqMap["debug_info"] = p.constructDebugInfo(requestCtx, nil, requestCtx.GetBizContext().ZoneID)
	reqMap["quickapp_extra"] = p.constructQuickappExtra(nil, requestCtx)
	if requestCtx.GetBizContext().Headers["device_source"] == "oneid" && plutusZone.IsMIconZone(requestCtx.GetBizContext().ZoneID) {
		if user.GetBizUser().DeviceInfo.IDFA != "" {
			reqMap["idfa_source"] = "oneid"
		} else if user.GetBizUser().DeviceInfo.OAID != "" {
			reqMap["oaid_source"] = "oneid"
		}
	}
	if len(user.GetBizUser().RealInstalledAPPList) > 0 {
		reqMap["real_install_package"] = strings.Join(user.GetBizUser().RealInstalledAPPList, ",")
	}
	return reqMap
}

func (p *FillRequestLogLogic) addAdLog(ctx context.Context, reqMap map[string]string, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) {
	indexAd := plutusModel.GetIndexAd(ctx, item)
	creativeInfo := plutusModel.GetCreativeInfo(ctx, item)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	reqMap["ad_id"] = cast.ToString(plutusModel.GetAdID(ctx, item))
	reqMap["campaign_id"] = cast.ToString(plutusModel.GetCampaignID(ctx, item))
	reqMap["creative_id"] = cast.ToString(plutusModel.GetCreativeID(ctx, item))
	reqMap["advertiser_id"] = cast.ToString(plutusModel.GetUserID(ctx, item))
	reqMap["cost_type"] = cast.ToString(plutusModel.GetBidType(ctx, item))
	reqMap["cost"] = cast.ToString(plutusModel.GetPrice(ctx, item))
	reqMap["bid_price"] = cast.ToString(plutusModel.GetBidPrice(ctx, item))
	reqMap["ad_relevance"] = cast.ToString(plutusModel.GetCtr(ctx, item))
	reqMap["key_words"] = strings.Join(indexAd.GetKeywords(), ",")
	reqMap["pack_id"] = strings.Join(indexAd.GetCrowdIds(), ",")
	reqMap["product_id"] = cast.ToString(indexAd.GetProductUID())
	reqMap["industry_id"] = cast.ToString(indexAd.GetIndustryID())
	reqMap["intention_keywords"] = p.getIntentionKeywords(ctx, item)
	reqMap["session_id"] = plutusModel.GetDeliverID(ctx, item)
	reqMap["creative_strategy"] = cast.ToString(p.constructCreativeStrategy(indexAd.GetCreativeStrategy()))
	reqMap["is_query_target"] = p.getIsQueryTarget(ctx, item)
	reqMap["match_words"] = strings.Join(p.constructMatchSearchWords(ctx, item), ",")
	reqMap["support_stage"] = cast.ToString(indexAd.GetUserSupportStage())
	if pi := plutusContext.GetRespAdPosition(ctx, requestCtx, user); pi != nil {
		reqMap["position_id"] = cast.ToString(pi)
	}
	reqMap["style"] = p.constructNewStyle(ctx, requestCtx, item)
	reqMap["landingurl_token"] = cast.ToString(p.constructCanvasToken(ctx, item))
	reqMap["crowd_paid"] = cast.ToString(indexAd.GetCrowdPaid())
	reqMap["template_id"] = cast.ToString(plutusModel.GetIndexCreative(ctx, item).GetTemplateID())
	reqMap["traffic_source"] = cast.ToString(indexAd.GetTrafficSource())
	reqMap["conversion_price"] = cast.ToString(indexAd.GetConversionPrice())
	reqMap["ocpx_status"] = cast.ToString(plutusModel.GetOcpcStatus(ctx, item))
	reqMap["ocpx_goal"] = cast.ToString(indexAd.GetOcpcGoal())
	reqMap["rank_ctr"] = cast.ToString(plutusModel.GetCtr(ctx, item))
	reqMap["rank_cvr"] = cast.ToString(plutusModel.GetRankCVR(ctx, item))
	reqMap["rank_ecpm"] = cast.ToString(plutusModel.GetEcpmScore(ctx, item))
	reqMap["origin_ecpm"] = cast.ToString(pandoraItem.OriginECPM)
	reqMap["rank_bid_price"] = cast.ToString(p.constructRankBidPrice(ctx, item))
	algFactors := plutusModel.ConstructAlgFactors(ctx, item)
	reqMap["alg_factors"] = cast.ToString(algFactors)
	reqMap["rank_conv_rate"] = cast.ToString(plutusModel.GetRankCVR(ctx, item))
	reqMap["rank_conv_rate"] = cast.ToString(plutusModel.GetRankConvRate(ctx, item))
	reqMap["model_conv_rate"] = cast.ToString(plutusModel.GetModelConvRate(ctx, item))
	reqMap["model_ctr"] = cast.ToString(plutusModel.GetModelCTR(ctx, item))
	reqMap["model_cvr"] = cast.ToString(plutusModel.GetModelCVR(ctx, item))
	reqMap["debug_info"] = cast.ToString(p.constructDebugInfo(requestCtx, item, requestCtx.GetBizContext().ZoneID))
	reqMap["product_uuid"] = cast.ToString(indexAd.GetProductUUID())
	reqMap["carousel_id"] = pandoraItem.CarouselID
	reqMap["product_name"] = indexAd.GetProductName()
	reqMap["target_type"] = creativeInfo.TargetType
	reqMap["quick_price_weight"] = cast.ToString(pandoraItem.QuickPriceWeight)
	reqMap["quick_price_traffic"] = cast.ToString(pandoraItem.QuickPriceTraffic)
	reqMap["quick_price_traffic_type"] = cast.ToString(pandoraItem.QuickPriceTrafficType)
	reqMap["quick_ecpm_threshold_level"] = cast.ToString(pandoraCtx.EcpmThresholdLevel)
	reqMap["search_relate"] = cast.ToString(pandoraItem.RelationScore)
	reqMap["quickapp_extra"] = cast.ToString(p.constructQuickappExtra(item, requestCtx))
	reqMap["animate_style"] = cast.ToString(pandoraItem.AnimateStyleType)
	reqMap["ad_type_mark"] = p.adTypeMark(item)
	reqMap["ocpx_deep_status"] = cast.ToString(pandoraItem.IndexAd.GetDeepConversionStatus())
	reqMap["ocpx_deep_price"] = cast.ToString(pandoraItem.IndexAd.GetDeepConversionPrice())
	reqMap["rank_dcvr"] = cast.ToString(pandoraItem.RankDCVR)
	reqMap["model_dcvr"] = cast.ToString(pandoraItem.ModelDCVR)
	reqMap["ocpx_alpha_weight"] = cast.ToString(pandoraItem.OcpxAlphaWeight)
	reqMap["ocpx_deep_ecpm"] = cast.ToString(pandoraItem.OcpxDeepEcpm)
	reqMap["ocpx_shallow_ecpm"] = cast.ToString(pandoraItem.OcpxShallowEcpm)
	reqMap["package_name"] = creativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
}

func (p *FillRequestLogLogic) constructAdZoneID(requestCtx *model.FrameRequestContext) string {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneNuwa:
		return cast.ToString(modelZone.AdZoneZhiMengFeed)
	}
	return cast.ToString(requestCtx.GetBizContext().ZoneID)
}

func (p *FillRequestLogLogic) constructSourceZoneID(requestCtx *model.FrameRequestContext) string {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed:
		if requestCtx.GetBizContext().Headers["is_5209"] == "1" {
			return cast.ToString(modelZone.AdZoneZhiMengFeed)
		}
	case modelZone.AdZoneNuwa:
		return cast.ToString(modelZone.AdZoneNuwa)
	}
	return ""
}

func (p *FillRequestLogLogic) send(requestCtx *model.FrameRequestContext, reqMap map[string]string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	bytes, _ := json.Marshal(reqMap)
	if requestCtx.GetBizContext().IsDebug {
		log.Warnf(ctx, "[Debug] request log: %s ", string(bytes))
	}
	if e := p.Kafka.AsyncSend(ctx, &kafka.ProducerMessage{Value: bytes}); e != nil {
		log.Errorf(ctx, "write request log[%s]", e.Error())
	}
}

func (p *FillRequestLogLogic) adTypeMark(item *model.FrameItem) string {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark {
		return "2"
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
		return "1"
	}
	return ""
}
