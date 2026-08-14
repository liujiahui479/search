package grpc

import (
	"context"
	"regexp"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
)

var imgTokenCompile = regexp.MustCompile(`\b[a-z0-9]+-[a-f0-9]{8,}\b`)

const (
	EcpmCalExpFlag = "ecpm_cal_exp_flag"
)

func (p *PredictorGrpc) parsePredictorPlatform(platform int64) predictor.Platform {
	platformType := predictor.Platform_PLATFORM_DEFAULT
	switch platform {
	case modelContext.PlatformTypeIOS:
		platformType = predictor.Platform_PLATFORM_IOS
	case modelContext.PlatformTypeAndroid:
		platformType = predictor.Platform_PLATFORM_ANDROID
	case modelContext.PlatformTypeMacosx:
		platformType = predictor.Platform_PLATFORM_MACOS
	case modelContext.PlatformTypeWindows:
		platformType = predictor.Platform_PLATFORM_WINDOWS
	}
	return platformType
}

func (p *PredictorGrpc) parsePredictorHomePage(homePage string) predictor.HomePage {
	var homePageType predictor.HomePage
	switch homePage {
	case zone.HomePageRecommend:
		homePageType = predictor.HomePage_HOMEPAGE_RECOMMEND
	case zone.HomePageFollow:
		homePageType = predictor.HomePage_HOMEPAGE_FOLLOW
	}
	return homePageType
}

func (p *PredictorGrpc) parsePredictorPageContext(answerID, questionID int64) *predictor.PageContext {
	if answerID != 0 {
		pageType := predictor.Page_PAGE_ANSWER
		pageToken := strconv.FormatInt(answerID, 10)
		return &predictor.PageContext{
			Type:  pageType,
			Token: pageToken,
		}
	} else if questionID != 0 {
		pageType := predictor.Page_PAGE_QUESTION
		pageToken := strconv.FormatInt(questionID, 10)
		return &predictor.PageContext{
			Type:  pageType,
			Token: pageToken,
		}
	}
	return nil
}

func (p *PredictorGrpc) parsePredictorQuery(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
) *predictor.Query {
	searchWords := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords
	searchQuery := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchQuery
	if len(searchWords) != 0 || searchQuery != "" {
		query := &predictor.Query{
			Words:         searchWords,
			QueryBertD64:  ArrayFloat64ConvertArrayFloat32(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).QueryBertD64),
			QueryBertD128: ArrayFloat64ConvertArrayFloat32(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).QueryBertD128),
		}
		if searchQuery != "" {
			query.RawQuery = searchQuery
		}
		return query
	}
	return nil
}

func (p *PredictorGrpc) constructSearchTriggerInfo(searchTerms []*plutus_adindex_thrift.SearchTerm) []*predictor.SearchTriggerInfo {
	if len(searchTerms) == 0 {
		return nil
	}

	ret := make([]*predictor.SearchTriggerInfo, 0, len(searchTerms))
	for _, st := range searchTerms {
		sti := &predictor.SearchTriggerInfo{}
		if st.Source == st.Term {
			sti.MatchMode = predictor.MatchMode_MATCHMODE_FULL_MATCH
		} else {
			sti.MatchMode = predictor.MatchMode_MATCHMODE_BROAD_MATCH
		}
		sti.QueryTerm = st.Source
		sti.MatchTerm = st.Term
		sti.MatchScore = float32(st.Score)
		ret = append(ret, sti)
	}
	return ret
}

func (p *PredictorGrpc) constructDeliverHours(hours []int64) []int32 {
	dh := make([]int32, 0, len(hours))
	for _, h := range hours {
		dh = append(dh, int32(h))
	}
	return dh
}

func (p *PredictorGrpc) constructVideoIDVertical(asset creativedb.AssetInfo) int64 {
	if asset.VerticalVideo != nil && asset.VerticalVideo.ID != "" {
		if videoID, e := strconv.ParseInt(asset.VerticalVideo.ID, 10, 64); e == nil {
			return videoID
		}
	}
	return 0
}

