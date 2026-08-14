package genfeature

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/cross"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/zrec/zfeature-client-go/client"
)

type GenItemFeature struct {
	*mapping.Paginator
}

func NewGenItemFeature(name string, config map[string]string) *GenItemFeature {
	l := &GenItemFeature{
		Paginator: mapping.NewPaginator(name, config),
	}
	l.Func = l.mapping
	return l
}

//nolint:misspell
func (m *GenItemFeature) mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	zfeatureAbClient := client.NewZfeatureClient(client.EnableProtoClone())
	memberID := util.GetMemberIDInt64(ctx, user)
	modifyFn := zfeatureAbClient.GetModifyFunc("effect-ad-content", memberID)

	featureInfoList := make([]*serving.FeatureInfo, 0, len(items))

	for _, item := range items {
		currFeatureRow, _ := item.GetMap(ctx, plutusModel.Feature)
		itemFeature, ok := currFeatureRow.(*feature.ContentInfo)
		if !ok || itemFeature == nil {
			itemFeature = &feature.ContentInfo{}
		}
		featureInfo := &serving.FeatureInfo{
			ContentInfo: itemFeature,
		}

		featureInfoList = append(featureInfoList, featureInfo)
	}

	newFeatureList := featureInfoList
	if modifyFn != nil {
		newFeatureList = modifyFn(featureInfoList...)
	}
	if len(newFeatureList) != len(items) {
		return nil, fmt.Errorf("feature list length not match")
	}

	for idx, item := range items {

		creativeInfo := &ad.CreativeInfo{}
		creativeInfo.Campain = &ad.Campain{}
		creativeInfo.Campain.CampaignId = util.GetCampaignID(ctx, item)
		creativeInfo.Campain.TemplateId = util.GetTemplateID(ctx, item)
		creativeInfo.Campain.HasTarget = util.GetHasTarget(ctx, item)

		creativeInfo.AdMeta = &ad.AdMeta{}
		creativeInfo.AdMeta.CreativeId = util.GetCreativeIDString(ctx, item)
		creativeInfo.AdMeta.AdId = util.GetAdIDString(ctx, item)
		creativeInfo.AdMeta.IndustryId = util.GetIndustryID(ctx, item)
		creativeInfo.AdMeta.AdvertiserId = util.GetAdvertiserIDString(ctx, item)
		creativeInfo.AdMeta.BidType = util.GetCostType(ctx, item)
		creativeInfo.AdMeta.CampaignId = util.GetCampaignIDString(ctx, item)
		creativeInfo.AdMeta.RealProductId = util.GetProductIDString(ctx, item)
		creativeInfo.AdMeta.ProductName = util.GetProductName(ctx, item)

		creativeInfo.CreativeText = util.GetCreativeMerge(ctx, item).GetCreativeText()

		creativeInfo.CreativeTopicKeyWord = util.GetCreativeMerge(ctx, item).GetCreativeTopicKeyWord()
		creativeInfo.CreativeTerm = util.GetCreativeMerge(ctx, item).GetCreativeTerm()
		creativeInfo.DynamicCreative = util.GetCreativeMerge(ctx, item).GetDynamicCreative()
		creativeInfo.TargetType = util.GetTargetType(ctx, item)
		creativeInfo.CampaignUserId = util.GetAdvertiserID(ctx, item)
		creativeInfo.ProductId = util.GetProductID(ctx, item)
		creativeInfo.AdConvInfo = &ad.ConvMeta{}
		creativeInfo.AdConvInfo.AdActionsToday = util.GetAdActionsToday(ctx, item)
		creativeInfo.AdConvInfo.AdActionsYesterday = util.GetAdActionsYesterday(ctx, item)
		creativeInfo.AdConvInfo.AdActionsDBYesterday = util.GetAdActionsDBYesterday(ctx, item)
		creativeInfo.AdConvInfo.AdActionsMonth = util.GetAdActionsMonth(ctx, item)
		creativeInfo.AdConvInfo.AdActionsLastNHour = util.GetAdActionsLastNHour(ctx, item)
		creativeInfo.AdConvInfo.CampaignActions = &ad.AdActionStatisticMeta{}
		creativeInfo.AdConvInfo.CampaignActions.ActionsYesterday = util.GetCampaignActionsYesterday(ctx, item)
		creativeInfo.AdConvInfo.CampaignActions.ActionsDBYesterday = util.GetCampaignActionsDBYesterday(ctx, item)
		creativeInfo.AdConvInfo.CostRate = util.GetCostRate(ctx, item)
		creativeInfo.AdConvInfo.OcpcInfo = &ad.OCPCMeta{}
		creativeInfo.AdConvInfo.OcpcInfo.OcpxGoal = util.GetOcpxGoalString(ctx, item)
		creativeInfo.AdConvInfo.OcpcInfo.CpaExcepted = util.GetBidOfCpa(ctx, item)

		creativeInfo.PeAction = util.GetPeAction(ctx, item)
		creativeInfo.CreativeInterests = &ad.CreativeInterests{}
		creativeInfo.CreativeInterests.CommercialCategory1Interests = util.GetCommercialCategoryInterests(ctx, item, "category_first")
		creativeInfo.CreativeInterests.CommercialCategory2Interests = util.GetCommercialCategoryInterests(ctx, item, "category_second")

		creativeInfo.HorizontalVideoInfo = util.GetHorizontalVideoInfo(ctx, item)

		creativeInfo.VerticalVideoInfo = util.GetVerticalVideoInfo(ctx, item)

		var itemFeature *feature.ContentInfo
		if newFeatureList[idx] == nil || newFeatureList[idx].ContentInfo == nil {
			itemFeature = &feature.ContentInfo{}
		}
		itemFeature = newFeatureList[idx].ContentInfo

		creativeInfo.VideoStatisticInfo = &ad.VideoStatisticMeta{}

		{
			videoActionsAllWeekViewV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsAll().GetStatisticWeek().GetViewV2()
			videoActionsAllWeekConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsAll().GetStatisticWeek().GetConventionsV2()
			videoActionsAllWeekVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsAll().GetStatisticWeek().GetVideoPlayTimeV2()
			videoActionsAllWeekVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsAll().GetStatisticWeek().GetVideoPlayFinishV2()
			videoActionsClickAllWeekClickV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetClickV2()
			videoActionsClickAllWeekConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetConventionsV2()
			videoActionsClickAllWeekVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetVideoPlayTimeV2()
			videoActionsClickAllWeekVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetCreativeVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetVideoPlayFinishV2()

			creativeInfo.VideoStatisticInfo.CreativeVideoStats = &ad.VideoActionMeta{
				VideoActionsAll: &ad.StatisticUnit{
					StatisticWeek: &ad.AdStatisticMetricEntry{
						ViewV2:            &videoActionsAllWeekViewV2,
						ConventionsV2:     &videoActionsAllWeekConventionsV2,
						VideoPlayTimeV2:   &videoActionsAllWeekVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsAllWeekVideoPlayFinishV2,
					},
				},
				VideoActionsClickAll: &ad.StatisticUnit{
					StatisticWeek: &ad.AdStatisticMetricEntry{
						ClickV2:           &videoActionsClickAllWeekClickV2,
						ConventionsV2:     &videoActionsClickAllWeekConventionsV2,
						VideoPlayTimeV2:   &videoActionsClickAllWeekVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsClickAllWeekVideoPlayFinishV2,
					},
				},
			}
		}

		{
			videoActionsAllWeekViewV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticWeek().GetViewV2()
			videoActionsAllWeekConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticWeek().GetConventionsV2()
			videoActionsAllWeekVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticWeek().GetVideoPlayTimeV2()
			videoActionsAllWeekVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticWeek().GetVideoPlayFinishV2()
			videoActionsAllMonthViewV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticMonth().GetViewV2()
			videoActionsAllMonthConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticMonth().GetConventionsV2()
			videoActionsAllMonthVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticMonth().GetVideoPlayTimeV2()
			videoActionsAllMonthVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsAll().GetStatisticMonth().GetVideoPlayFinishV2()
			videoActionsClickAllWeekClickV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetClickV2()
			videoActionsClickAllWeekConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetConventionsV2()
			videoActionsClickAllWeekVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetVideoPlayTimeV2()
			videoActionsClickAllWeekVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticWeek().GetVideoPlayFinishV2()
			videoActionsClickAllMonthClickV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticMonth().GetClickV2()
			videoActionsClickAllMonthConventionsV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticMonth().GetConventionsV2()
			videoActionsClickAllMonthVideoPlayTimeV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticMonth().GetVideoPlayTimeV2()
			videoActionsClickAllMonthVideoPlayFinishV2 := itemFeature.GetAdCreative().GetVideoStatisticInfo().GetSecondIndustryVideoStats().GetVideoActionsClickAll().GetStatisticMonth().GetVideoPlayFinishV2()

			creativeInfo.VideoStatisticInfo.SecondIndustryVideoStats = &ad.VideoActionMeta{
				VideoActionsAll: &ad.StatisticUnit{
					StatisticWeek: &ad.AdStatisticMetricEntry{
						ViewV2:            &videoActionsAllWeekViewV2,
						ConventionsV2:     &videoActionsAllWeekConventionsV2,
						VideoPlayTimeV2:   &videoActionsAllWeekVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsAllWeekVideoPlayFinishV2,
					},
					StatisticMonth: &ad.AdStatisticMetricEntry{
						ClickV2:           &videoActionsAllMonthViewV2,
						ConventionsV2:     &videoActionsAllMonthConventionsV2,
						VideoPlayTimeV2:   &videoActionsAllMonthVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsAllMonthVideoPlayFinishV2,
					},
				},
				VideoActionsClickAll: &ad.StatisticUnit{
					StatisticWeek: &ad.AdStatisticMetricEntry{
						ClickV2:           &videoActionsClickAllWeekClickV2,
						ConventionsV2:     &videoActionsClickAllWeekConventionsV2,
						VideoPlayTimeV2:   &videoActionsClickAllWeekVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsClickAllWeekVideoPlayFinishV2,
					},
					StatisticMonth: &ad.AdStatisticMetricEntry{
						ClickV2:           &videoActionsClickAllMonthClickV2,
						ConventionsV2:     &videoActionsClickAllMonthConventionsV2,
						VideoPlayTimeV2:   &videoActionsClickAllMonthVideoPlayTimeV2,
						VideoPlayFinishV2: &videoActionsClickAllMonthVideoPlayFinishV2,
					},
				},
			}
		}

		cc := &cross.Cross{}
		cc.EffectCross = &cross.EffectCross{}
		cc.EffectCross.TextThemeShortTermProductNameCross = util.GetTextThemeShortTermProductNameCross(ctx, item)
		cc.EffectCross.TextThemeLongTermProductNameCross = util.GetTextThemeLongTermProductNameCross(ctx, item)
		cc.EffectCross.TextBayesSecondRealtimeProductNameCross = util.GetTextBayesSecondRealtimeProductNameCross(ctx, item)
		cc.EffectCross.TextBayesFirstRealtimeProductNameCross = util.GetTextBayesFirstRealtimeProductNameCross(ctx, item)
		cc.EffectCross.TextBayesSecondShortTermProductNameCross = util.GetTextBayesSecondShortTermProductNameCross(ctx, item)
		cc.EffectCross.TextBayesFirstShortTermProductNameCross = util.GetTextBayesFirstShortTermProductNameCross(ctx, item)
		cc.EffectCross.TextBayesSecondLongTermProductNameCross = util.GetTextBayesSecondLongTermProductNameCross(ctx, item)
		cc.EffectCross.TextBayesFirstLongTermProductNameCross = util.GetTextBayesFirstLongTermProductNameCross(ctx, item)
		cc.EffectCross.TextInterestWordShortTermProductNameCross = util.GetTextInterestWordShortTermProductNameCross(ctx, item)
		cc.EffectCross.TextInterestWordLongTermProductNameCross = util.GetTextInterestWordLongTermProductNameCross(ctx, item)
		cc.EffectCross.QuestionIdProductNameCross = []string{fmt.Sprintf("%d_%s", util.GetQuestionIdInt(ctx, requestCtx), util.GetProductNameString(ctx, item))}
		cc.EffectCross.AnswerIdProductNameCross = []string{fmt.Sprintf("%d_%s", util.GetAnswerIdInt(ctx, requestCtx), util.GetProductNameString(ctx, item))}

		appinfo := &content.AppInfo{}
		if creativeInfo.AdMeta.ProductName != nil {
			t := util.GetAppInfo(*creativeInfo.AdMeta.ProductName)
			if t != nil {
				appinfo.Space = t.Space
				appinfo.Age = t.Age
				appinfo.Category = t.Category
			}
		}

		if appinfo.Space == 0 {
			appinfo.SpaceLevel = 0
		} else if appinfo.Space < 100 {
			appinfo.SpaceLevel = 100
		} else if appinfo.Space < 1000 {
			appinfo.SpaceLevel = 1000
		} else if appinfo.Space < 2000 {
			appinfo.SpaceLevel = 2000
		} else {
			appinfo.SpaceLevel = 100000
		}

		creativeText := &content.CreativeText{}
		creativeText.CreativeTextEmbedding = util.GetCreativeTextEmb(ctx, item)
		creativeText.CreativeImageEmbedding = util.GetCreativeImageEmb(ctx, item)

		newItemFeature := &feature.ContentInfo{
			AdCreative:  creativeInfo,
			TagCoreInfo: itemFeature.TagCoreInfo,
			Cross:       cc,
			ZplusInfo: &content.ZplusInfo{
				AppInfo:      appinfo,
				CreativeText: creativeText,
			},
		}
		util.SetContentInfo(ctx, item, newItemFeature)
		util.SetCreativeInfo(ctx, item, creativeInfo)
	}
	return items, nil
}
