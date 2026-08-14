package predict

import (
	"context"
	"math"
	"strconv"
	"time"
	"unicode"

	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	featurecontext "git.in.zhihu.com/pb-go/feature-schema-proto/feature/context"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/cross"
	aicontent "git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/user"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type FeatureBuilder struct {
	*mapping.Paginator
}

func NewFeatureBuilder(name string, config map[string]string) *FeatureBuilder {
	builder := &FeatureBuilder{
		Paginator: mapping.NewPaginator(name, config),
	}

	builder.Func = builder.bizMapping

	return builder
}

func (b *FeatureBuilder) InitLogic(name string, config map[string]string) (any, error) {
	b.Paginator = mapping.NewPaginator(name, config)
	b.Func = b.bizMapping

	return b, nil
}

func (b *FeatureBuilder) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	zplusContext.ZplusContext3(requestCtx).AddPredictItems(items)

	now := time.Now()
	bizUser := zplusUser.ZplusUser3(user)
	bizContext := zplusContext.ZplusContext3(requestCtx)
	bizContext.Features.ReqFeature = &feature.ContextInfo{
		Request: &featurecontext.Request{
			RequestId:   bizContext.RequestID,
			RequestTime: now.Unix(),
			RequestHour: int32(now.Hour()),
			RequestWeek: int32(now.Weekday()),
			Platform:    requestCtx.GetBizContext().PlatformToString(),
		},
	}

	bizContext.Features.ReqContent = buildRequestContent(requestCtx)

	bizUser.Features.UserInfo = buildUserFeature(requestCtx, user)

	for _, item := range items {
		contentFeature := BuildContentFeature(item, user, requestCtx)

		zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().ContentInfo = contentFeature

	}

	return items, nil
}

func buildUserFeature(requestCtx *model.FrameRequestContext, u *model.FrameUser) *feature.UserInfo {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	bizUser := zplusUser.ZplusUser3(u)
	queryInfo := bizContext.Features.QueryInfo

	hanNum := CountChinese(queryInfo.Query)
	lengthType := "short"
	//nolint:mnd // 用户 query 的中文字数
	if hanNum > 5 {
		lengthType = "long"
	}

	var userFeature *feature.UserInfo
	if bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		userFeature = &feature.UserInfo{}
	} else {
		userFeature = bizUser.Features.UserInfo
	}
	userFeatureInfo := &feature.UserInfo{
		Ai: &user.UserProfile{
			UserIdentity: &user.UserIdentity{
				Id: u.MemberId(),
			},
		},
		Query: &feature.Query{
			Query:            queryInfo.Query,
			QueryTerms:       queryInfo.Segments,
			EmbeddingDim_64:  &common.Vector{Values: float64ToFloat32Slice(queryInfo.BertEmbedding64d)},
			EmbeddingDim_128: &common.Vector{Values: float64ToFloat32Slice(queryInfo.BertEmbedding128d)},
			QueryChineseNum:  hanNum,
			QueryLengthType:  lengthType,
		},
		Profile:     bizUser.Features.UserTagProfile,
		Member:      userFeature.GetMember(),
		Common:      userFeature.GetCommon(),
		TagCoreInfo: userFeature.GetTagCoreInfo(),
		Action:      userFeature.GetAction(),
		CreatorInfo: userFeature.GetCreatorInfo(),
	}

	if userFeature.GetAi() != nil {
		userFeatureInfo.Ai = userFeature.GetAi()
	}

	return userFeatureInfo
}

func CountChinese(chinese string) (count int64) {
	for _, char := range chinese {
		if unicode.Is(unicode.Han, char) {
			count++
		}
	}
	return
}

func float64ToFloat32Slice(float64Slice []float64) []float32 {
	float32Slice := make([]float32, len(float64Slice))
	for i, v := range float64Slice {
		float32Slice[i] = float32(v)
	}
	return float32Slice
}

func buildRequestContent(requestCtx *model.FrameRequestContext) *feature.ContentInfo {
	info := &feature.ContentInfo{}
	info.ZplusSearchContent = &content.ZplusSearch{SearchHashId: requestCtx.GetBizContext().Headers[zplusContext.HeaderXZaRequestID]}
	return info
}

