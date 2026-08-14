package rta

import (
	"context"
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skucategorydb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/zonedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	jdrta2 "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/jdrta"
	tanxrta2 "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/tanxrta"
	ucrta2 "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/ucrta"
	weiborta2 "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/weiborta"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/ximarta"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/rta/zhihurta"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"github.com/chenyanchen/db"
)

type RtaLogic struct {
	*mapping.Paginator

	notBidCache        int64
	rtaProgrammaticAd  bool
	RtbKV              db.KV[int64, *rtadb.RTAInfo]     `inject:"rtaKV"`
	SkuCategoryMysqlKV db.KV[int64, []int64]            `inject:"skuCategoryMysqlKV"`
	SkuCategoryRedisKV db.KV[skucategorydb.Key, string] `inject:"skuCategoryRedisKV"`
	HTTPClient         *httpclient.Client               `inject:"httpClient"`
	ZoneKV             db.KV[int64, *zonedb.Zone]       `inject:"zoneKV"`
	weiboRTA           *weiborta2.WeiboRta
	zhihuRTA           *zhihurta.ZhihuRta
	ximaRTA            *ximarta.XimaRta
	ucRTA              *ucrta2.UCRta
}

func (p *RtaLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.notBidCache = 3600
	p.rtaProgrammaticAd = config["rtaProgrammaticAd"] == "1"
	p.Func = p.Prepare
	p.weiboRTA = weiborta2.NewWeiboRta(p.HTTPClient)
	p.zhihuRTA = zhihurta.NewZhihuRta(p.HTTPClient, p.ZoneKV)
	p.ximaRTA = ximarta.NewXimaRta(p.HTTPClient)
	p.ucRTA = ucrta2.NewUCRta(p.HTTPClient)
	return p, nil
}

func (p *RtaLogic) Prepare(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if !p.checkRequest(requestCtx) {
		return items, nil
	}

	rtaItems := items
	if requestCtx.GetBizContext().ZoneID == zone.AdZoneZhiMengFeed || requestCtx.GetBizContext().ZoneID == zone.AdZoneNuwa {
		channel := strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10)

		for _, di := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsPredeliver {
			cfg := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config[di.GetBizItem().UserID]
			if cfg == nil {
				continue
			}
			if cfg.Close5209 == 1 {
				continue
			}
			if cfg.AppList5209 != 1 && cfg.AppList5209 != 3 {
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
			rtaItems = append(rtaItems, di)
		}
	}

	tokenItems := p.getTokenItems(ctx, requestCtx, rtaItems)
	tokenItems = p.preProcess(requestCtx, tokenItems, len(rtaItems))

	tokenResults := p.rtaList(ctx, requestCtx, user, tokenItems)

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenItems = tokenItems
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenResults = tokenResults

	return items, nil
}

