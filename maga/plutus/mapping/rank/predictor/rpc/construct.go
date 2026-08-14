package rpc

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/thrift-go/ad_ctr_thrift"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (p *CtrRPC) constructUser(ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) *ad_ctr_thrift.User {
	ctrUser := ad_ctr_thrift.NewUser()
	ctrUser.UserID = typeconv.ToPointer(plutusModel.GetMemberID(ctx, user))
	ctrUser.ClientID = typeconv.ToPointer(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID)
	ctrUser.BrushNum = &requestCtx.GetBizContext().UserBrushNum
	ctrUser.TopicDegree = plutusModel.GetUserDMPTopic(ctx, user)
	if cityCode := requestCtx.GetBizContext().CityCode; cityCode > 0 {
		ctrUser.CityCode = typeconv.ToPointer(int32(cityCode))
	}

	ctrUser.Gender = typeconv.ToPointer(cast.ToString(user.GetBizUser().Gender))
	ctrUser.UserLevel = typeconv.ToPointer(int32(plutusModel.GetUserType(ctx, user)))
	if memberHashID := plutusModel.GetMemberHashID(ctx, user); memberHashID != "" {
		ctrUser.MemberHashID = &memberHashID
	}
	return ctrUser
}

func (p *CtrRPC) constructAdInfos(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*ad_ctr_thrift.AdInfo {
	pageSize := config.GetInt("PREDICTOR_AD_INFO", text.N100)
	return slices.PaginateWithRet(items, pageSize, func(ts []*model.FrameItem) []*ad_ctr_thrift.AdInfo {
		adInfos := make([]*ad_ctr_thrift.AdInfo, 0, len(ts))
		for _, item := range ts {
			adInfos = append(adInfos, p.constructAdInfo(ctx, requestCtx, user, item))
		}
		return adInfos
	})
}

func (p *CtrRPC) constructContext(ctx2 context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
) *ad_ctr_thrift.Context {
	ctx := ad_ctr_thrift.NewContext()
	ctx.AdZoneID = int32(requestCtx.GetBizContext().ZoneID)
	ctx.PlatformType = p.constructPlatform(requestCtx.GetBizContext().PlatformType)
	ctx.TimeStamp = typeconv.ToPointer(requestCtx.GetBizContext().Timestamp.Unix())

	contextAnswerID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextAnswerID
	contextQuestionID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextQuestionID
	contextArticleID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID
	ctx.PageContext = p.constructPageContext(contextAnswerID, contextQuestionID)
	ctx.ContentContext = p.constructContentContext(contextAnswerID, contextQuestionID, contextArticleID)

	switch plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType {
	case zone.HomePageRecommend:
		ctx.Homepagetype = ad_ctr_thrift.HomePageType_RECOMMEND
	case zone.HomePageFollow:
		ctx.Homepagetype = ad_ctr_thrift.HomePageType_FOLLOW
	}

	ctx.Query = p.constructQuery(ctx2, requestCtx)
	if location := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Location; len(location) > 0 {
		ctx.Location = &location
	}
	ctx.IP = typeconv.ToPointer(requestCtx.GetBizContext().UserIP)
	ctx.NetworkType = typeconv.ToPointer(int32(user.GetBizUser().DeviceInfo.Network))
	if osRelease := user.GetBizUser().DeviceInfo.OsVersion; len(osRelease) > 0 {
		ctx.OsRelease = &osRelease
	}

	if dt := requestCtx.GetBizContext().Headers["devicetype"]; len(dt) > 0 {
		ctx.DeviceType = &dt
	}
	if modelV := user.GetBizUser().DeviceInfo.Model; len(modelV) > 0 {
		ctx.DeviceModel = &modelV
	}
	if brand := user.GetBizUser().DeviceInfo.Brand; len(brand) > 0 {
		ctx.Manufacturer = &brand
	}
	if width := user.GetBizUser().DeviceInfo.ScreenWidth; len(width) > 0 {
		ctx.ScreenWidth = &width
	}
	if height := user.GetBizUser().DeviceInfo.ScreenHeight; len(height) > 0 {
		ctx.ScreenHeight = &height
	}
	if pageIndex := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).PageIndex; pageIndex != "" {
		pi := cast.ToInt32(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).PageIndex)
		ctx.PageIndex = &pi
	}
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StressTest == "1" || plutusModel.IsPre() {
		ctx.IsTestFlow = true
	}
	ctx.ExpToken = map[string]string{}

	return ctx
}

