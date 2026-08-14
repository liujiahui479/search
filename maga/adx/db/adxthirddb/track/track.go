package track

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/xor"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

var videoEvents = []string{
	third.VideoAutoPlay,
	third.VideoClickPlay,
	third.VideoPause,
	third.VideoReplay,
	third.VideoPlay25,
	third.VideoPlay50,
	third.VideoPlay75,
	third.VideoPlay100,
}

type Track struct {
	pdbThird       *adxItem.PDBThird
	adxDsp         *adxdsp.AdxDsp
	adxOrder       *adxorder.AdxOrder
	adxThirdAdZone *adxthirdadzone.AdxThirdAdZone
}

func NewTrack(thirdInfo *third.ThirdInfo) *Track {
	return &Track{
		adxDsp:         thirdInfo.AdxDsp,
		adxOrder:       thirdInfo.AdxOrder,
		pdbThird:       thirdInfo.PDBThird,
		adxThirdAdZone: thirdInfo.AdxThirdAdZone,
	}
}

func (t *Track) FillTracks(requestCtx *model.FrameRequestContext, user *model.FrameUser, frameItem *model.FrameItem) {
	item := adxItem.AdxItem(frameItem.GetBizItem().Pandora)
	if len(item.Creatives) == 0 || item.Creatives[0] == nil {
		return
	}
	creative := item.Creatives[0]
	if t.adxOrder.GetSaleType() == adxorder.SaleTypePDB {
		item.HTTPDeliverTracks = t.addTrack(t.constructPDBLog(requestCtx, user, item, tracklog.ActionTypeDeliver), item.HTTPDeliverTracks)
	} else {
		item.HTTPDeliverXTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeDeliverX), item.HTTPDeliverXTracks)
	}
	item.CloseTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeClose), item.CloseTracks)
	item.ImpressionTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeImpression), item.ImpressionTracks)
	item.ViewTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeView), item.ViewTracks)
	item.ClickTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeClick), item.ClickTracks)
	item.DebugTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeDebug), item.DebugTracks)
	item.ConversionTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeConversion), item.ConversionTracks)
	if revertCloseTrack := t.constructLog(requestCtx, user, item, tracklog.ActionTypeRevertClose); revertCloseTrack != "" {
		item.RevertCloseTrack = typeconv.ToPointer(revertCloseTrack)
	}
	if creative.VideoData != nil {
		item.VideoTracks = t.addTrack(t.constructLog(requestCtx, user, item, tracklog.ActionTypeVideoPlay), item.VideoTracks)
	}
	if t.isTTDImp() {
		item.ImpressionTracks = append(item.ImpressionTracks, item.ViewTracks...)
		item.ViewTracks = []string{}
	}
	if creative.VideoID != nil && len(item.ExtraConversionTracks) > 0 {
		videoTrack := t.constructLog(requestCtx, user, item, tracklog.ActionTypeVideoPlay)
		for _, key := range videoEvents {
			if len(item.ExtraConversionTracks[key]) == 0 {
				continue
			}
			item.ExtraConversionTracks[key] = append(item.ExtraConversionTracks[key], t.addVideoEventType(videoTrack, key))
		}
	}
}

func (t *Track) addVideoEventType(track string, eventType string) string {
	if eventType == "" {
		return track
	}
	param := fmt.Sprintf("&ev=%s", eventType)
	result := track + url.QueryEscape(param)
	return result
}

func (t *Track) addTrack(track string, tracks []string) []string {
	if track == "" {
		return tracks
	}
	if len(tracks) == 0 {
		return []string{track}
	}
	return append(tracks, track)
}

func (t *Track) isTTDImp() bool {
	if t.adxOrder.GetSaleType() != adxorder.SaleTypePD && t.adxOrder.GetSaleType() != adxorder.SaleTypePDB {
		return false
	}
	return t.adxDsp.IsTTDDSP()
}