func (p *PredictorGrpc) constructTriggerType(ctx context.Context, item *model.FrameItem) predictor.TriggerType {
	switch {
	case plutusModel.GetIndexAd(ctx, item).GetInterestInfo() != nil:
		return predictor.TriggerType_TRIGGERTYPE_INTEREST
	case plutusModel.GetIndexAd(ctx, item).GetIntentionKeyword() != nil:
		return predictor.TriggerType_TRIGGERTYPE_KEYWORDS
	case len(plutusModel.GetIndexAd(ctx, item).GetCrowdIds()) > 0:
		return predictor.TriggerType_TRIGGERTYPE_INTENT_KEYWORDS
	case len(plutusModel.GetIndexAd(ctx, item).GetInterests()) > 0:
		return predictor.TriggerType_TRIGGERTYPE_CONTENT_KEYWORDS
	case len(plutusModel.GetIndexAd(ctx, item).GetKeywords()) > 0:
		return predictor.TriggerType_TRIGGERTYPE_REALTIME_KEYWORDS
	default:
		return predictor.TriggerType_TRIGGERTYPE_TONGTOU
	}
}

func (p *PredictorGrpc) constructTriggerCrowds(crowdIDs []string) []*predictor.TriggerInfo {
	var triggerCrowds []*predictor.TriggerInfo
	if len(crowdIDs) > 0 {
		triggerCrowds = make([]*predictor.TriggerInfo, 0, len(crowdIDs))
		for _, crowd := range crowdIDs {
			triggerCrowds = append(triggerCrowds, &predictor.TriggerInfo{
				Content: crowd,
				Score:   0,
				Source:  0,
			})
		}
	}
	return triggerCrowds
}

func (p *PredictorGrpc) constructTriggerInterest(interestInfo *plutus_adindex_thrift.Interest) []*predictor.TriggerInfo {
	var matchInterest []*predictor.TriggerInfo
	if interestInfo != nil {
		matchInterest = append(matchInterest, &predictor.TriggerInfo{
			Content: strconv.FormatInt(interestInfo.GetID(), 10),
			Score:   float32(interestInfo.GetScore()),
			Source:  int32(interestInfo.GetSource()),
		})
	}
	return matchInterest
}

func (p *PredictorGrpc) constructTriggerKeywords(intentionKwReport *plutus_adindex_thrift.IntentionKwReport) []*predictor.TriggerInfo {
	var triggerKeywords []*predictor.TriggerInfo
	if intentionKwReport != nil {
		triggerKeywords = append(triggerKeywords, &predictor.TriggerInfo{
			Content: intentionKwReport.GetKeyword(),
			Score:   float32(intentionKwReport.GetScore()),
			Source:  int32(intentionKwReport.GetSource()),
		})
	}
	return triggerKeywords
}

func (p *PredictorGrpc) constructRequest(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) *predictor.PredictRequest {
	expMap := make(map[string]string, 1)
	expMap[EcpmCalExpFlag] = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag
	return &predictor.PredictRequest{
		User:      p.constructUser(ctx, requestCtx, user),
		Ads:       p.constructAds(ctx, requestCtx, user, items),
		Context:   p.constructContext(ctx, requestCtx, user),
		SessionId: requestCtx.GetBizContext().PVID,
		Exps:      expMap,
	}
}

func (p *PredictorGrpc) constructUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *predictor.User {
	bizCtx := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)
	bizUser := user.GetBizUser()
	pandoraUser := plutusUser.PlutusUser(bizUser.Pandora)

	predictorUser := &predictor.User{
		UserId:       plutusModel.GetMemberID(ctx, user),
		ClientId:     plutusModel.GetClientID(ctx, user),
		BrushNum:     requestCtx.GetBizContext().UserBrushNum,
		CityCode:     int32(requestCtx.GetBizContext().CityCode),
		TopicDegree:  plutusModel.GetUserDMPTopic(ctx, user),
		UserLevel:    int32(plutusModel.GetUserType(ctx, user)),
		MemberHashId: plutusModel.GetMemberHashID(ctx, user),
		Gender:       cast.ToString(user.GetBizUser().Gender),
		UserAgent:    bizCtx.UserAgent,
		AppList:      bizUser.InstalledAPPList,
		CrowTagList:  pandoraCtx.ZMCrowdPackageIDs,
		OneId:        pandoraUser.OneID,
	}
	if device := bizUser.DeviceInfo; device != nil {
		predictorUser.Oaid = device.OAID
		predictorUser.Imei = device.IMEI
		predictorUser.Idfa = device.IDFA
		if len(device.CAIDs) > 0 {
			predictorUser.Caid1 = device.CAIDs[0].String()
		}
		if len(device.CAIDs) > 1 {
			predictorUser.Caid2 = device.CAIDs[1].String()
		}
		if device.OAIDMd5 != "" {
			predictorUser.OaidMd5 = device.OAIDMd5
		} else if device.OAID != "" {
			predictorUser.OaidMd5 = crypto.MD5([]byte(device.OAID))
		}
		if device.IDFAMd5 != "" {
			predictorUser.IdfaMd5 = device.IDFAMd5
		} else if device.IDFA != "" {
			predictorUser.IdfaMd5 = crypto.MD5([]byte(device.IDFA))
		}
	}
	return predictorUser
}