func (p *CtrRPC) constructPlatform(platform int64) *ad_ctr_thrift.PlatformType {
	platformType := ad_ctr_thrift.PlatformType_DEFAULT
	switch platform {
	case modelContext.PlatformTypeIOS:
		platformType = ad_ctr_thrift.PlatformType_IOS
	case modelContext.PlatformTypeAndroid:
		platformType = ad_ctr_thrift.PlatformType_ANDROID
	case modelContext.PlatformTypeMacosx:
		platformType = ad_ctr_thrift.PlatformType_MAC_OS_X
	case modelContext.PlatformTypeWindows:
		platformType = ad_ctr_thrift.PlatformType_WINDOWS
	}
	return &platformType
}

func (p *CtrRPC) constructToken() string {
	return ""
}

func (p *CtrRPC) constructAdInfo(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) *ad_ctr_thrift.AdInfo {
	var triggerCrowds []*ad_ctr_thrift.TriggerInfo
	creativeInfo := plutusModel.GetCreativeInfo(ctx, item)
	indexCreative := plutusModel.GetIndexCreative(ctx, item)
	indexAd := plutusModel.GetIndexAd(ctx, item)
	if crowdIDs := indexAd.GetCrowdIds(); len(crowdIDs) > 0 {
		triggerCrowds = make([]*ad_ctr_thrift.TriggerInfo, 0, len(crowdIDs))
		for _, crowd := range crowdIDs {
			triggerCrowds = append(triggerCrowds, &ad_ctr_thrift.TriggerInfo{
				TriggerContent: crowd,
				Score:          0,
				Source:         0,
			})
		}
	}

	var isSpecialIndustry int64
	if val, err := p.riskControlKV.Get(ctx, riskcontroldb.Key{ItemID: indexAd.GetProductID(), ItemType: plutusModel.RiskControlIndustry}); err == nil && val.(bool) {
		isSpecialIndustry = 1
	}

	var isSmartAd bool
	if positionIds := indexAd.GetPositionIds(); len(positionIds) == 1 && positionIds[0] == 1 {
		isSmartAd = true
	}

	return &ad_ctr_thrift.AdInfo{
		AdID:                 int32(plutusModel.GetAdID(ctx, item)),
		CreativeID:           int32(plutusModel.GetCreativeID(ctx, item)),
		Sims:                 nil,
		MatchTopic:           nil,
		MatchKeyword:         indexAd.GetKeywords(),
		CampainID:            plutusModel.GetCampaignID(ctx, item),
		UserID:               plutusModel.GetUserID(ctx, item),
		ProductID:            indexAd.GetProductID(),
		ProductUID:           indexAd.GetProductUID(),
		IndustryID:           indexAd.GetIndustryID(),
		TargetType:           indexAd.GetTargetType(),
		AdDate:               indexAd.GetStartTime(),
		BidPrice:             plutusModel.GetBidPrice(ctx, item),
		TriggerType:          p.constructTriggerType(ctx, item),
		IsSpecialIndustry:    isSpecialIndustry,
		MatchInterest:        nil,
		TriggerKeyWords:      nil,
		TriggerCrowd:         triggerCrowds,
		IsBidRequired:        typeconv.ToPointer(indexAd.GetOcpcStatus() == plutusModel.OCPCStage2),
		BidOfCpa:             typeconv.ToPointer(indexAd.GetConversionPrice()),
		CampaignDailyBudget:  typeconv.ToPointer(float64(indexAd.GetCampaignDailyBudget())),
		TemplateID:           typeconv.ToPointer(indexCreative.GetTemplateID()),
		CreativeCreateTime:   typeconv.ToPointer(creativeInfo.CreativeCreateTime),
		OcpxGoal:             typeconv.ToPointer(int32(indexAd.GetOcpcGoal())),
		OcpxSecondStart:      typeconv.ToPointer(indexAd.GetOcpcSecondStart()),
		AdUpdateTime:         typeconv.ToPointer(indexAd.GetAdUpdateTime()),
		IsQueryTarget:        typeconv.ToPointer(indexCreative.GetIsQueryTarget()),
		IsNormalTarget:       typeconv.ToPointer(indexCreative.GetIsNormalTarget()),
		IsFollow:             false,
		SearchTriggers:       p.constructSearchTriggerInfo(ctx, item),
		IsNewAder:            int32(indexAd.GetUserSupportStage()),
		IsSmartAd:            &isSmartAd,
		DeliverHours:         p.constructDeliverHours(indexAd.GetHours()),
		PacingType:           typeconv.ToPointer(int32(indexAd.GetPutSpeed())),
		SupportStartDate:     typeconv.ToPointer(indexAd.GetSupportStartDate()),
		IntelligentConvLevel: typeconv.ToPointer(indexAd.GetIntelligentConvLevel()),
		CostType:             typeconv.ToPointer(indexAd.GetBidType()),
		VideoIDHorizontal:    typeconv.ToPointer(creativeInfo.VideoIDInt64),
		VideoIDVertical:      p.constructVideoIDVertical(ctx, item),
		DeepOcpxGoal:         typeconv.ToPointer(indexAd.GetDeepConversionGoal()),
		DeepOcpxStatus:       typeconv.ToPointer(indexAd.GetDeepConversionStatus()),
		DeepConvType:         typeconv.ToPointer(indexAd.GetDeepConversionType()),
		BidOfDeepCpa:         typeconv.ToPointer(indexAd.GetDeepConversionPrice()),
		ProductName:          typeconv.ToPointer(indexAd.GetProductName()),
	}
}

