package datatransfer

import (
	"context"
	"fmt"
	"runtime/debug"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/msgmodel"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func StrMsgToAdMsg(ctx context.Context, msg []byte) (*msgmodel.AdMsg, error) {

	ad := &msgmodel.AdMsg{}
	err := json.Unmarshal(msg, ad)
	if err != nil {
		log.Errorf(ctx, "Unmarshal adMsg err : %+v", err)
		return nil, err
	}

	if len(ad.CreativeList) == 0 {
		log.Errorf(ctx, "len(ad.CreativeList) is zero")
		return nil, fmt.Errorf("ad.CreativeLis is empty")
	}

	creativeList := make([]*msgmodel.CreativeMsg, 0, 1)
	err = json.Unmarshal([]byte(ad.CreativeList), &creativeList)
	if err != nil {
		log.Errorf(ctx, "Unmarshal CreativeMsg err : %+v", err)
		return nil, err
	}

	if len(creativeList) != 1 {
		log.Errorf(ctx, "len(ad.CreativeList) is not one")
		return nil, fmt.Errorf("len(ad.creativeList) is not one")
	}

	ad.Ct = creativeList[0]
	return ad, nil
}

func MsgToCreative(ctx context.Context, adMsg *msgmodel.AdMsg) (*md.Creative, error) {
	var err error
	creative := &md.Creative{}

	creative.ID = fmt.Sprintf("ct:%d", adMsg.Ct.CreativeID)
	creative.PID = fmt.Sprintf("pt:%d", adMsg.AdID)
	creative.CreativeID = adMsg.Ct.CreativeID
	creative.UID = adMsg.Ct.UID
	creative.ContentGroupID = adMsg.Ct.ContentGroupID
	creative.Content = adMsg.Ct.GetContent()
	creative.ContentID = adMsg.Ct.EntityID
	creative.AuthorID = adMsg.Ct.AuthorMemberID
	creative.ContentType = adMsg.Ct.GetContentTypeString()
	creative.Imps = 0
	creative.View = 0
	creative.Pv = 0
	creative.LandingURL = adMsg.Ct.LandingURL

	creative.ViewTracks, err = String2StringSlice(adMsg.Ct.ImpTrackers)
	if err != nil {
		return creative, err
	}

	creative.ClickTracks, err = String2StringSlice(adMsg.Ct.ClickTrackers)
	if err != nil {
		return creative, err
	}

	creative.ValidTracks, err = String2StringSlice(adMsg.Ct.ValidTrackers)
	if err != nil {
		return creative, err
	}

	creative.ValidReadTracks, err = String2StringSlice(adMsg.Ct.ValidReadTrackers)
	if err != nil {
		return creative, err
	}

	creative.ActivityInfo = adMsg.Ct.ActivityInfo
	creative.ContentPluginRelation, err = String2StringSlice(adMsg.Ct.ContentPluginRelation)
	if err != nil {
		return creative, err
	}

	creative.ZmStatus = adMsg.Ct.ZmStatus
	creative.SimHashID = 0
	creative.QuestionID = adMsg.Ct.QuestionID
	creative.ContentAttachUID = adMsg.Ct.ContentAttachUID

	creative.Title, err = adMsg.Ct.GetTitle()
	if err != nil {
		return creative, err
	}
	creative.ClusterID = ""
	creative.ContentLandingURL = adMsg.Ct.LandingURL
	creative.ParentID = adMsg.Ct.ParentID
	creative.BootState = int64(adMsg.Ct.BootState)
	creative.TagoreSecondLevels = nil
	creative.ContentPluginDomainRelation = adMsg.Ct.ContentPluginDomainRelation
	creative.DynamicTitleInfos = nil
	creative.OpenSearchDynamicTitle = adMsg.Ct.OpenSearchDynamicTitle
	creative.SearchDynamicTitles, err = StringToSearchDynamicTitle(adMsg.Ct.SearchDynamicTitles)
	if err != nil {
		return creative, err
	}
	creative.OpenFeedDynamicTitle = adMsg.Ct.OpenDynamicTitle
	creative.FeedDynamicTitles, err = StringToFeedDynamicTitle(adMsg.Ct.DynamicTitles)
	if err != nil {
		return creative, err
	}
	creative.IsVideoAnswer = adMsg.Ct.IsVideoAnswer
	creative.PluginHasCallback = adMsg.Ct.PluginHasCallback
	creative.CheckBudget = adMsg.Ct.CheckBudget
	creative.IsBuySearchKeyword = adMsg.Ct.IsBuySearchKeyword()
	creative.IsGoods = adMsg.Ct.IsGoods
	creative.Placement = adMsg.Ct.Placement
	creative.SearchWordRecall = adMsg.Ct.SearchWordRecall
	creative.ContentPluginType = adMsg.Ct.GetContentPluginType()

	creative.ContentAITitle, err = StringToAITitle(adMsg.Ct.ContentAITitle)
	if err != nil {
		return creative, err
	}

	creative.CreativeAITitle, err = StringToAITitle(adMsg.Ct.CreativeAITitle)
	if err != nil {
		return creative, err
	}
	creative.SearchCardTag, err = String2StringSlice(adMsg.Ct.CardTag)
	if err != nil {
		return creative, err
	}

	creative.AiTitleSwitch = adMsg.Ct.DynamicTitleSwitch
	creative.VirtualBusinessType = adMsg.Ct.VirtualBusinessType
	creative.SpuIDs, err = String2Int64Slice(adMsg.Ct.SpuIDs)
	if err != nil {
		return creative, err
	}
	creative.VideoResourceID = adMsg.Ct.VideoResourceID
	creative.VideoFlag = int(adMsg.Ct.VideoFlag)
	creative.DynamicTitleSwitch = adMsg.Ct.DynamicTitleSwitch
	creative.ContentPluginCategory = adMsg.Ct.ContentPluginCategory
	creative.NewAsset, err = StringToNewAsset(adMsg.Ct.NewAsset)
	if err != nil {
		return creative, err
	}
	creative.AuthorAvatarPath = adMsg.Ct.AuthorAvatarPath
	creative.AuthorFullName = adMsg.Ct.AuthorFullName
	return creative, nil
}