func (p *PredictorGrpc) constructAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*predictor.Ad {
	pageSize := config.GetInt("PREDICTOR_AD_INFO", text.N100)
	return slices.PaginateWithRet(items, pageSize, func(ts []*model.FrameItem) []*predictor.Ad {
		ads := make([]*predictor.Ad, 0, len(ts))
		for _, item := range ts {
			ads = append(ads, p.constructAdInfo(ctx, requestCtx, user, item))
		}
		return ads
	})
}

func (p *PredictorGrpc) constructAdInfo(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) *predictor.Ad {
	var isSpecialIndustry int64
	if val, err := p.riskControlKV.Get(ctx, riskcontroldb.Key{
		ItemID:   plutusModel.GetIndexAd(ctx, item).GetProductID(),
		ItemType: plutusModel.RiskControlIndustry,
	}); err == nil && val.(bool) {
		isSpecialIndustry = 1
	}

	var isSmartAd bool
	if positionIds := plutusModel.GetIndexAd(ctx, item).GetPositionIds(); len(positionIds) == 1 && positionIds[0] == 1 {
		isSmartAd = true
	}

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	var imgToken string
	if imgs := pandoraItem.CreativeInfo.NewAssetStruct.GetImgs(); len(imgs) > 0 {
		imgToken = imgTokenCompile.FindString(imgs[0])
	}
	return &predictor.Ad{
		AdId:                 int32(plutusModel.GetAdID(ctx, item)),
		CreativeId:           int32(plutusModel.GetCreativeID(ctx, item)),
		Sims:                 nil,
		MatchTopic:           nil,
		MatchKeyword:         plutusModel.GetIndexAd(ctx, item).GetKeywords(),
		CampaignId:           plutusModel.GetCampaignID(ctx, item),
		UserId:               plutusModel.GetUserID(ctx, item),
		ProductId:            plutusModel.GetIndexAd(ctx, item).GetProductID(),
		ProductUid:           plutusModel.GetIndexAd(ctx, item).GetProductUID(),
		IndustryId:           plutusModel.GetIndexAd(ctx, item).GetIndustryID(),
		TargetType:           plutusModel.GetIndexAd(ctx, item).GetTargetType(),
		AdDate:               plutusModel.GetIndexAd(ctx, item).GetStartTime(),
		BidPrice:             float32(plutusModel.GetBidPrice(ctx, item)),
		TriggerType:          p.constructTriggerType(ctx, item),
		IsSpecialIndustry:    isSpecialIndustry,
		MatchInterest:        p.constructTriggerInterest(plutusModel.GetIndexAd(ctx, item).GetInterestInfo()),
		TriggerKeyWords:      p.constructTriggerKeywords(plutusModel.GetIndexAd(ctx, item).GetIntentionKeyword()),
		TriggerCrowd:         p.constructTriggerCrowds(plutusModel.GetIndexAd(ctx, item).GetCrowdIds()),
		IsBidRequired:        plutusModel.GetOcpcStatus(ctx, item) == plutusModel.OCPCStage2,
		BidOfCpa:             float32(plutusModel.GetIndexAd(ctx, item).GetConversionPrice()),
		CampaignDailyBudget:  float32(plutusModel.GetIndexAd(ctx, item).GetCampaignDailyBudget()),
		TemplateId:           plutusModel.GetIndexCreative(ctx, item).GetTemplateID(),
		CreativeCreateTime:   plutusModel.GetCreativeInfo(ctx, item).CreativeCreateTime,
		OcpxGoal:             int32(plutusModel.GetIndexAd(ctx, item).GetOcpcGoal()),
		OcpxSecondStart:      plutusModel.GetIndexAd(ctx, item).GetOcpcSecondStart(),
		AdUpdateTime:         plutusModel.GetIndexAd(ctx, item).GetAdUpdateTime(),
		IsNormalTarget:       plutusModel.GetIndexCreative(ctx, item).GetIsNormalTarget(),
		IsFollow:             false,
		SearchTriggers:       p.constructSearchTriggerInfo(plutusModel.GetIndexAd(ctx, item).GetSearchTerms()),
		IsNewAder:            int32(plutusModel.GetIndexAd(ctx, item).GetUserSupportStage()),
		IsSmartAd:            isSmartAd,
		DeliverHours:         p.constructDeliverHours(plutusModel.GetIndexAd(ctx, item).GetHours()),
		PacingType:           int32(plutusModel.GetIndexAd(ctx, item).GetPutSpeed()),
		SupportStartDate:     plutusModel.GetIndexAd(ctx, item).GetSupportStartDate(),
		IntelligentConvLevel: plutusModel.GetIndexAd(ctx, item).GetIntelligentConvLevel(),
		CostType:             int32(plutusModel.GetBidType(ctx, item)),
		VideoIdHorizontal:    plutusModel.GetCreativeInfo(ctx, item).VideoIDInt64,
		VideoIdVertical:      p.constructVideoIDVertical(plutusModel.GetCreativeInfo(ctx, item).AssetStruct),
		DeepOcpxGoal:         plutusModel.GetIndexAd(ctx, item).GetDeepConversionGoal(),
		DeepOcpxStatus:       plutusModel.GetIndexAd(ctx, item).GetDeepConversionStatus(),
		DeepConvType:         plutusModel.GetIndexAd(ctx, item).GetDeepConversionType(),
		BidOfDeepCpa:         float32(plutusModel.GetIndexAd(ctx, item).GetDeepConversionPrice()),
		ProductName:          plutusModel.GetIndexAd(ctx, item).GetProductName(),
		CreativeTitle:        pandoraItem.CreativeInfo.NewAssetStruct.GetTitle(),
		CreativeDescription:  pandoraItem.CreativeInfo.NewAssetStruct.GetDesc(),
		CreativeImageToken:   imgToken,
	}
}