func (p *RtaLogic) checkRequest(requestCtx *model.FrameRequestContext) bool {

	if requestCtx.GetBizContext().Headers["x-ad.setting.cad"] == "1" && p.rtaProgrammaticAd {
		return false
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid && requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS {
		return false
	}

	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID == "" {
		return false
	}

	return plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType != plutusModel.DeviceIDTypeDefault
}

func (p *RtaLogic) getTokenItems(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) (ret map[string]*plutusContext.TokenItem) {
	notRtaCampaigns := make(map[int64]struct{}, len(items))
	ret = make(map[string]*plutusContext.TokenItem, len(items))

	for _, item := range items {
		advertiserID := plutusModel.GetUserID(ctx, item)
		campaignID := plutusModel.GetCampaignID(ctx, item)
		indexAd := plutusModel.GetIndexAd(ctx, item)

		if info, err := p.RtbKV.Get(ctx, advertiserID); err == nil && info != nil {
			tokenAd, ok := ret[info.Token]
			if !ok || tokenAd == nil {
				tokenAd = &plutusContext.TokenItem{
					Info:          info,
					UserCampaigns: make(map[int64]map[int64]*plutusContext.BidStrategy),
					Strategys:     make(map[int64]struct{}),
					DPAAds:        make([]*model.FrameItem, 0),
				}
				ret[info.Token] = tokenAd
			}

			campaigns, ok := tokenAd.UserCampaigns[advertiserID]
			if !ok || campaigns == nil {
				campaigns = make(map[int64]*plutusContext.BidStrategy)
				tokenAd.UserCampaigns[advertiserID] = campaigns
			}
			campaigns[campaignID] = nil

			if indexAd.GetTargetType() == creativedb.TargetTypeDPA && indexAd.StrategyID != nil {
				tokenAd.Strategys[indexAd.GetStrategyID()] = struct{}{}
				tokenAd.DPAAds = append(tokenAd.DPAAds, item)
			}
		} else {

			notRtaCampaigns[campaignID] = struct{}{}
		}
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NotRtaCampaigns = notRtaCampaigns

	return ret
}

func (p *RtaLogic) preProcess(requestCtx *model.FrameRequestContext, tokenItems map[string]*plutusContext.TokenItem, itemLen int) (ret map[string]*plutusContext.TokenItem) {
	ret = make(map[string]*plutusContext.TokenItem, len(tokenItems))
	notBidCampaigns := make(map[int64]struct{}, itemLen)

	for token, tokenItem := range tokenItems {
		if p.preProcessItem(requestCtx, tokenItem, notBidCampaigns) {
			ret[token] = tokenItem
		}
	}

	if len(notBidCampaigns) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NotBidCampaigns = notBidCampaigns
	}

	return ret
}

func (p *RtaLogic) preProcessItem(requestCtx *model.FrameRequestContext, tokenItem *plutusContext.TokenItem, notBidCampaigns map[int64]struct{}) bool {
	zoneID := requestCtx.GetBizContext().ZoneID

	if _, ok := tokenItem.Info.BlockZone[zoneID]; ok {
		return false
	}

	if _, ok := tokenItem.Info.BlockTime[int64(requestCtx.GetBizContext().Timestamp.Hour())]; ok {
		return false
	}

	if rtaFreq := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RTAFreq; rtaFreq != nil {

		notBidTime := rtaFreq.TokenNotBidTime(tokenItem.Info.Token)
		if notBidTime > 0 && notBidTime+p.notBidCache > requestCtx.GetBizContext().Timestamp.Unix() {
			for _, cmps := range tokenItem.UserCampaigns {
				for id := range cmps {
					notBidCampaigns[id] = struct{}{}
				}
			}
			return false
		}

		if tokenItem.Info.Frequency > 0 && tokenItem.Info.Frequency <= rtaFreq.HourTimes(tokenItem.Info.Token, requestCtx.GetBizContext().Timestamp.Format("2006010215")) {
			return false
		}
	}

	if rand.Intn(text.N100) >= tokenItem.Info.QPSRate {
		return false
	}

	return true
}

func (p *RtaLogic) rtaList(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItems map[string]*plutusContext.TokenItem,
) (tokenResults map[string]*plutusContext.RtaResult) {
	if len(tokenItems) == 0 {
		return nil
	}

	var wg sync.WaitGroup
	ch := make(chan *plutusContext.RtaResult, len(tokenItems))

	tokenResults = make(map[string]*plutusContext.RtaResult, len(tokenItems))
	for token, tokenItem := range tokenItems {
		wg.Add(1)
		go func(tmpToken string, tmpTokenItem *plutusContext.TokenItem) {
			defer wg.Done()
			ch <- p.rta(ctx, requestCtx, user, tmpToken, tmpTokenItem)
		}(token, tokenItem)
	}

	for i := 0; i < len(tokenItems); i++ {
		select {
		case tmp := <-ch:
			if tmp != nil {
				tokenResults[tmp.TokenItem.Info.Token] = tmp
			}
		case <-time.After(text.N200 * time.Millisecond):
		}
	}

	wg.Wait()
	return tokenResults
}

func (p *RtaLogic) rta(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, token string, tokenItem *plutusContext.TokenItem) *plutusContext.RtaResult {
	statsd.Increment(fmt.Sprintf(rtaRequestBucket, token))
	var tokenResult *plutusContext.RtaResult
	var err error
	now := time.Now()

	switch token {
	case tanxrta2.TanxToken:
		tokenResult, err = tanxrta2.NewTanxRta(p.HTTPClient).Do(ctx, requestCtx, tokenItem)
	case jdrta2.JDRtaToken:
		tokenResult, err = jdrta2.NewJdRta(p.HTTPClient, p.SkuCategoryRedisKV, p.SkuCategoryMysqlKV).Do(ctx, requestCtx, tokenItem)
	case weiborta2.WeiboRtaTK:
		tokenResult, err = p.weiboRTA.Do(ctx, requestCtx, user, tokenItem)
	case ximarta.XimaRtaTK:
		tokenResult, err = p.ximaRTA.Do(ctx, requestCtx, user, tokenItem)
	case ucrta2.UCRtaToken:
		tokenResult, err = p.ucRTA.Do(ctx, requestCtx, user, tokenItem)
	default:
		tokenResult, err = p.zhihuRTA.Do(ctx, requestCtx, user, tokenItem)
	}
	statsd.Timing(fmt.Sprintf("plutus-adserver-service.rta_platform.%s.%d.time", token, requestCtx.GetBizContext().PlatformType), time.Since(now))
	if err == nil && tokenResult != nil {
		statsd.Timing(fmt.Sprintf(rtaTimeBucket, token), time.Since(now))
		statsd.Increment(fmt.Sprintf(rtaResponseBucket, token, tokenResult.Code))
		return tokenResult
	}

	b, _ := json.Marshal(tokenItem)
	log.Errorf(ctx, "rtaList token %s tokenItem: %s error: %v", token, string(b), err)
	return nil
}