func (p *CtrRPC) constructPageContext(contextAnswerID, contextQuestionID int64) *ad_ctr_thrift.PageContext {
	if contextAnswerID != 0 {
		return &ad_ctr_thrift.PageContext{
			PageType:  typeconv.ToPointer(ad_ctr_thrift.PageType_ANSWER),
			PageToken: typeconv.ToPointer(cast.ToString(contextAnswerID)),
		}
	} else if contextQuestionID != 0 {
		return &ad_ctr_thrift.PageContext{
			PageType:  typeconv.ToPointer(ad_ctr_thrift.PageType_QUESTION),
			PageToken: typeconv.ToPointer(cast.ToString(contextQuestionID)),
		}
	}
	return nil
}

func (p *CtrRPC) constructContentContext(contextAnswerID, contextQuestionID, contextArticleID int64) *ad_ctr_thrift.ContentContext {
	if contextAnswerID == 0 && contextQuestionID == 0 && contextArticleID == 0 {
		return nil
	}

	contentContext := ad_ctr_thrift.NewContentContext()
	if contextAnswerID != 0 {
		contentContext.AnswerID = typeconv.ToPointer(cast.ToString(contextAnswerID))
	}
	if contextQuestionID != 0 {
		contentContext.QuestionID = typeconv.ToPointer(cast.ToString(contextQuestionID))
	}
	if contextArticleID != 0 {
		contentContext.ArticleID = typeconv.ToPointer(cast.ToString(contextArticleID))
	}
	return contentContext
}

func (p *CtrRPC) constructTriggerType(
	ctx context.Context,
	item *model.FrameItem,
) *ad_ctr_thrift.TriggerType {
	switch {
	case len(plutusModel.GetIndexAd(ctx, item).GetCrowdIds()) > 0:
		return ad_ctr_thrift.TriggerTypePtr(ad_ctr_thrift.TriggerType_INTENT_KEYWORDS)
	case len(plutusModel.GetIndexAd(ctx, item).GetInterests()) > 0:
		return ad_ctr_thrift.TriggerTypePtr(ad_ctr_thrift.TriggerType_CONTENT_KEYWORDS)
	case len(plutusModel.GetIndexAd(ctx, item).GetKeywords()) > 0:
		return ad_ctr_thrift.TriggerTypePtr(ad_ctr_thrift.TriggerType_REALTIME_KEYWORDS)
	default:
		return ad_ctr_thrift.TriggerTypePtr(ad_ctr_thrift.TriggerType_TONGTOU)
	}
}

func (p *CtrRPC) constructSearchTriggerInfo(ctx context.Context, item *model.FrameItem) []*ad_ctr_thrift.SearchTriggerInfo {
	searchTerms := plutusModel.GetIndexAd(ctx, item).GetSearchTerms()
	if len(searchTerms) == 0 {
		return nil
	}

	ret := make([]*ad_ctr_thrift.SearchTriggerInfo, 0, len(searchTerms))
	for _, st := range searchTerms {
		sti := ad_ctr_thrift.NewSearchTriggerInfo()
		if st.Source == st.Term {
			sti.MatchType = ad_ctr_thrift.WordMatchType_FULL_MATCH
		} else {
			sti.MatchType = ad_ctr_thrift.WordMatchType_BROAD_MATCH
		}
		sti.QueryTerm = st.Source
		sti.MatchTerm = st.Term
		sti.MatchScore = st.Score
		ret = append(ret, sti)
	}
	return ret
}

func (p *CtrRPC) constructDeliverHours(hours []int64) []int32 {
	dh := make([]int32, 0, len(hours))
	for _, h := range hours {
		dh = append(dh, int32(h))
	}
	return dh
}

