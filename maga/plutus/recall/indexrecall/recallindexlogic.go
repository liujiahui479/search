package indexrecall

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/go/cafe/config"
	adindex_thrift "git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

// @TYPE: recall
type RecallIndexLogic struct {
	*recall.Logger

	Index              adindex_thrift.AdIndexService `inject:"adIndex"`
	SSPADIndex         adindex_thrift.AdIndexService `inject:"ssp_ad_index"`
	matchIndividuation bool
}

func (r *RecallIndexLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = recall.NewLogger(name, config)
	r.LogFunc = r.getList
	r.matchIndividuation = config["matchIndividuation"] == "1"
	return r, nil
}

func (r *RecallIndexLogic) getList(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {

	if validate, reason := r.check(ctx, requestCtx, user); !validate {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd = reason
		log.Errorf(ctx, "[RecallIndexLogic] match check fail,reason: %s", reason)
		return nil, nil
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneNuwa && rand.Intn(1000) >= config.GetInt("nuwa_permillage", 10) {
		return nil, nil
	}

	indexRequest := r.buildIndexRequest(ctx, requestCtx, user)

	users, ads, bottoms := r.getIndexResp(ctx, requestCtx, indexRequest)

	if len(users) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsRecall = users
		statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, zae.Service(), requestCtx.GetBizContext().ZoneID, RecallTypeUser), float64(len(users)))
	}

	result := make([]*model.FrameItem, 0, len(ads)+len(bottoms))
	if len(ads) > 0 {
		result = append(result, ads...)
		statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, zae.Service(), requestCtx.GetBizContext().ZoneID, RecallTypeAds), float64(len(ads)))
		statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, zae.Service(), requestCtx.GetBizContext().ZoneID, fmt.Sprintf("%s_ab%s", RecallTypeAds, indexRequest.Headers["invalid_creative_ab"])), float64(len(ads)))
	}
	if len(bottoms) > 0 {
		result = append(result, bottoms...)
		statsd.TimeInMilliseconds(fmt.Sprintf(plutusModel.StepCountBucket, zae.Service(), requestCtx.GetBizContext().ZoneID, RecallTypeBottom), float64(len(bottoms)))
	}

	requestCtx.GetCommonContext().AddRows(result)
	return result, nil
}

func (r *RecallIndexLogic) check(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (bool, string) {
	pandora := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if !requestCtx.GetBizContext().Prefetch && pandora.CpcBidFloor < 0 || pandora.CpmBidFloor < 0 {
		return false, noAdBidFloor
	}

	if len(pandora.SupportTemplateID) == 0 && !zone.IsNuwaFamily(requestCtx.GetBizContext().ZoneID) {
		return false, noAdTemplate
	}

	if plutusModel.GetUserType(ctx, user) == plutusModel.UserTypePU &&
		(requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppCommentsCard || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppSearchPage) {
		return false, noAdPU
	}

	return true, "OK"
}

func (r *RecallIndexLogic) buildIndexRequest(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *adindex_thrift.Request {
	req := r.constructNonIndividuationRequest(ctx, requestCtx, user)

	if req.Headers == nil {
		req.Headers = make(map[string]string, 2)
	}
	if rand.Intn(100) >= config.GetInt("bottom_percent", 50) {
		req.Headers["no_bottom"] = "1"
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_invalid_cr"] == "1" {
		req.Headers["invalid_creative_ab"] = "1"
	}

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed && requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_xg_invalid_cr"] == "1" {
		req.Headers["invalid_creative_ab"] = "1"
	}

	if requestCtx.GetBizContext().Headers["x-ad.setting.cad"] == "1" && r.matchIndividuation {
		return req
	}

	req.RequestFlag.Interest = true
	req.RequestFlag.Crowd = true

	req.Interests = r.constructInterests(ctx, user)

	req.Network = adindex_thrift.NetWorkPtr(adindex_thrift.NetWork(user.GetBizUser().DeviceInfo.Network))

	req.Os = adindex_thrift.OSPtr(r.convertOS(requestCtx.GetBizContext().PlatformType))

	if operatorType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OperatorType; operatorType != "" {
		req.OperatorType = &operatorType
	}

	if equipmentPrice := plutusModel.GetEquipmentPrice(ctx, user); equipmentPrice > 0 {
		req.EquipmentPrice = &equipmentPrice
	}

	if geo := requestCtx.GetBizContext().CityCode; geo > 0 {
		req.Geo = &geo
	}

	req.CrowdIds = typeconv.MapToSlices(plutusModel.GetUserDMPCrowdIDs(ctx, user))

	req.AgeScope = typeconv.ToPointer(user.GetBizUser().Age)

	req.Gender = adindex_thrift.GenderPtr(adindex_thrift.Gender(user.GetBizUser().Gender))

	if topicID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).TopicID; topicID > 0 {
		req.TopicID = &topicID
	}

	req.AppPkg = user.GetBizUser().InstalledAPPList

	return req
}