func (p *PredictorGrpc) constructContext(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *predictor.Context {
	bizCtx := requestCtx.GetBizContext()
	pandoraCtx := plutusContext.PlutusContext(bizCtx.Pandora)

	var isTestFlow bool
	if pandoraCtx.StressTest == "1" || plutusModel.IsPre() {
		isTestFlow = true
	}

	contextAnswerID := pandoraCtx.ContextAnswerID
	contextQuestionID := pandoraCtx.ContextQuestionID
	contentContext := p.constructContentContext(contextAnswerID, contextQuestionID)

	return &predictor.Context{
		AdZoneId:       int32(bizCtx.ZoneID),
		Timestamp:      bizCtx.Timestamp.Unix(),
		Platform:       p.parsePredictorPlatform(bizCtx.PlatformType),
		PageContext:    p.parsePredictorPageContext(contextAnswerID, contextQuestionID),
		Query:          p.parsePredictorQuery(ctx, requestCtx),
		Ip:             bizCtx.UserIP,
		NetworkType:    int32(user.GetBizUser().DeviceInfo.Network),
		IsTestFlow:     isTestFlow,
		Location:       pandoraCtx.Location,
		OsRelease:      user.GetBizUser().DeviceInfo.OsVersion,
		DeviceType:     bizCtx.Headers["devicetype"],
		Manufacturer:   user.GetBizUser().DeviceInfo.Brand,
		ScreenWidth:    user.GetBizUser().DeviceInfo.ScreenWidth,
		ScreenHeight:   user.GetBizUser().DeviceInfo.ScreenHeight,
		PageIndex:      cast.ToInt32(pandoraCtx.PageIndex),
		DeviceModel:    user.GetBizUser().DeviceInfo.Model,
		HomePageType:   p.parsePredictorHomePage(pandoraCtx.HomePageType),
		ContentContext: contentContext,
		AppId:          strconv.FormatInt(bizCtx.ChannelID, 10),
		BundleId:       bizCtx.BundleID,
		AppVersion:     bizCtx.BundleVersion,
		SlotId:         bizCtx.ThirdZoneID,
		SourceType:     bizCtx.MediaSourceType,
		Carrier:        pandoraCtx.OperatorType,
	}
}

func (p *PredictorGrpc) toRankCreatives(requestCtx *model.FrameRequestContext, ctx context.Context, items []*model.FrameItem, scores []*predictor.Score) {
	pageSize := config.GetInt("PREDICTOR_RANK_CREATIVE", PageSizeDefault)
	itemMaps := p.convertItemMap(items)
	slices.PaginateWithoutRet(scores, pageSize, func(ts []*predictor.Score) {
		p.pageToRankCreatives(requestCtx, ctx, itemMaps, ts)
	})
}

func (p *PredictorGrpc) pageToRankCreatives(requestCtx *model.FrameRequestContext, ctx context.Context, items map[int64]*model.FrameItem, scores []*predictor.Score) {
	expFlag := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag
	for _, s := range scores {
		item := items[int64(s.CreativeId)]
		if item == nil {
			log.Errorf(ctx, "[PredictorGrpc] toRankCreatives findItem fail: requestId=%v, adID=%v, creativeID=%v", requestCtx.GetCommonContext().RequestId(), s.AdId, s.CreativeId)
			continue
		}

		plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
			plutusItem.PlutusItem(item.GetBizItem().Pandora).AlgFactors = s.GetAlgFactors()
			continue
		}
		p.toRankCreative(ctx, requestCtx, s, item, expFlag)
	}
}