func (p *CtrRPC) constructVideoIDVertical(ctx context.Context, item *model.FrameItem) *int64 {
	asset := plutusModel.GetCreativeInfo(ctx, item).AssetStruct
	if asset.VerticalVideo != nil && asset.VerticalVideo.ID != "" {
		if videoID, e := strconv.ParseInt(asset.VerticalVideo.ID, 10, 64); e == nil {
			return &videoID
		}
	}
	return nil
}

func (p *CtrRPC) constructQuery(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
) *ad_ctr_thrift.Query {
	searchWords := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords
	searchQuery := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchQuery
	if (len(searchWords) != 0) || searchQuery != "" {
		return &ad_ctr_thrift.Query{
			Words:         searchWords,
			RawQuery:      &searchQuery,
			QueryBertD64:  plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).QueryBertD64,
			QueryBertD128: plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).QueryBertD128,
		}
	}
	return nil
}

func (p *CtrRPC) convertItemMap(
	ctx context.Context,
	items []*model.FrameItem,
) map[int64]*model.FrameItem {
	itemMap := make(map[int64]*model.FrameItem, len(items))
	for _, item := range items {
		itemMap[plutusModel.GetCreativeID(ctx, item)] = item
	}
	return itemMap
}

func (p *CtrRPC) pageToRankCreatives(
	ctx context.Context,
	items map[int64]*model.FrameItem,
	scores []*ad_ctr_thrift.PerformanceCtrScores,
) {
	for _, s := range scores {
		item := items[int64(s.CreativeID)]
		if item == nil {
			log.Errorf(ctx, "[CtrRPC] toRankCreatives findItem by adID:%d, creativeID:%d fail ", s.AdID, s.CreativeID)
			continue
		}

		plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
		p.toRankCreative(ctx, s, item)
	}
}

func (p *CtrRPC) toRankCreatives(
	ctx context.Context,
	items []*model.FrameItem,
	scores []*ad_ctr_thrift.PerformanceCtrScores,
) {
	pageSize := config.GetInt("PREDICTOR_RANK_CREATIVE", text.N100)
	itemMaps := p.convertItemMap(ctx, items)
	slices.PaginateWithoutRet(scores, pageSize, func(ts []*ad_ctr_thrift.PerformanceCtrScores) {
		p.pageToRankCreatives(ctx, itemMaps, ts)
	})
}

func (p *CtrRPC) toRankCreative(ctx context.Context, s *ad_ctr_thrift.PerformanceCtrScores, item *model.FrameItem) {
	if s.IsSetCreativeType() {
		plutusModel.SetRankInfo(ctx, item, &plutusItem.RankCreativeInfo{
			Type:           int64(s.GetCreativeType().GetType()),
			Content:        s.GetCreativeType().GetContent(),
			HistoryCtr:     s.GetCreativeType().GetHistoryCtr(),
			MemberCoreTerm: s.GetCreativeType().GetMemberCoreTerm(),
		})
	}

	newAdEcpmBoost := 1.0
	newAdCostDiscount := 1.0
	if s.GetOcpmNewAd() == 1 {
		newAdEcpmBoost = p.getAlgFactor(ctx, s.GetAlgFactors(), "OcpmNewAdEcpmBoost", newAdEcpmBoost)
		newAdCostDiscount = p.getAlgFactor(ctx, s.GetAlgFactors(), "OcpmNewAdCostDiscount", newAdCostDiscount)
	}

	plutusModel.SetCtr(ctx, item, s.GetScore())
	plutusModel.SetEstimateBid(ctx, item, s.GetEstimateBid())
	plutusModel.SetEstimateCpmBid(ctx, item, s.GetEstimateCpmBid())
	plutusModel.SetRankCVR(ctx, item, s.GetFinalCvr())
	plutusModel.SetAlgFactors(ctx, item, s.GetAlgFactors())
	plutusModel.SetModelCTR(ctx, item, s.GetModelCtr())
	plutusModel.SetModelCVR(ctx, item, s.GetModelCvr())
	plutusModel.SetRankConvRate(ctx, item, s.GetRankConvRate())
	plutusModel.SetModelConvRate(ctx, item, s.GetModelConvRate())
}

func (p *CtrRPC) getAlgFactor(ctx context.Context, algFactors map[string]string, key string, def float64) float64 {
	weightStr, ok := algFactors[key]
	if !ok {
		return def
	}
	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil {
		log.Errorf(ctx, "get algFactor %s parse error %v", key, err)
		return def
	}
	return weight
}