func (r *RecallIndexLogic) convertOS(platformType int64) adindex_thrift.OS {
	switch platformType {
	case modelContext.PlatformTypeIOS:
		return adindex_thrift.OS_IOS
	case modelContext.PlatformTypeAndroid:
		return adindex_thrift.OS_ANDROID
	case modelContext.PlatformTypeMacosx:
		return adindex_thrift.OS_MACOSX
	case modelContext.PlatformTypeWindows:
		return adindex_thrift.OS_WINDOWS
	case modelContext.PlatformHarmonyApp:
		return adindex_thrift.OS_HARMONY
	default:
		return adindex_thrift.OS_DEFAULT
	}
}

func (r *RecallIndexLogic) constructInterests(ctx context.Context, user *model.FrameUser) []*adindex_thrift.Interest {
	interest := plutusModel.GetUserTagCoreInterest(ctx, user)
	if len(interest) == 0 {
		return nil
	}
	ret := make([]*adindex_thrift.Interest, 0, len(interest))
	for _, tag := range interest {
		if tag.GetTagMeta() == nil {
			continue
		}
		ret = append(ret, &adindex_thrift.Interest{
			ID:    int64(tag.GetTagMeta().GetMetaCode()),
			Score: typeconv.ToPointer(tag.GetTagMeta().GetScore()),
		})
	}
	return ret
}

