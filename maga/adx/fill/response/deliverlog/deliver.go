package deliverlog

import (
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/spf13/cast"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type DeliverLog struct {
}

func NewDeliverLog() *DeliverLog {
	return &DeliverLog{}
}

func (d *DeliverLog) DeliverLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {
	if requestCtx.GetBizContext().Prefetch {
		return
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		var dspName string
		if pandoraItem.AdxDsp != nil {
			dspName = pandoraItem.AdxDsp.Name
		}
		d.incrementDeliver(pandoraItem.PartyID, zoneID, pandoraItem.IsBottom, dspName)
		if pandoraItem.PartyID == adxItem.PartyIDZplus && !adxModel.IsZplusPcZone(zoneID) {
			continue
		}
		switch pandoraItem.SaleType {
		case adxorder.SaleTypePDB:
			d.adEngineDeliverLog(requestCtx, user, pandoraItem)
			continue
		case adxorder.SaleTypeRTB, adxorder.SaleTypePD:
			d.adxDeliverLog(requestCtx, user, pandoraItem)
			continue
		}
		d.adEngineDeliverLog(requestCtx, user, pandoraItem)
	}
}

func (d *DeliverLog) incrementDeliver(partyID, zoneID int64, isBottom bool, dspName string) {
	var bucket string
	switch partyID {
	case adxItem.PartyIDZplus:
		bucket = adxModel.BucketZPlus
	case adxItem.PartyIDPlutus:
		bucket = adxModel.BucketPlutus
		if isBottom {
			bucket = adxModel.BucketPlutusBottom
		}
	case adxItem.PartyIDGlory:
		bucket = adxModel.BucketGlory
		if isBottom {
			bucket = adxModel.BucketGloryBottom
		}
	default:
		bucket = dspName
	}
	statsd.Increment(fmt.Sprintf(adxModel.DeliverMetricsBucket, bucket, zoneID))

}

func (d *DeliverLog) adEngineDeliverLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, pandoraItem *adxItem.Item) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if !adxCtx.IsBiddingZone && len(pandoraItem.HTTPDeliverXTracks) > 0 {
		adxCtx.SafeDeliverInfo.AppendDeliverURL(pandoraItem.HTTPDeliverXTracks)
	}

	if len(pandoraItem.HTTPDeliverTracks) > 0 {
		adxCtx.SafeDeliverInfo.AppendDeliverURL(pandoraItem.HTTPDeliverTracks)
		return
	}

	if pandoraItem.PartyID == adxItem.PartyIDZplus {
		return
	}
	pdbLog := tracklog.NewAdEngineLog(tracklog.ActionTypeDeliver, requestCtx, user)
	pdbLog.AdID = strconv.FormatInt(pandoraItem.ID, 10)
	pdbLog.CampaignID = strconv.FormatInt(pandoraItem.CampaignID, 10)
	pdbLog.PartyID = strconv.FormatInt(pandoraItem.PartyID, 10)
	if pandoraItem.DeliverID != nil {
		pdbLog.SessionID = typeconv.ToValue(pandoraItem.DeliverID)
	}
	if pandoraItem.PVID != nil {
		pdbLog.PVID = typeconv.ToValue(pandoraItem.PVID)
		pdbLog.RequestID = typeconv.ToValue(pandoraItem.PVID)
	}
	pdbLog.Priority = strconv.FormatInt(pandoraItem.Priority, 10)
	if pandoraItem.AdxOrder != nil {
		pdbLog.AdID = strconv.FormatInt(pandoraItem.AdxOrder.Extension.GetExtensionAdID(), 10)
		pdbLog.CampaignID = strconv.FormatInt(pandoraItem.AdxOrder.Extension.GetExtensionCampaignID(), 10)
		pdbLog.Priority = strconv.FormatInt(pandoraItem.AdxOrder.Priority, 10)
		pdbLog.PartyID = strconv.FormatInt(pandoraItem.AdxOrder.DspID, 10)
		pdbLog.ZhiHuDealID = strconv.FormatInt(pandoraItem.AdxOrder.DealID, 10)
	}
	if pandoraItem.IsBottom {
		pdbLog.Bottom = "1"
	}
	creative := pandoraItem.Creatives[0]
	pdbLog.CreativeID = creative.GetThirdCreativeID()
	if pandoraItem.SaleType != adxorder.SaleTypePDB {
		pdbLog.TargetURL = creative.LandingURL
		pdbLog.TimestampMS = strconv.FormatInt(time.Now().UnixMilli(), 10)
		if creative.GetCreativeID() > 0 {
			pdbLog.CreativeID = strconv.FormatInt(creative.GetCreativeID(), 10)
		}
		if creative.Image != nil {
			pdbLog.ImageURL = typeconv.ToValue(creative.Image)
		}
		if creative.Brand != nil {
			pdbLog.BrandName = creative.Brand.Name
		}
		pdbLog.OcpxGoal = strconv.FormatInt(pandoraItem.NewAd.GetOcpxGoal(), 10)
		if pandoraItem.TrafficSource != nil {
			pdbLog.TrafficSource = strconv.FormatInt(typeconv.ToValue(pandoraItem.TrafficSource), 10)
		}
	}
	adxCtx.SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdEngine,
		LogStruct: pdbLog,
	})
}

