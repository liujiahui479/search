package requestlog

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	adindex_thrift "git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

func (p *FillRequestLogLogic) requestID(ctx context.Context, requestCtx *model.FrameRequestContext, n int) string {
	if pvIDs := requestCtx.GetBizContext().PVIDs; len(pvIDs) > n {
		return pvIDs[n]
	}
	return requestCtx.GetBizContext().PVID
}

func (p *FillRequestLogLogic) actionType(stressTest bool) string {
	if stressTest {
		return "ft_request"
	}
	return "1"
}

func (p *FillRequestLogLogic) abTest(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	abParam := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).XAbParam
	adIndexAdjust := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdIndexAdjust
	ret := ""
	if adIndexAdjust == "1" {
		ret = "Ad-Index-Adjust=" + cast.ToString(adIndexAdjust)
	}

	if ret == "" && abParam != "" {
		return abParam
	}
	if abParam == "" {
		return ret
	}
	return abParam + ";" + ret
}

func (p *FillRequestLogLogic) newUser(isNewUser bool) string {
	if isNewUser {
		return "1"
	}
	return "0"
}

func (p *FillRequestLogLogic) coordinate(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	lng := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CoordLng
	lat := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CoordLat
	if lng == "" || lat == "" {
		return ""
	}
	return lat + "," + lng
}

func (p *FillRequestLogLogic) utmSource(ctx context.Context, requestCtx *model.FrameRequestContext) string {
	if IsAdBottomNewPath(requestCtx.GetBizContext().ZoneID, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdNativeType) {
		return "business"
	} else if IsAdBottomZone(requestCtx.GetBizContext().ZoneID) {
		return "community"
	}
	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).UtmSource
}

func (p *FillRequestLogLogic) getIntentionKeywords(ctx context.Context, item *model.FrameItem) string {
	var message *IntentionMessage
	indexAd := plutusModel.GetIndexAd(ctx, item)
	if ik := indexAd.GetIntentionKeyword(); ik != nil {
		message = &IntentionMessage{
			Type:    IntentionKwType,
			Message: ik,
		}
	} else if len(indexAd.GetKeywords()) > 0 {
		message = &IntentionMessage{
			Type: KeywordType,
		}
	} else if ci := indexAd.GetCommodityIntention(); ci != nil {
		message = &IntentionMessage{
			Type:    STMessageType,
			Message: ci,
		}
	} else if ii := indexAd.GetInterestInfo(); ii != nil {
		message = &IntentionMessage{
			Type:    NewInterestType,
			Message: ii,
		}
	} else if topics := indexAd.GetTopics(); len(topics) > 0 {
		message = &IntentionMessage{
			Type:    InterestType,
			Message: topics,
		}
	} else if crowdID := indexAd.GetCrowdIds(); len(crowdID) > 0 {
		message = &IntentionMessage{
			Type: CrowdType,
		}
	} else {
		message = &IntentionMessage{
			Type: NormalType,
		}
	}

	message.CreativeType = plutusModel.GetRankInfo(ctx, item)
	statsd.Increment(fmt.Sprintf(intentionType, message.Type))
	if bytes, e := json.Marshal(message); e != nil {
		log.Errorf(ctx, "marshal intention fail: %s", e.Error())
	} else {
		return string(bytes)
	}

	return ""
}

func (p *FillRequestLogLogic) constructCreativeStrategy(creativeStrategy adindex_thrift.CreativeStrategy) adindex_thrift.CreativeStrategy {
	cs := adindex_thrift.CreativeStrategy_OPTIMAL
	if creativeStrategy == adindex_thrift.CreativeStrategy_RANDOM {
		cs = adindex_thrift.CreativeStrategy_RANDOM
	}
	return cs
}

func (p *FillRequestLogLogic) getTarget(user *model.FrameUser) string {
	target := &Target{
		AgeScope: &user.GetBizUser().Age,
	}

	if price := plutusUser.PlutusUser(user.GetBizUser().Pandora).EquipmentPrice; price > 0 {
		target.DevicePrice = &price
	}
	bytes, _ := json.Marshal(target)
	return string(bytes)
}

func (p *FillRequestLogLogic) getIsQueryTarget(ctx context.Context, item *model.FrameItem) string {
	if plutusModel.GetPerformancePreferred(ctx, item) == plutusModel.PerformancePreferredBottom {
		return "2"
	}
	return "0"
}

func (p *FillRequestLogLogic) constructMatchSearchWords(ctx context.Context, item *model.FrameItem) []string {
	if len(plutusModel.GetIndexAd(ctx, item).GetSearchTerms()) > 0 {
		return plutusModel.GetIndexAd(ctx, item).GetKeywords()
	}
	return nil
}

func (p *FillRequestLogLogic) constructNewStyle(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) string {
	zoneID := requestCtx.GetBizContext().ZoneID
	creativeInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo
	if creativeInfo == nil || creativeInfo.Style == nil {
		return ""
	}
	var ret *string
	switch {
	case zone.IsAppStyleZone(zoneID):
		ret = creativeInfo.Style.GetNewStyle(zoneID, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Location)
	case zone.IsFrontEndStyleZoneIDs(zoneID) || zone.IsWebStyleZoneIDs(zoneID):
		ret = creativeInfo.Style.GetNewStyle(zoneID, "")
	}
	if ret == nil {
		return ""
	}
	return *ret
}