func (t *Track) constructLog(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *adxItem.Item, actionType string) string {
	if len(item.Creatives) == 0 {
		return ""
	}
	if t.adxOrder.GetSaleType() == adxorder.SaleTypePDB {
		return t.constructPDBLog(requestCtx, user, item, actionType)
	}
	reqCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	log := &tracklog.AdxLog{
		ActionType:      actionType,
		ClientVersion:   reqCtx.ClientVersion,
		TimeStamp:       strconv.FormatInt(reqCtx.Timestamp.Unix(), 10),
		SessionID:       requestCtx.GetCommonContext().RequestId(),
		LoginUserID:     strconv.FormatInt(user.MemberId(), 10),
		AdZoneID:        strconv.FormatInt(requestCtx.GetBizContext().ZoneID, 10),
		UserTrackID:     user.GetBizUser().UserTrackID,
		ThirdCreativeID: "",
		Platform:        user.GetBizUser().DeviceInfo.OS,
		AppZa:           base64.URLEncoding.EncodeToString(byteconv.StringToBytes(requestCtx.GetBizContext().AppZa)),
		AdID:            strconv.FormatInt(t.adxOrder.Extension.GetExtensionAdID(), 10),
		CreativeID:      strconv.FormatInt(t.adxOrder.Extension.GetCreativeID(), 10),
		SDK:             "0",
		FlowType:        adxCtx.FlowType,
		Prefetch:        "0",
		ThirdSimilarID:  item.GetThirdSimilarID(),
		DebugInfo:       "tower",
		APPType:         cast.ToString(reqCtx.AppType),
		AnimateStyle:    cast.ToString(item.Creatives[0].AnimateStyleType),
	}
	if reqCtx.Prefetch {
		log.Prefetch = "1"
	}
	if tii := item.Creatives[0].ThirdIndustryID; tii != nil {
		log.IndustryID = *tii
	}
	if item.BidPrice != nil {
		log.Cost = strconv.FormatInt(*item.BidPrice, 10)
		log.BidPrice = strconv.FormatInt(*item.BidPrice, 10)
	}
	if t.adxDsp != nil {
		log.DspID = strconv.FormatInt(t.adxDsp.ID, 10)
		log.AdSource = strconv.FormatInt(t.adxDsp.System, 10)
	}
	if t.adxOrder != nil {
		log.DealID = strconv.FormatInt(t.adxOrder.DealID, 10)
		if adID := t.adxOrder.Extension.GetExtensionAdID(); adID > 0 {
			log.AdID = strconv.FormatInt(adID, 10)
		}
		if creativeID := t.adxOrder.Extension.GetCreativeID(); creativeID > 0 {
			log.CreativeID = strconv.FormatInt(creativeID, 10)
		}
		if t.adxOrder.GetSaleType() == adxorder.SaleTypeRTB {
			log.WinPrice = adxItem.MacroInnerWinPriceURL
		}
	}
	if tci := item.Creatives[0].ThirdCreativeID; tci != nil {
		log.ThirdCreativeID = *tci
	}

	if tti := item.Creatives[0].ThirdTemplateID; tti != nil {
		log.TemplateID = strconv.FormatInt(*tti, 10)
	}

	baseURL := tracklog.TrackURLAdx
	if actionType == tracklog.ActionTypeDeliverX {
		baseURL = tracklog.TrackURLAdxDeliverX
	}
	if modelZone.IsRewardZone(reqCtx.ZoneID) {
		log.RewardCampaignID = reqCtx.Headers["reward_campaign_id"]
		log.RewardProductName = item.Creatives[0].GetAPPName()
		log.RewardCount = cast.ToString(item.RewardCount)
	}
	return t.packageTrackEncrypt(log, baseURL)
}