func (r *RecallIndexLogic) constructNonIndividuationRequest(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *adindex_thrift.Request {
	req := adindex_thrift.NewRequest()
	req.SessionID = requestCtx.GetBizContext().PVID
	req.IsDebug = requestCtx.GetBizContext().IsDebug
	req.Prefetch = requestCtx.GetBizContext().Prefetch
	req.ZoneID = int32(requestCtx.GetBizContext().ZoneID)
	req.SearchWords = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords

	req.Os = adindex_thrift.OSPtr(adindex_thrift.OS(0))
	req.Network = adindex_thrift.NetWorkPtr(adindex_thrift.NetWork_DEFAULT)

	req.DeviceBrand = &user.GetBizUser().DeviceInfo.Brand
	req.OsVersion = &user.GetBizUser().DeviceInfo.OsVersion

	req.Gender = adindex_thrift.GenderPtr(adindex_thrift.Gender_UNKNOWN)
	if memberID := plutusModel.GetMemberID(ctx, user); memberID == WMDZNLBPWMDSZMR2019 {
		req.Topics = []int64{memberID}
	}

	req.TemplateID = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SupportTemplateID

	matchSampling := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MatchSampling
	req.RequestFlag = &adindex_thrift.RequestFlag{
		Keyword:  req.ZoneID == modelZone.AdZoneAppSearchPage,
		Interest: false,
		Crowd:    false,
		RayLog:   matchSampling,
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch && requestCtx.GetBizContext().AppType == modelContext.APPTypeLite {
		req.TemplateTypes = []string{"vertical_image", "vertical_video"}
	}
	if requestCtx.GetBizContext().AppType == modelContext.APPTypeLite {
		req.AppType = typeconv.ToPointer("yanxuan")
	} else if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed {
		req.AppType = typeconv.ToPointer("zm")
	}

	if zone.IsZhiMengZone(requestCtx.GetBizContext().ZoneID) {
		if zmCityCode := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZmCityCode; zmCityCode > 0 {
			req.Geo = &zmCityCode
		}
		if zmAge := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZmAge; zmAge != modelUser.AgeUnkonwn {
			req.AgeScope = &zmAge
		}
		if templateTypes := r.convertTemplates(requestCtx); len(templateTypes) > 0 {
			req.TemplateTypes = templateTypes
		}
	}

	if gameTags := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).GameTags; len(gameTags) > 0 {
		req.GameTags = gameTags
	}

	for id, cfg := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config {
		switch requestCtx.GetBizContext().ZoneID {
		case modelZone.AdZoneMAU:
			if cfg.Close5208 == 1 {
				continue
			}
		case modelZone.AdZoneNuwa, modelZone.AdZoneZhiMengFeed:
			if cfg.Close5209 == 1 {
				continue
			}
		default:
			if cfg.Close5311 == 1 {
				continue
			}
		}
		req.UserID = append(req.UserID, id)
	}

	return req
}

func (r *RecallIndexLogic) convertTemplates(requestCtx *model.FrameRequestContext) []string {
	zmTemplate := requestCtx.GetBizContext().Headers["zm_templates"]
	if zmTemplate == "" {
		return nil
	}
	zmTemplates := strings.Split(zmTemplate, ",")
	if len(zmTemplates) == 0 {
		return nil
	}
	templates := make([]string, 0, len(zmTemplates))

	for _, t := range zmTemplates {
		switch t {
		case "1":
			templates = append(templates, "horizontal_image")
		case "2":
			templates = append(templates, "vertical_image")
		case "3":
			templates = append(templates, "horizontal_video")
		case "4":
			templates = append(templates, "vertical_video")
		}
	}
	return templates
}

func (r *RecallIndexLogic) convertAds(ctx context.Context, requestCtx *model.FrameRequestContext, ads map[int64]*adindex_thrift.Ad, recallType RecallType) []*model.FrameItem {
	items := make([]*model.FrameItem, 0, len(ads)<<Len2)
	for _, ad := range ads {
		items = append(items, r.convertAd(ctx, requestCtx, ad, recallType)...)
	}
	return items
}

func (r *RecallIndexLogic) convertAd(ctx context.Context, requestCtx *model.FrameRequestContext, ad *adindex_thrift.Ad, recallType RecallType) []*model.FrameItem {
	if ad == nil {
		return nil
	}

	items := make([]*model.FrameItem, 0, len(ad.Creatives))
	for _, cre := range ad.Creatives {
		if cre == nil {
			continue
		}
		items = append(items, r.buildItem(ctx, requestCtx, ad, cre, recallType))
	}
	return items
}

func (r *RecallIndexLogic) buildItem(ctx context.Context, requestCtx *model.FrameRequestContext, ad *adindex_thrift.Ad, cre *adindex_thrift.CreativeInfo, recallType RecallType) *model.FrameItem {
	item := model.NewFrameBizItemRowWithFieldCap(model.FrameDefaultFieldCap)
	item.SetBizItem(&modelItem.Item{Pandora: &plutusItem.Item{
		Deliver: plutusItem.DeliverData{
			UserDeliverConf: plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config[int64(ad.GetUserID())],
		},
	}})
	plutusModel.SetAdID(ctx, item, int64(ad.GetAdID()))
	plutusModel.SetCreativeID(ctx, item, cre.GetID())
	plutusModel.SetUserID(ctx, item, int64(ad.GetUserID()))
	plutusModel.SetCampaignID(ctx, item, int64(ad.GetCampaignID()))
	plutusModel.SetBidType(ctx, item, int64(ad.GetBidType()))
	plutusModel.SetOcpcStatus(ctx, item, ad.GetOcpcStatus())
	plutusModel.SetBidPrice(ctx, item, ad.GetBidPrice())
	plutusModel.SetIndexAd(ctx, item, ad)
	plutusModel.SetIndexCreative(ctx, item, cre)

	plutusModel.SetBottom(ctx, item, recallType == RecallTypeBottom)
	if recallType == RecallTypeUser {

	}
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Common = recallType == RecallTypeAds
	return item
}
