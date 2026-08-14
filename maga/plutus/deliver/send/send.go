package send

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"github.com/spf13/cast"
)

type Send struct {
	*model.FrameMappingLogic

	Ray   *tokendb.MysqlKV `inject:"tokenKV"`
	Kafka kafka.Producer   `inject:"kafkaProducer"`
	Redis redis.Client     `inject:"redis"`
}

func (sd *Send) InitLogic(name string, config map[string]string) (any, error) {
	sd.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	sd.MappingFunc = sd.mapping
	return sd, nil
}

func (sd *Send) mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}

	msg := sd.constructMsg(ctx, requestCtx, user, items)
	if msg == nil || len(msg.CreativeMsg) == 0 {
		return nil
	}

	sd.writeUUIDClick(requestCtx.GetBizContext().Timestamp, msg)
	sd.sendMsg(msg)
	sd.userDeliverGF(ctx, items, requestCtx.GetBizContext().ZoneID)
	return nil
}

func (sd *Send) sendMsg(msg *Message) {
	bytes, e := json.Marshal(msg)
	if e != nil {
		log.Errorf(context.Background(), "deliver: marshal msg error [%s]", e.Error())
		return
	}

	if plutusModel.InDebugContainer() {
		log.Warnf(context.Background(), "deliver: send msg [%s]", string(bytes))
		return
	}

	if e := sd.Kafka.AsyncSend(context.Background(), &kafka.ProducerMessage{Value: bytes}); e != nil {
		log.Errorf(context.Background(), "deliver: send msg error [%s]", e.Error())
		return
	}
}

func (sd *Send) userDeliverGF(_ context.Context, items []*model.FrameItem, zoneID int64) {
	for _, item := range items {
		sd.deliverUserAttribute(zoneID, item.GetBizItem().UserID)
	}
}

func (sd *Send) deliverUserAttribute(zone, id int64) {
	statsd.Increment(fmt.Sprintf("plutus-adserver.deliver.user_attribute.zone.%d.user.%d.count", zone, id))
}

func (sd *Send) constructMsg(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) *Message {
	return &Message{
		RequestMsg:  sd.constructRequestMsg(ctx, requestCtx, user),
		CreativeMsg: sd.constructCreativeMessages(ctx, requestCtx, items),
	}
}

func (sd *Send) constructCreativeMessages(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) []*CreativeMessage {
	msgs := make([]*CreativeMessage, 0, len(items))
	for _, item := range items {
		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.IMPCount == 0 {
			continue
		}
		msgs = append(msgs, sd.constructCreativeMessage(ctx, requestCtx, item))
	}
	return msgs
}

func (sd *Send) constructRequestMsg(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *RequestMessage {
	caid1, caid2 := modelUser.CaidsString(user.GetBizUser().DeviceInfo.CAIDs)
	return &RequestMessage{
		RequestUID:     requestCtx.GetBizContext().PVID,
		ClientID:       user.ClientId(),
		UserTrackID:    plutusUser.PlutusUser(user.GetBizUser().Pandora).UserTrackID,
		AdZoneID:       sd.constructAdZoneID(requestCtx),
		ClientVersion:  requestCtx.GetBizContext().ClientVersion,
		ScreenHeight:   user.GetBizUser().DeviceInfo.ScreenHeight,
		ScreenWidth:    user.GetBizUser().DeviceInfo.ScreenWidth,
		DeviceType:     requestCtx.GetBizContext().Headers["devicetype"],
		Manufacturer:   requestCtx.GetBizContext().Headers["brand"],
		OperatorType:   requestCtx.GetBizContext().Headers["operatortype"],
		ClientCode:     requestCtx.GetBizContext().Headers["versioncode"],
		UA:             requestCtx.GetBizContext().UserAgent,
		OS:             strconv.FormatInt(requestCtx.GetBizContext().PlatformType, 10),
		IMEI:           user.GetBizUser().DeviceInfo.IMEI,
		AndroidID:      user.GetBizUser().DeviceInfo.AndroidID,
		IDFA:           user.GetBizUser().DeviceInfo.IDFA,
		IP:             requestCtx.GetBizContext().UserIP,
		IPV4:           requestCtx.GetBizContext().UserIPV4,
		Model:          requestCtx.GetBizContext().Headers["model"],
		OSVersion:      requestCtx.GetBizContext().Headers["release"],
		Network:        strconv.FormatInt(user.GetBizUser().DeviceInfo.Network, 10),
		OAID:           user.GetBizUser().DeviceInfo.OAID,
		MemberID:       strconv.FormatInt(user.MemberId(), 10),
		CAID:           caid1,
		CAID2:          caid2,
		Gender:         strconv.FormatInt(int64(user.GetBizUser().Gender), 10),
		Age:            strconv.FormatInt(user.GetBizUser().Age, 10),
		ZaRequestID:    requestCtx.GetBizContext().Headers["upstream_request_id"],
		RequestTime:    strconv.FormatInt(requestCtx.GetBizContext().Timestamp.Unix(), 10),
		SourceZoneID:   sd.constructSourceZoneID(requestCtx),
		ChannelID:      strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10),
		PosID:          requestCtx.GetBizContext().Headers["zone_id"],
		DebugInfo:      sd.constructDebugInfo(requestCtx),
		OAIDMD5:        user.GetBizUser().DeviceInfo.OAIDMd5,
		IDFAMD5:        user.GetBizUser().DeviceInfo.IDFAMd5,
		APPType:        cast.ToString(requestCtx.GetBizContext().AppType),
		OneID:          cast.ToString(plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID),
		BundleID:       requestCtx.GetBizContext().BundleID,
		ZmSessionID:    plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZmSessionID,
		InstallPackage: user.GetBizUser().InstalledAPPList,
	}
}