func (t *Track) constructPDBLog(reqContext *model.FrameRequestContext, user *model.FrameUser, item *adxItem.Item, actionType string) string {
	reqCtx := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	log := &tracklog.AdEngineTrackLog{
		ActionType:      actionType,
		SessionID:       reqContext.GetCommonContext().RequestId(),
		AdZoneID:        strconv.FormatInt(reqCtx.ZoneID, 10),
		AdID:            strconv.FormatInt(t.adxOrder.Extension.GetExtensionAdID(), 10),
		CampaignID:      strconv.FormatInt(t.adxOrder.Extension.GetExtensionCampaignID(), 10),
		DspID:           strconv.FormatInt(t.adxDsp.ID, 10),
		CreativeID:      "",
		ThirdCreativeID: "",
		ZhiHuDealID:     "",
		AdUserID:        strconv.FormatInt(t.adxOrder.Extension.GetExtensionAdvertiserID(), 10),
		LoginUserID:     strconv.FormatInt(user.MemberId(), 10),
		TimeStamp:       strconv.FormatInt(reqCtx.Timestamp.Unix(), 10),
		UserTrackID:     user.GetBizUser().UserTrackID,
		Platform:        user.GetBizUser().DeviceInfo.OS,
		AppZa:           base64.URLEncoding.EncodeToString(byteconv.StringToBytes(reqCtx.AppZa)),
		AdCtr:           "",
		ClientVersion:   reqCtx.ClientVersion,
		Strategy:        "",
		Location:        reqCtx.Location,
		DebugInfo:       "tower",
		Sugar:           reqCtx.Sugar,
		Network:         modelContext.GetNetworkStr(user.GetBizUser().DeviceInfo.Network),
		UserIP:          reqCtx.UserIP,
		UserIPV4:        reqCtx.UserIPV4,
		BrandID:         strconv.FormatInt(t.pdbThird.BrandID, 10),
		FlowType:        adxCtx.FlowType,
		APPType:         cast.ToString(reqCtx.AppType),
	}
	if item.Creatives[0].ThirdCreativeID != nil {
		log.ThirdCreativeID = typeconv.ToValue(item.Creatives[0].ThirdCreativeID)
	}
	if item.Creatives[0].ZhihuDealID != nil {
		log.ZhiHuDealID = strconv.FormatInt(typeconv.ToValue(item.Creatives[0].ZhihuDealID), 10)
	}
	if t.pdbThird != nil {
		log.CostType = strconv.FormatInt(t.pdbThird.CostType, 10)
		log.BrandID = strconv.FormatInt(t.pdbThird.BrandID, 10)
	}
	baseURL := tracklog.TrackURLGlory
	if actionType == tracklog.ActionTypeDeliver {
		baseURL = tracklog.TrackURLPDBDeliver
	}
	return t.packageTrackEncrypt(log, baseURL)
}

func (t *Track) packageTrackEncrypt(dl any, host string) (oTrack string) {
	var encrypt, tk bytes.Buffer
	v := reflect.ValueOf(dl).Elem()
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		if v.Field(i).String() == "" {
			continue
		}
		tags := strings.Split(field.Tag.Get("short"), ",")
		lt := len(tags)
		switch {
		case len(tags) == 0 || (len(tags) > 0 && tags[0] == ""):
			continue
		case lt > 1 && tags[1] == "encrypt":
			encrypt.WriteString(tags[0])
			encrypt.WriteByte('=')
			encrypt.WriteString(v.Field(i).String())
			encrypt.WriteByte('&')
		default:
			tk.WriteString(tags[0])
			tk.WriteByte('=')
			tk.WriteString(v.Field(i).String())
			tk.WriteByte('&')
		}
	}
	if encrypt.Len() > 0 {
		if en, err := xor.XorEncrypt(encrypt.Bytes()[0 : encrypt.Len()-1]); err == nil {
			tk.WriteString("ed=")
			tk.WriteString(base64.URLEncoding.EncodeToString(en))
			return host + tk.String()
		}
	}
	return ""
}