func (p *FillRequestLogLogic) constructCanvasToken(ctx context.Context, item *model.FrameItem) *string {
	if canvasData := plutusModel.GetCreativeInfo(ctx, item).CanvasData; canvasData == nil || canvasData.CanvasLanding == nil || canvasData.CanvasLanding.CanvasToken == "" {
		return nil
	} else {
		return &canvasData.CanvasLanding.CanvasToken
	}
}

func (p *FillRequestLogLogic) constructRankBidPrice(ctx context.Context, item *model.FrameItem) float64 {
	switch plutusModel.GetBidType(ctx, item) {
	case plutusModel.BidTypeOCPC:
		return plutusModel.GetEstimateBid(ctx, item)
	case plutusModel.BidTypeOCPM:
		return plutusModel.GetEstimateCpmBid(ctx, item)
	}
	return 0
}

type factScore struct {
	FactBidPrice        float64 `json:"fact_bid"`
	FactCtr             float64 `json:"fact_ctr"`
	FactCvr             float64 `json:"fact_cvr"`
	Tower               bool    `json:"tower"`
	CtrQuickDefaultType string  `json:"ctr_quick_type,omitempty"`
	CvrQuickDefaultType string  `json:"cvr_quick_type,omitempty"`
	ModelAbGroup        string  `json:"model_ab_group,omitempty"`
	ModelCvrAbGroup     string  `json:"model_cvr_ab_group,omitempty"`
	ModelLaunchAbGroup  string  `json:"model_launch_ab_group,omitempty"`
	ModelLaunchScore    float64 `json:"model_launch_score,omitempty"`
}

func (p *FillRequestLogLogic) constructDebugInfo(requestCtx *model.FrameRequestContext, item *model.FrameItem, zoneID int64) string {
	if item == nil {
		return ""
	}
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	fs := &factScore{
		FactBidPrice: pandoraItem.FactBidPrice,
		FactCtr:      pandoraItem.FactCtr,
		FactCvr:      pandoraItem.FactCvr,
		Tower:        true,
	}
	if pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp || zoneID == modelZone.AdZoneZoca {
		fs.CvrQuickDefaultType = pandoraItem.CvrQuickDefaultType
		fs.CtrQuickDefaultType = pandoraItem.CtrQuickDefaultType
		fs.ModelAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID
		fs.ModelCvrAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID
		fs.ModelLaunchAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ModelLaunchExpID
		fs.ModelLaunchScore = pandoraItem.ModelLaunchScore
	}
	if bytes, _ := json.Marshal(fs); len(bytes) > 0 {
		return string(bytes)
	}
	return ""
}

type quickappExtra struct {
	CtrQuickDefaultType string  `json:"ctr_quick_default_type,omitempty"`
	CvrQuickDefaultType string  `json:"cvr_quick_default_type,omitempty"`
	ChannelType         string  `json:"channel_type,omitempty"`
	ModelAbGroup        string  `json:"model_ab_group,omitempty"`
	ModelCvrAbGroup     string  `json:"model_cvr_ab_group,omitempty"`
	ModelLaunchAbGroup  string  `json:"model_launch_ab_group,omitempty"`
	ModelLaunchScore    float64 `json:"model_launch_score,omitempty"`
	RTABidWeight        float64 `json:"rta_bid_weight,omitempty"`
	SupportECPM         float64 `json:"support_ecpm,omitempty"`
	SupportCost         float64 `json:"support_cost,omitempty"`
	Bidcoefficient      float64 `json:"bid_coeff,omitempty"`
	ZMDiscount          float64 `json:"zm_discount,omitempty"`
	Retention           float64 `json:"retention,omitempty"`
	NewInstallECPM      float64 `json:"new_install_ecpm,omitempty"`
	RankECPM            float64 `json:"rank_ecpm,omitempty"`
}

func (p *FillRequestLogLogic) constructQuickappExtra(item *model.FrameItem, requestCtx *model.FrameRequestContext) string {
	qe := &quickappExtra{}
	qe.ChannelType = cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType)

	if item != nil {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

		if pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZoca {
			qe.CvrQuickDefaultType = pandoraItem.CvrQuickDefaultType
			qe.CtrQuickDefaultType = pandoraItem.CtrQuickDefaultType
			qe.ModelAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID
			qe.ModelCvrAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID
			qe.ModelLaunchAbGroup = plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ModelLaunchExpID
			qe.ModelLaunchScore = pandoraItem.ModelLaunchScore
		}
		if pandoraItem.RTABidCoefficient > 0 {
			qe.RTABidWeight = pandoraItem.RTABidCoefficient
		}
		qe.SupportECPM = pandoraItem.RankFactor.SupportECPM
		qe.SupportCost = pandoraItem.RankFactor.SupportCost
		qe.Bidcoefficient = pandoraItem.RankFactor.Bidcoefficient
		qe.ZMDiscount = pandoraItem.RankFactor.ZMDiscount
		qe.Retention = pandoraItem.RankFactor.Retention
		qe.NewInstallECPM = pandoraItem.RankFactor.NewInstallECPM
		qe.RankECPM = pandoraItem.RankFactor.RankECPM
	}

	if bytes, _ := json.Marshal(qe); len(bytes) > 0 {
		return string(bytes)
	}
	return ""
}