func (p *PredictorGrpc) convertItemMap(items []*model.FrameItem) map[int64]*model.FrameItem {
	itemMap := make(map[int64]*model.FrameItem, len(items))
	for _, item := range items {
		itemMap[item.GetBizItem().CreativeID] = item
	}
	if len(itemMap) != len(items) {
		log.Errorf(context.Background(), "[PredictorGrpc] convertItemMap fail: itemMap length %d not equal items length %d", len(itemMap), len(items))
	}
	return itemMap
}

func (p *PredictorGrpc) constructContentContext(contextAnswerID, contextQuestionID int64) *predictor.ContentContext {
	if contextAnswerID == 0 && contextQuestionID == 0 {
		return nil
	}

	contentContext := &predictor.ContentContext{}
	if contextAnswerID != 0 {
		contentContext.AnswerId = cast.ToString(contextAnswerID)
	}
	if contextQuestionID != 0 {
		contentContext.QuestionId = cast.ToString(contextQuestionID)
	}
	return contentContext
}

func (p *PredictorGrpc) toRankCreative(ctx context.Context, requestCtx *model.FrameRequestContext, s *predictor.Score, item *model.FrameItem, expFlag string) {
	if ct := s.CreativeType; ct != nil {
		plutusModel.SetRankInfo(ctx, item, &plutusItem.RankCreativeInfo{
			Type:           int64(ct.GetType()),
			Content:        ct.GetContent(),
			HistoryCtr:     float64(ct.GetHistoryCtr()),
			MemberCoreTerm: ct.GetMemberCoreTerm(),
		})
	}
	plutusModel.SetEstimateBid(ctx, item, float64(s.EstimateBid))
	plutusModel.SetEstimateCpmBid(ctx, item, float64(s.GetEstimateCpmBid()))
	plutusModel.SetAlgFactors(ctx, item, s.GetAlgFactors())
	plutusModel.SetCtr(ctx, item, float64(s.GetScore()))
	plutusModel.SetModelCTR(ctx, item, float64(s.GetModelCtr()))
	plutusModel.SetRankCVR(ctx, item, float64(s.GetFinalCvr()))
	plutusModel.SetModelCVR(ctx, item, float64(s.GetModelCvr()))
	plutusModel.SetRankConvRate(ctx, item, float64(s.GetRankConvRate()))
	plutusModel.SetModelConvRate(ctx, item, float64(s.GetModelConvRate()))
	plutusModel.SetPayScore(ctx, item, p.getAlgFactor(ctx, s.GetAlgFactors(), "payscore", 0))

	if plutusContext.IsEcpmCalExpEnabled(expFlag) {
		plutusModel.SetModelCTR(ctx, item, float64(s.GetScore()))
		plutusModel.SetModelConvRate(ctx, item, float64(s.GetRankConvRate()))
	}
}

func (p *PredictorGrpc) getAlgFactor(ctx context.Context, algFactors map[string]string, key string, def float64) float64 {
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