func MsgToPromotion(ctx context.Context, adMsg *msgmodel.AdMsg) (*md.Promotion, error) {
	var err error
	promotion := &md.Promotion{}
	adMsg.HandleOcpxGoalZone()

	promotion.CostType = int8(adMsg.BidType)
	promotion.ServingLevel = int8(adMsg.GetCurrentServingLevel())
	promotion.ZocaServingLevel = int8(adMsg.GetCurrentZocaServingLevel())
	promotion.Status = 1
	promotion.Source = int8(adMsg.GetSourceType())
	promotion.TrafficSource = int8(adMsg.TrafficSource)
	promotion.OcpxType = int8(adMsg.OcpxStatus)
	promotion.ID = fmt.Sprintf("pt:%d", adMsg.AdID)
	promotion.ZoneIDs = adMsg.MustGetZoneIDsFromPZoneIDs()
	promotion.PositionIDs = adMsg.MustGetPositionIDs()
	promotion.TemplateName = adMsg.TemplateName
	promotion.AdvertiserID = adMsg.UserID
	promotion.AgentID = adMsg.AgentID
	promotion.CampID = adMsg.CampaignID
	promotion.AdID = adMsg.AdID
	promotion.ProductID = adMsg.ProductID
	promotion.ProductName = adMsg.ProductName
	promotion.StartTime = adMsg.GetDateBeginTS() // @todo 结果一定是123
	promotion.EndTime = adMsg.GetDateEndTS()     // @todo 结果一定是123
	promotion.PlanPv = 0                         // @todo 下掉
	promotion.BidPrice = float64(adMsg.Price)
	promotion.SearchBidPrice = float64(adMsg.SearchBidPrice)
	promotion.AdBidPrice = float64(adMsg.Price)
	promotion.AdSearchBidPrice = float64(adMsg.SearchBidPrice)
	promotion.ServingLevels = adMsg.GetServingLevels()
	promotion.ZocaServingLevels = adMsg.GetZocaServingLevels()
	promotion.BidFactors, err = StringToZoneBidFactor(adMsg.ZoneBidFactor)
	if err != nil {
		return promotion, err
	}
	promotion.ContentTarget = strconv.Itoa(int(adMsg.ContentTarget))
	promotion.ZoneIDMap = adMsg.GetZoneIDsMap()
	promotion.IndustryID = adMsg.IndustryID
	promotion.UserIndustryID = adMsg.UserIndustryID
	promotion.Budget = adMsg.GetMinBudget()
	promotion.OcpxPrice = float64(adMsg.ConversionPrice)
	promotion.AdOcpxPrice = float64(adMsg.ConversionPrice)
	promotion.OcpxGoal = int64(adMsg.OcpxGoal)
	promotion.MediaTypeMap = adMsg.GetMediaTypeMap()
	promotion.AreaTarget, err = StringToAreaTarget(adMsg.MustGetTargeting()) // @todo
	if err != nil {
		return promotion, err
	}

	promotion.MediaType = adMsg.MustMediaTypeIDsFD()
	promotion.Targeting, err = StringToTargeting(adMsg.Targeting)
	if err != nil {
		return promotion, err
	}
	promotion.Targeting.SetServingLevel(adMsg.GetServingLevels())
	promotion.Targeting.SetZoneIDs(adMsg.GetZoneIDsMap())
	promotion.Targeting.SetArea(promotion.AreaTarget.Area)
	promotion.Targeting.SetLiveArea(promotion.AreaTarget.LiveArea)

	promotion.SearchCostType = int8(adMsg.SearchBidType)
	promotion.SearchOcpxPrice = float64(adMsg.SearchConversionPrice)
	promotion.SearchOcpxGoal = int64(adMsg.SearchOcpxGoal)
	promotion.SearchOcpxType = int64(adMsg.SearchOcpxStatus)

	bootInfo, err := adMsg.Ct.GetBootInfo()
	if err != nil {
		return promotion, err
	}
	promotion.BootState = bootInfo.BootState
	promotion.BootID = bootInfo.BootID
	if promotion.BootState == 1 && promotion.BootID != 0 {
		promotion.IsBoot = true
	}

	promotion.EcpcStatus = int8(adMsg.EcpcStatus)
	promotion.SearchUniversalAdvertising = int8(adMsg.SearchUniversalAdvertising)
	promotion.SearchMaskKeywords, err = StringToMaskKeyword(adMsg.Ct.SearchMaskKeywords)
	if err != nil {
		return promotion, err
	}

	promotion.ProductParentID = adMsg.ProductParentID
	promotion.ProductParentName = adMsg.ProductParentName
	promotion.CancelPauseTimeUnix = adMsg.GetCancelPauseTimeTS()
	promotion.ServiceProvider = adMsg.ServiceProvider
	return promotion, nil
}

