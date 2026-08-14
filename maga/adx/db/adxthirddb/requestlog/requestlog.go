package requestlog

import (
	"strconv"

	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type RequestLog struct {
	pdbThird       *adxItem.PDBThird
	adxDsp         *adxdsp.AdxDsp
	adxOrder       *adxorder.AdxOrder
	adxThirdAdZone *adxthirdadzone.AdxThirdAdZone
}

func NewRequestLog(thirdInfo *third.ThirdInfo) *RequestLog {
	return &RequestLog{
		pdbThird:       thirdInfo.PDBThird,
		adxDsp:         thirdInfo.AdxDsp,
		adxOrder:       thirdInfo.AdxOrder,
		adxThirdAdZone: thirdInfo.AdxThirdAdZone,
	}
}

func (r *RequestLog) BuildRequestLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) {
	if r.adxOrder.GetSaleType() == adxorder.SaleTypePDB {
		r.newPDBRequestLog(requestCtx, user, item)
		return
	}
	r.newAdxRequestLog(requestCtx, user, item)
}

func (r *RequestLog) newAdxRequestLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) {
	pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
	trackLog := tracklog.NewAdxLog(tracklog.ActionTypeRequest, requestCtx, user)
	trackLog.Priority = strconv.FormatInt(r.adxOrder.Priority, 10)
	trackLog.InnerTag = pandoraItem.Reason
	trackLog.DealID = strconv.FormatInt(r.adxOrder.DealID, 10)
	trackLog.DspID = strconv.FormatInt(r.adxDsp.ID, 10)
	trackLog.AdID = strconv.FormatInt(r.adxOrder.Extension.GetExtensionAdID(), 10)
	trackLog.AdSource = strconv.FormatInt(r.adxDsp.System, 10)
	trackLog.ADCreativeID = strconv.FormatInt(r.adxOrder.Extension.GetCreativeID(), 10)
	trackLog.Cost = strconv.FormatInt(pandoraItem.GetBidPrice(), 10)
	trackLog.BidPrice = strconv.FormatInt(pandoraItem.GetBidPrice(), 10)
	trackLog.AdType = "display"
	if r.adxThirdAdZone != nil {
		trackLog.ThirdPosID = r.adxThirdAdZone.ThZoneID
	}
	if pandoraItem.IsBottom {
		trackLog.Bottom = "1"
	}
	if pandoraItem.IsFromCache {
		trackLog.IsCache = "1"
	} else {
		trackLog.IsCache = "0"
	}
	if len(pandoraItem.Creatives) > 0 {
		trackLog.AnimateStyle = cast.ToString(pandoraItem.Creatives[0].AnimateStyleType)
		if pandoraItem.Creatives[0].ThirdCreativeID != nil {
			trackLog.CreativeID = typeconv.ToValue(pandoraItem.Creatives[0].ThirdCreativeID)
		}
		if pandoraItem.Creatives[0].ThirdTemplateID != nil {
			trackLog.TemplateID = strconv.FormatInt(typeconv.ToValue(pandoraItem.Creatives[0].ThirdTemplateID), 10)
		}
		if pandoraItem.Creatives[0].ThirdIndustryID != nil {
			trackLog.IndustryID = typeconv.ToValue(pandoraItem.Creatives[0].ThirdIndustryID)
		}
		if pandoraItem.Creatives[0].GetPackageName() != "" {
			trackLog.APPPackageName = pandoraItem.Creatives[0].GetPackageName()
		}
	}
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).SafeDeliverInfo.AppendAdxRequestLog(r.adxOrder.DealID, pandoraItem.IsFromCache, &adxContext.KafkaLog{
		Topic:     adxContext.TopicAdAdxLog,
		LogStruct: trackLog,
	})
}

func (r *RequestLog) newPDBRequestLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) {
	modelCtx := requestCtx.GetBizContext()
	adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
	trackLog := tracklog.NewAdEngineLog(tracklog.ActionTypeThirdRequest, requestCtx, user)
	trackLog.TimeStamp = strconv.FormatInt(modelCtx.Timestamp.Unix(), 10)
	trackLog.AdID = strconv.FormatInt(r.adxOrder.Extension.GetExtensionAdID(), 10)
	trackLog.CampaignID = strconv.FormatInt(r.adxOrder.Extension.GetExtensionCampaignID(), 10)
	trackLog.Priority = strconv.FormatInt(r.adxOrder.Priority, 10)
	trackLog.PartyID = strconv.FormatInt(r.adxDsp.ID, 10)
	trackLog.ZhiHuDealID = r.adxOrder.Extension.GetExtensionThirdDealID()
	if len(adxIt.Creatives) > 0 && adxIt.Creatives[0].ThirdCreativeID != nil {
		trackLog.ThirdCreativeID = typeconv.ToValue(adxIt.Creatives[0].ThirdCreativeID)
	}
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdEngine,
		LogStruct: trackLog,
	})
}
