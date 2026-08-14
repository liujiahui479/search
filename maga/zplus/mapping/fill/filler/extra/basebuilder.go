package extra

import (
	"context"
	"strconv"
	"strings"

	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type baseBuilder struct{}

func NewBaseBuilder() *baseBuilder {
	return &baseBuilder{}
}

func (b *baseBuilder) buildTrackURLCommonQueryInfo(ctx context.Context, param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo) {
	b.handleED(ctx, param, urlQueryInfo)
	b.handleQueryInfo(param, urlQueryInfo)
}

func (b *baseBuilder) handleED(ctx context.Context, param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo) {
	item := zplusItem.ZplusItem2(param.Item.Pandora)

	contents := strings.Split(item.Creative.Content, ":")

	urlQueryInfo.ED.ContentType = contents[0]
	urlQueryInfo.ED.ContentID = contents[1]
	urlQueryInfo.ED.MemberID = param.User.MemberId()
	urlQueryInfo.ED.Ark = param.Index + 1
	urlQueryInfo.ED.SessionID = param.SessionID
	urlQueryInfo.ED.AdZoneID = param.RequestCtx.GetBizContext().ZoneID
	urlQueryInfo.ED.AdvertiserID = param.Item.UserID
	urlQueryInfo.ED.AdID = item.Promotion.AdID
	urlQueryInfo.ED.CampID = strconv.FormatInt(item.Promotion.CampID, 10)
	urlQueryInfo.ED.CreativeID = param.Item.CreativeID
	urlQueryInfo.ED.CostType = item.CostType
	urlQueryInfo.ED.Cost = item.GetBill().Cost
	urlQueryInfo.ED.BidPrice = item.GetBill().BidPrice
	urlQueryInfo.ED.CtID = strings.Split(item.Creative.ID, ":")[1]
	urlQueryInfo.ED.Source = item.Promotion.Source
	urlQueryInfo.ED.ContentGroupID = item.Creative.ContentGroupID
	urlQueryInfo.ED.UID = item.Creative.UID
	urlQueryInfo.ED.UserIndustryID = item.Promotion.UserIndustryID
	urlQueryInfo.ED.IsCost = isCostYes
	urlQueryInfo.ED.ContentAttachUID = item.Creative.ContentAttachUID
	urlQueryInfo.ED.ProductID = item.Promotion.ProductID
	if len(item.Creative.ClusterID) > 0 {
		urlQueryInfo.ED.ClusterID = item.Creative.ClusterID
	}
	urlQueryInfo.ED.SimHashID = item.Creative.SimHashID
	urlQueryInfo.ED.PluginHasCallback = item.Creative.PluginHasCallback
	urlQueryInfo.ED.OcpxCvr = strconv.FormatFloat(item.Prediction.OcpxCvr, 'f', -1, 64)
	urlQueryInfo.ED.DeepCvr = strconv.FormatFloat(item.Prediction.DeepCvr, 'f', -1, 64)
	urlQueryInfo.ED.CheckBudget = item.Creative.CheckBudget
	urlQueryInfo.ED.IsGoods = item.Creative.IsGoods
	urlQueryInfo.ED.ContentPluginRelation = strings.Join(item.Creative.ContentPluginRelation, ",")
	urlQueryInfo.ED.AlgFactor = item.GetRanking().AlgFactor.JSONMarshal(ctx)
	urlQueryInfo.ED.MatchCrowds = strings.Join(item.GetBusiness().MatchCrowds, ",")
	urlQueryInfo.ED.ContentTarget = ""
}

func (b *baseBuilder) handleQueryInfo(param *BuilderParam, urlQueryInfo *model2.TrackURLQueryInfo) {
	bizCtx := zplusContext.ZplusContext2(param.RequestCtx.GetBizContext().Pandora)
	item := zplusItem.ZplusItem2(param.Item.Pandora)

	urlQueryInfo.UserIP = param.RequestCtx.GetBizContext().UserIP
	urlQueryInfo.Area = param.User.GetBizUser().Area
	urlQueryInfo.LiveArea = param.User.GetBizUser().LiveArea
	urlQueryInfo.RequestID = bizCtx.RequestID
	urlQueryInfo.Index = param.Index
	urlQueryInfo.DeliverStartTime = param.RequestCtx.GetBizContext().Timestamp.Unix()
	urlQueryInfo.Ctr = item.GetBusiness().RenderedFields.Ctr
	urlQueryInfo.ContentLevel = item.Content.GetLevel()
	urlQueryInfo.ImageStryle = track.MacroImageStyle
	urlQueryInfo.ZK = item.Creative.Zk
	urlQueryInfo.OcpxCtr = item.Prediction.OcpxCtr
	urlQueryInfo.AlgorithmWeight = item.GetRanking().AlgFactor.AlgorithmWeight
	urlQueryInfo.WeightCoef = item.GetRanking().AlgFactor.WeightCoef
	urlQueryInfo.Platform = strconv.FormatInt(param.User.GetBizUser().DeviceInfo.PlatformOS, 10)
	urlQueryInfo.ClientVersion = strings.ReplaceAll(param.RequestCtx.GetBizContext().ClientVersion, " ", "-")
	urlQueryInfo.MixInfo = track.MacroMixInfo
	urlQueryInfo.Exp = ""
}