func DataTransfer(ctx context.Context, adMsg *msgmodel.AdMsg, isPreview bool) (*indexmodel.CPData, error) {
	cpData := &indexmodel.CPData{
		Version:     adMsg.MsgVersion,
		IndexStatus: adMsg.IndexStatus,
		CreativeID:  adMsg.Ct.CreativeID,
		ContentKey:  adMsg.Ct.GetContent(),
		UniqueID:    adMsg.Ct.GetUniqueID(),
	}

	if !isPreview && adMsg.IndexStatus == indexmodel.MsgTypeDel {
		cpData.CreativePromotion = nil
		return cpData, nil
	}

	creative, err := MsgToCreative(ctx, adMsg)
	if err != nil {
		log.Errorf(ctx, "MsgToCreative err : %+v", err)
		return nil, err
	}
	promotion, err := MsgToPromotion(ctx, adMsg)
	if err != nil {
		log.Errorf(ctx, "MsgToPromotion err : %+v", err)
		return nil, err
	}

	cp := md.NewCreativePromotion(creative, promotion)
	cpData.CreativePromotion = cp
	return cpData, nil
}

func SingleMsgProcess(ctx context.Context, msg []byte, isPreview bool) (*indexmodel.CPData, error) {
	defer func() {

		if r := recover(); r != nil {
			log.Errorf(ctx, "SingleMsgProcess revocer pkg: %v", debug.Stack())
		}
	}()

	adMsg, err := StrMsgToAdMsg(ctx, msg)
	if err != nil {
		statsd.Increment(marshErrCount)
		log.Errorf(ctx, "SingleMsgProcess marsh err : %+v, msg : %v ", err, string(msg))
		return nil, err
	}

	cpData, err := DataTransfer(ctx, adMsg, isPreview)
	if err != nil || adMsg.GetTransferErr() != nil {
		statsd.Increment(dtErrCount)
		log.Errorf(ctx, "SingleMsgProcess transfer err : %+v, adMsg transferErr : %+v, msg : %v ", err, adMsg.GetTransferErr(), string(msg))
		return nil, err
	}
	return cpData, nil
}

func BatchMsgProcess(ctx context.Context, msgs map[int64]string) ([]*indexmodel.CPData, error) {
	result := make([]*indexmodel.CPData, 0, initContentCnt)
	for _, msg := range msgs {
		cpData, err := SingleMsgProcess(ctx, []byte(msg), false)
		if err != nil {
			continue
		}
		result = append(result, cpData)
	}
	return result, nil
}