func BuildContentFeature(item *model.FrameItem, user *model.FrameUser, requestCtx *model.FrameRequestContext) *feature.ContentInfo {
	bizItem := zplusItem.ZplusItem3(item)
	userFeature := zplusUser.ZplusUser3(user).Features.UserInfo
	contentFeature := bizItem.GetContent().GetFeatureInfo().GetContentInfo()

	userTagCoreInfoUpgrade := userFeature.GetTagCoreInfoUpgrade()
	contentCoreInfoUpgrade := contentFeature.GetTagCoreInfoUpgrade()

	crossFeature := &cross.UserProfileMatch{
		TextInterestWordLongTermMatchScoreUpgrade:  getMatchMaxScore(contentCoreInfoUpgrade, userTagCoreInfoUpgrade, interestWordLongTerm),
		TextInterestWordShortTermMatchScoreUpgrade: getMatchMaxScore(contentCoreInfoUpgrade, userTagCoreInfoUpgrade, interestWordShortTerm),
		TextThemeLongTermMatchScoreUpgrade:         getMatchMaxScore(contentCoreInfoUpgrade, userTagCoreInfoUpgrade, themeLongTerm),
		TextThemeShortTermMatchScoreUpgrade:        getMatchMaxScore(contentCoreInfoUpgrade, userTagCoreInfoUpgrade, themeShortTerm),
	}

	_cross := &cross.Cross{
		ZplusSearchCross: &cross.ZplusSearchCross{
			RelScore: float32(bizItem.OriginalTitle.Relation.RelationScore),
		},
		UserProfileMatch: crossFeature,
	}

	promotion := bizItem.Promotion

	zplusInfo := contentFeature.GetZplusInfo()
	if zplusInfo == nil {
		zplusInfo = &content.ZplusInfo{}
	}
	zplusInfo.ZplusMeta = &content.ZplusMeta{
		AdvertiserId:     promotion.AdvertiserID,
		SecondIndustryId: promotion.IndustryID,
	}

	zplusInfo.ZplusMeta.CreativeId = bizItem.Creative.CreativeID

	feat := contentFeature
	ai := feat.GetAi()
	if ai == nil {
		ai = &aicontent.ContentProfile{DocIdentity: item.GetCommonItem().Id()}
	}
	zplusSearch := BuildZplusSearchContent(item, requestCtx)

	return &feature.ContentInfo{
		Ai:          ai,
		Meta:        feat.GetMeta(),
		CreatorInfo: feat.GetCreatorInfo(),
		Record: &content.Record{
			FinalInfo:  &content.FinalInfo{FinalScore: 0.0},
			RecallInfo: []*content.RecallInfo{{RecallSource: "mock", QueueName: "dzplus_search_queue", RecallScore: 0.0}},
		},
		Media:  feat.GetMedia(),
		Parent: feat.GetParent(),
		AdCreative: &ad.CreativeInfo{AdMeta: &ad.AdMeta{
			CreativeId: typeconv.ToPointer(strconv.FormatInt(bizItem.Creative.CreativeID, 10)),
		}},
		Cross:              _cross,
		Profile:            bizItem.Content.GetTagProfile(),
		Stats:              feat.GetStats(),
		ZplusSearchContent: &zplusSearch,
		ZplusInfo:          zplusInfo,
		TagCoreInfo:        feat.GetTagCoreInfo(),
		TagCoreInfoUpgrade: feat.GetTagCoreInfoUpgrade(),
	}
}

func BuildZplusSearchContent(item *model.FrameItem, requestCtx *model.FrameRequestContext) content.ZplusSearch {
	bizItem := zplusItem.ZplusItem3(item)
	return content.ZplusSearch{
		Ad: &content.ZplusSearchAd{
			BidPrice:  float32(getBidPrice(requestCtx.GetBizContext().ZoneID, bizItem)),
			OcpxPrice: bizItem.GetBill().OcpcConvPirce,
			Budget:    bizItem.Promotion.Budget,
			CostType:  int64(bizItem.GetBill().OcpcCostType),
			IsSecond:  bizItem.GetBill().OcpcSecondStage,
		},
		Content: bizItem.Content.EmbeddingFeature,
	}
}

func getMatchMaxScore(contentTags *common.TagCoreInfo, userTags *common.TagCoreInfo, tag string) float32 {
	if contentTags == nil || userTags == nil {
		return 0
	}
	contentTagItems := getContentTagCoreItems(contentTags, tag)
	userTagItems := getUserTagCoreItems(userTags, tag)
	maxScore := float64(0)

	tempMap := make(map[int64]float64, len(userTagItems.GetMetas()))
	for _, v := range userTagItems.GetMetas() {
		tempMap[v.Id] = v.Score
	}

	if contentTagItems != nil {
		for _, v := range contentTagItems.GetMetas() {
			if v, ok := tempMap[v.Id]; ok {
				maxScore = math.Max(maxScore, v)
			}
		}
	}
	return float32(maxScore)
}

//nolint:mnd
func getBidPrice(zone int64, v *zplusItem.Item) float64 {
	var bidPrice float64
	bidPrice = math.Max(v.Promotion.SearchBidPrice, v.Promotion.BidPrice)
	if b, ok := v.Promotion.BidFactors[zone]; ok {
		bidPrice = float64(b.Factor) * bidPrice / 100
	}
	return bidPrice
}

func getContentTagCoreItems(tagCoreInfoUpgrade *common.TagCoreInfo, tag string) *common.TagCoreItems {
	switch tag {
	case interestWordLongTerm, interestWordShortTerm:
		if tagCoreInfoUpgrade.GetInterestWord() != nil {
			return tagCoreInfoUpgrade.GetInterestWord()
		}
	case themeLongTerm, themeShortTerm:
		if tagCoreInfoUpgrade.GetTheme() != nil {
			return tagCoreInfoUpgrade.GetTheme()
		}
	}
	return nil
}

func getUserTagCoreItems(tagCoreInfoUpgrade *common.TagCoreInfo, tag string) *common.TagCoreItems {
	switch tag {
	case interestWordLongTerm:
		if tagCoreInfoUpgrade.GetTextInterestWordLongTerm() != nil {
			return tagCoreInfoUpgrade.GetTextInterestWordLongTerm()
		}
	case interestWordShortTerm:
		if tagCoreInfoUpgrade.GetTextInterestWordShortTerm() != nil {
			return tagCoreInfoUpgrade.GetTextInterestWordShortTerm()
		}
	case themeLongTerm:
		if tagCoreInfoUpgrade.GetTextThemeLongTerm() != nil {
			return tagCoreInfoUpgrade.GetTextThemeLongTerm()
		}
	case themeShortTerm:
		if tagCoreInfoUpgrade.GetTextThemeShortTerm() != nil {
			return tagCoreInfoUpgrade.GetTextThemeShortTerm()
		}
	}
	return nil
}

const (
	interestWordLongTerm  = "interestWordLongTerm"
	interestWordShortTerm = "interestWordShortTerm"
	themeLongTerm         = "themeLongTerm"
	themeShortTerm        = "themeShortTerm"
)
