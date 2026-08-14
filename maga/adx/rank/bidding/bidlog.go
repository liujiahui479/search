package bidding

import (
	"context"
	"slices"
	"strconv"
	"time"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/tracklog"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/bidlosscachedb"
)

const (
	bidStatusWin = 1

	bidLossCacheAbMapKey = "ad_algorithm_member:ve_huancun"
)

func (b *Bidding) writeBidLossCache(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {
	if b.BidLossCacheKV == nil || b.blcExpMinutes == nil || b.blcDspIDs == nil {
		return
	}
	if adxContext.AdxContext(requestCtx.GetBizContext().Pandora).IsPreview {
		return
	}
	expGroupID := requestCtx.GetCommonContext().AbMap()[bidLossCacheAbMapKey]
	ttlMinutes := (*b.blcExpMinutes)[expGroupID]
	if ttlMinutes <= 0 {
		return
	}
	key := b.buildCacheKey(requestCtx, user)
	if !key.IsValid() {
		return
	}

	var best *adxItem.Item
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.Priority != adxorder.PriorityForBidding {
			continue
		}
		if adxIt.BusinessUnit == assigner_engine_thrift.BusinessUnit_Content {
			continue
		}
		if adxIt.WinnerStatus == bidStatusWin {
			if adxIt.IsFromCache {
				b.BidLossCacheKV.AsyncDel(key)
			}
			continue
		}

		if adxIt.IsFromCache || adxIt.OriginalBid == nil || adxIt.AdxDsp == nil || adxIt.AdxOrder == nil {
			continue
		}
		if !slices.Contains(*b.blcDspIDs, adxIt.AdxDsp.ID) {
			continue
		}
		if best == nil || adxIt.GetBidPrice() > best.GetBidPrice() {
			best = adxIt
		}
	}

	if best == nil {
		return
	}
	best.LossNoticeURL = nil
	cached := &bidlosscachedb.CachedItem{
		Bid:      best.OriginalBid,
		BidPrice: best.GetBidPrice(),
		DspID:    best.AdxDsp.ID,
		OrderID:  best.AdxOrder.ID,
		ZoneID:   requestCtx.GetBizContext().ZoneID,
	}
	b.BidLossCacheKV.AsyncSetIfHigher(key, cached, time.Duration(ttlMinutes)*time.Minute)
}

func (b *Bidding) bidLog(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	var winPrice int64
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if adxIt.Priority != adxorder.PriorityForBidding {
			continue
		}
		if adxIt.BusinessUnit == assigner_engine_thrift.BusinessUnit_Content {
			continue
		}
		if adxIt.WinPrice > 0 {
			winPrice = adxIt.WinPrice
		}
		b.newBidLog(ctx, requestCtx, user, adxIt.WinnerStatus, winPrice, item)
		if adxIt.WinnerStatus != bidStatusWin && adxIt.GetLossNoticeURL() != "" {
			adxCtx.SafeDeliverInfo.AppendDeliverURL([]string{adxIt.GetLossNoticeURL()})
		}
	}
}

func (b *Bidding) buildCacheKey(reqCtx *model.FrameRequestContext, user *model.FrameUser) bidlosscachedb.CacheKey {
	return b.BidLossCacheKV.BuildCacheKey(reqCtx, user)
}

func (b *Bidding) newBidLog(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, bidStatus, winPrice int64, item *model.FrameItem) {
	reqCtx := requestCtx.GetBizContext()
	reqUser := user.GetBizUser()
	adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
	now := time.Now()
	trackLog := &tracklog.AdxLog{
		ActionType:  tracklog.ActionTypeBid,
		AdZoneID:    strconv.FormatInt(reqCtx.ZoneID, 10),
		PVID:        typeconv.ToValue(adxIt.PVID),
		RequestID:   requestCtx.GetCommonContext().RequestId(),
		TimeStamp:   strconv.FormatInt(reqCtx.Timestamp.Unix(), 10),
		PTDate:      now.In(time.FixedZone("CST", 8*60*60)).Format("2006-01-02"),
		LoginUserID: strconv.FormatInt(user.MemberId(), 10),
		UserTrackID: reqUser.UserTrackID,
		OS:          reqUser.DeviceInfo.OS,
		BidStatus:   strconv.FormatInt(bidStatus, 10),
		BidPrice:    strconv.FormatInt(adxIt.GetBidPrice(), 10),
		AdID:        strconv.FormatInt(adxIt.ID, 10),
		DspID:       strconv.FormatInt(adxIt.PartyID, 10),
		WinPrice:    strconv.FormatInt(winPrice, 10),
		DebugInfo:   "tower",
		APPType:     cast.ToString(reqCtx.AppType),
	}
	if adxIt.IsFromCache {
		trackLog.IsCache = "1"
	} else {
		trackLog.IsCache = "0"
	}
	if adxIt.Creatives[0].GetThirdCreativeID() != "" {
		trackLog.CreativeID = adxIt.Creatives[0].GetThirdCreativeID()
	}
	if adxIt.Creatives[0].GetCreativeID() > 0 {
		trackLog.CreativeID = strconv.FormatInt(adxIt.Creatives[0].GetCreativeID(), 10)
	}
	if adxIt.Creatives[0].GetThirdTemplateID() > 0 {
		trackLog.TemplateID = strconv.FormatInt(adxIt.Creatives[0].GetThirdTemplateID(), 10)
	}
	if adxIt.AdxOrder != nil {
		trackLog.DealID = strconv.FormatInt(adxIt.AdxOrder.DealID, 10)
	}
	adxContext.AdxContext(reqCtx.Pandora).SafeDeliverInfo.AppendKafkaLog(&adxContext.KafkaLog{
		Topic:     adxContext.TopicAdAssignerBid,
		LogStruct: trackLog,
	})
}