func (d *DeliverLog) adxDeliverLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, pandoraItem *adxItem.Item) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if !adxCtx.IsBiddingZone && len(pandoraItem.HTTPDeliverXTracks) > 0 {
		adxCtx.SafeDeliverInfo.AppendDeliverURL(pandoraItem.HTTPDeliverXTracks)
	}
	adxLog := tracklog.NewAdxLog(tracklog.ActionTypeDeliver, requestCtx, user)
	if pandoraItem.IsFromCache {
		adxLog.IsCache = "1"
	} else {
		adxLog.IsCache = "0"
	}
	adxLog.AdType = "display"
	adxLog.CreativeID = "1"
	adxLog.IndustryID = pandoraItem.Creatives[0].GetThirdIndustryID()
	adxLog.TemplateID = strconv.FormatInt(pandoraItem.Creatives[0].GetThirdTemplateID(), 10)
	if pandoraItem.AdxOrder != nil {
		adxLog.Priority = strconv.FormatInt(pandoraItem.AdxOrder.Priority, 10)
		adxLog.DealID = strconv.FormatInt(pandoraItem.AdxOrder.DealID, 10)
		adxLog.DspID = strconv.FormatInt(pandoraItem.AdxDsp.ID, 10)
		adxLog.AdID = strconv.FormatInt(pandoraItem.AdxOrder.Extension.GetExtensionAdID(), 10)
		adxLog.AdSource = strconv.FormatInt(pandoraItem.AdxDsp.System, 10)
		adxLog.ADCreativeID = strconv.FormatInt(pandoraItem.AdxOrder.Extension.GetCreativeID(), 10)
		adxLog.ThirdPosID = pandoraItem.AdxOrder.GetThirdZID()
	}
	adxLog.Cost = strconv.FormatInt(pandoraItem.GetBidPrice(), 10)
	adxLog.BidPrice = strconv.FormatInt(pandoraItem.GetBidPrice(), 10)
	if pandoraItem.WinPrice > 0 {
		adxLog.Cost = strconv.FormatInt(pandoraItem.WinPrice, 10)
	}
	if pandoraItem.Creatives[0].GetThirdCreativeID() != "" {
		adxLog.CreativeID = pandoraItem.Creatives[0].GetThirdCreativeID()
	}
	if len(pandoraItem.Creatives) > 0 && pandoraItem.Creatives[0].GetPackageName() != "" {
		adxLog.APPPackageName = pandoraItem.Creatives[0].GetPackageName()
	}
	adxLog.AnimateStyle = cast.ToString(pandoraItem.Creatives[0].AnimateStyleType)
	if pandoraItem.IsBottom {
		adxLog.Bottom = "1"
	}
	adxCtx.SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdAdxLog,
		LogStruct: adxLog,
	})
}
