package rta

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/zhihurta"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	mobileToken  = "b8875d144810354d"
	mobileBidURL = "https://wutongzhitou.bigdata.10086.cn/rtaservice/zhihu?code=U2FsdGVkX18h7JK2s9F5g7H1k8L3p0Q4j6D7m2Z9x5B"
)

// @TYPE: mapping
type MobileModel struct {
	TokenKV    *tokendb.MysqlKV   `inject:"tokenKV"`
	HTTPClient *httpclient.Client `inject:"httpClient"`

	zhihuRTA *zhihurta.ZhihuRta
}

func (m *MobileModel) Load(ctx context.Context, name string, config map[string]string) error {
	m.zhihuRTA = zhihurta.NewZhihuRta(m.HTTPClient, nil)
	return nil
}

func (m *MobileModel) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if !plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Valid {
		return nil
	}

	if !m.checkRequest(requestCtx, user) {
		return nil
	}

	rtaItems := m.getRTAItems(requestCtx, items)
	tokenItems := m.getTokenItems(rtaItems)
	if tokenItems == nil {
		return nil
	}

	tokenItems.Info = &rtadb.RTAInfo{
		Token:  mobileToken,
		BidURL: mobileBidURL,
	}

	statsd.Increment(fmt.Sprintf(rtaRequestBucket, mobileToken))
	now := time.Now()
	result, err := m.zhihuRTA.Do(ctx, requestCtx, user, tokenItems)
	statsd.Timing(fmt.Sprintf(rtaTimeBucket, mobileToken), time.Since(now))
	if err != nil {
		log.Errorf(ctx, "mobile model rta do error: %s", err.Error())
		return nil
	}

	if result == nil {
		log.Errorf(ctx, "mobile model rta do result is nil")
		return nil
	}
	statsd.Increment(fmt.Sprintf(rtaResponseBucket, mobileToken, result.Code))

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Items = tokenItems
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Result = result
	return nil
}

func (m *MobileModel) getTokenItems(items []*model.FrameItem) *plutusContext.TokenItem {
	mobileUser := m.TokenKV.MobileRTA()
	ret := &plutusContext.TokenItem{
		UserCampaigns: make(map[int64]map[int64]*plutusContext.BidStrategy, len(mobileUser)),
	}

	for _, item := range items {
		if !slices.Contains(mobileUser, item.GetBizItem().UserID) {
			continue
		}
		campaigns, ok := ret.UserCampaigns[item.GetBizItem().UserID]
		if !ok {
			campaigns = make(map[int64]*plutusContext.BidStrategy)
			ret.UserCampaigns[item.GetBizItem().UserID] = campaigns
		}
		campaigns[item.GetBizItem().CampaignID] = nil
	}
	if len(ret.UserCampaigns) == 0 {
		return nil
	}
	return ret
}

func (m *MobileModel) getRTAItems(requestCtx *model.FrameRequestContext, items []*model.FrameItem) []*model.FrameItem {
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneID != zone.AdZoneZhiMengFeed && zoneID != zone.AdZoneNuwa {
		return items
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	channel := strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10)

	for _, di := range pandoraCtx.Deliver.ItemsPredeliver {
		cfg := plutusItem.PlutusItem(di.GetBizItem().Pandora).Deliver.UserDeliverConf
		if cfg == nil {
			continue
		}
		if cfg.Close5209 == 1 {
			continue
		}

		if len(cfg.ChannelPackage) > 0 {
			packages, ok := cfg.ChannelPackage[channel]

			if !ok {
				continue
			}

			if len(packages) > 0 && !slices.Contains(packages, requestCtx.GetBizContext().BundleID) {
				continue
			}
		}
		items = append(items, di)
	}
	return items
}

func (m *MobileModel) checkRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser) bool {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID == "" {
		return false
	}

	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType == plutusModel.DeviceIDTypeDefault {
		return false
	}

	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		return false
	}
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid:
		return deviceInfo.OAID != "" || deviceInfo.IMEI != ""
	case modelContext.PlatformTypeIOS:
		return deviceInfo.IDFA != "" || len(deviceInfo.CAIDs) > 0
	default:
		return false
	}
}