func (sd *Send) constructCreativeMessage(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) *CreativeMessage {
	return &CreativeMessage{
		CreativeID:          item.GetBizItem().CreativeID,
		AdID:                item.GetBizItem().AdID,
		CampaignID:          item.GetBizItem().CampaignID,
		UserID:              item.GetBizItem().UserID,
		BidType:             item.GetBizItem().BidType,
		Price:               plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverPrice,
		AdParentID:          plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetAdParentID(),
		ProductUID:          plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUID(),
		ProductUUID:         plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID(),
		IndustryID:          plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetIndustryID(),
		OcpxGoal:            plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetOcpcGoal(),
		OcpcStatus:          item.GetBizItem().OcpcStatus,
		ConversionPrice:     int64(plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetConversionPrice()),
		Click:               sd.constructClick(item),
		TemplateID:          plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative.GetTemplateID(),
		Bid:                 item.GetBizItem().BidPrice,
		AdRelevance:         plutusItem.PlutusItem(item.GetBizItem().Pandora).Ctr,
		IsCost:              0,
		ImpCount:            int64(plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.IMPCount),
		RankCTR:             plutusItem.PlutusItem(item.GetBizItem().Pandora).Ctr,
		RankCVR:             plutusItem.PlutusItem(item.GetBizItem().Pandora).RankCVR,
		RankECPM:            plutusItem.PlutusItem(item.GetBizItem().Pandora).DeliverEcpmScore,
		RankBidPrice:        sd.constructRankBidPrice(ctx, item),
		RankConvRate:        plutusItem.PlutusItem(item.GetBizItem().Pandora).RankConvRate,
		ModelCTR:            plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCTR,
		ModelCVR:            plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelCVR,
		ModelConvRate:       plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelConvRate,
		ProductName:         plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductName(),
		DeepConversionPrice: plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetDeepConversionPrice(),
		PackageName:         plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType),
	}
}

func (sd *Send) constructRankBidPrice(_ context.Context, item *model.FrameItem) float64 {
	var bid float64
	switch item.GetBizItem().BidType {
	case plutusModel.BidTypeOCPC:
		bid = plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateBid
	case plutusModel.BidTypeOCPM:
		bid = plutusItem.PlutusItem(item.GetBizItem().Pandora).EstimateCpmBid
	}
	return bid
}

func (sd *Send) constructAdZoneID(requestCtx *model.FrameRequestContext) string {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneMAU {
		return strconv.FormatInt(modelZone.AdZoneMAU, 10)
	}
	return strconv.FormatInt(modelZone.AdZoneAttribution, 10)
}

func (sd *Send) constructSourceZoneID(requestCtx *model.FrameRequestContext) string {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed:
		return strconv.FormatInt(modelZone.AdZoneNuwa, 10)
	}
	return strconv.FormatInt(requestCtx.GetBizContext().ZoneID, 10)
}

func (sd *Send) constructClick(item *model.FrameItem) int64 {
	if item.GetBizItem().BidType != plutusModel.BidTypeCPM && item.GetBizItem().BidType != plutusModel.BidTypeOCPM {
		return 0
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.NoClick {
		return 0
	}
	if len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.S2SImpTracks) > 0 &&
		plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.CurrenCTR > plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.TargetCTR {
		return 0
	}
	return 1
}

func (sd *Send) constructDebugInfo(requestCtx *model.FrameRequestContext) string {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneNuwa:
		return "5209"
	default:
		return "tower"
	}
}
