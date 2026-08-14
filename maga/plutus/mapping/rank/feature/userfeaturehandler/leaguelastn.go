package userfeaturehandler

import (
	"context"
	"errors"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	feature "git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	featureUser "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

const (
	windowTime1D = 86400
	windowTime7D = 86400 * 7
)

func (h *UserFeatureHandler) getLastNFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, userFeature *feature.UserInfo) *featureUser.EffectLeagueUser {
	if user == nil {
		return nil
	}
	bizUser := user.GetBizUser()
	if bizUser == nil || bizUser.Pandora == nil {
		return nil
	}
	if userFeature == nil {
		return nil
	}
	lastNFeature, err := h.handleLastNFeature(ctx, requestCtx, user, userFeature)
	if err != nil {
		return nil
	}
	if lastNFeature == nil {
		return nil
	}
	now := requestCtx.GetBizContext().Timestamp.Unix()

	viewScan := derefBehaviorScan(lastNFeature.View)
	clickScan := derefBehaviorScan(lastNFeature.Click)
	arouseScan := derefBehaviorScan(lastNFeature.Arouse)
	convScan := derefBehaviorScan(lastNFeature.Conv)

	return &featureUser.EffectLeagueUser{
		TotalRequest:              lastNFeature.TotalRequest,
		RequestBundleCount:        lastNFeature.RequestBundleCount,
		TotalDelivery:             lastNFeature.TotalDelivery,
		DeliveryBundleCount:       lastNFeature.DeliveryBundleCount,
		TotalActualDelivery:       lastNFeature.TotalActualDelivery,
		ActualDeliveryBundleCount: lastNFeature.ActualDeliveryBundleCount,
		RequestBundles:            lastNFeature.RequestBundles,
		DeliveryBundles:           lastNFeature.DeliveryBundles,
		ActualDeliveryBundles:     lastNFeature.ActualDeliveryBundles,

		LastViewTimeStamp:       h.getDecayTimeStamp(now, viewScan.LastTimeStamp),
		LastClickTimeStamp:      h.getDecayTimeStamp(now, clickScan.LastTimeStamp),
		LastArouseTimeStamp:     h.getDecayTimeStamp(now, arouseScan.LastTimeStamp),
		LastConversionTimeStamp: h.getDecayTimeStamp(now, convScan.LastTimeStamp),

		LastNByCreative: &featureUser.EffectLeagueLastNInt64{

			ViewLast_1DList:        viewScan.Creative1D.ListInt64,
			ViewLast_1DCnt:         viewScan.Creative1D.Cnt,
			ViewLast_7DList:        viewScan.Creative7D.ListInt64,
			ViewLast_7DCnt:         viewScan.Creative7D.Cnt,
			ViewNoClickLast_1DList: viewScan.NotDoCreative1D.ListInt64,
			ViewNoClickLast_1DCnt:  viewScan.NotDoCreative1D.Cnt,
			ViewNoClickLast_7DList: viewScan.NotDoCreative7D.ListInt64,
			ViewNoClickLast_7DCnt:  viewScan.NotDoCreative7D.Cnt,

			ClickLast_1DList:         clickScan.Creative1D.ListInt64,
			ClickLast_1DCnt:          clickScan.Creative1D.Cnt,
			ClickLast_7DList:         clickScan.Creative7D.ListInt64,
			ClickLast_7DCnt:          clickScan.Creative7D.Cnt,
			ClickNoArouseLast_1DList: clickScan.NotDoCreative1D.ListInt64,
			ClickNoArouseLast_1DCnt:  clickScan.NotDoCreative1D.Cnt,
			ClickNoArouseLast_7DList: clickScan.NotDoCreative7D.ListInt64,
			ClickNoArouseLast_7DCnt:  clickScan.NotDoCreative7D.Cnt,

			ArouseLast_1DList:             arouseScan.Creative1D.ListInt64,
			ArouseLast_1DCnt:              arouseScan.Creative1D.Cnt,
			ArouseLast_7DList:             arouseScan.Creative7D.ListInt64,
			ArouseLast_7DCnt:              arouseScan.Creative7D.Cnt,
			ArouseNoConversionLast_1DList: arouseScan.NotDoCreative1D.ListInt64,
			ArouseNoConversionLast_1DCnt:  arouseScan.NotDoCreative1D.Cnt,
			ArouseNoConversionLast_7DList: arouseScan.NotDoCreative7D.ListInt64,
			ArouseNoConversionLast_7DCnt:  arouseScan.NotDoCreative7D.Cnt,

			ConversionLast_1DList: convScan.Creative1D.ListInt64,
			ConversionLast_1DCnt:  convScan.Creative1D.Cnt,
			ConversionLast_7DList: convScan.Creative7D.ListInt64,
			ConversionLast_7DCnt:  convScan.Creative7D.Cnt,
		},
		LastNByAdvertiser: &featureUser.EffectLeagueLastNInt64{

			ViewLast_1DList:        viewScan.Advertiser1D.ListInt64,
			ViewLast_1DCnt:         viewScan.Advertiser1D.Cnt,
			ViewLast_7DList:        viewScan.Advertiser7D.ListInt64,
			ViewLast_7DCnt:         viewScan.Advertiser7D.Cnt,
			ViewNoClickLast_1DList: viewScan.NotDoAdvertiser1D.ListInt64,
			ViewNoClickLast_1DCnt:  viewScan.NotDoAdvertiser1D.Cnt,
			ViewNoClickLast_7DList: viewScan.NotDoAdvertiser7D.ListInt64,
			ViewNoClickLast_7DCnt:  viewScan.NotDoAdvertiser7D.Cnt,

			ClickLast_1DList:         clickScan.Advertiser1D.ListInt64,
			ClickLast_1DCnt:          clickScan.Advertiser1D.Cnt,
			ClickLast_7DList:         clickScan.Advertiser7D.ListInt64,
			ClickLast_7DCnt:          clickScan.Advertiser7D.Cnt,
			ClickNoArouseLast_1DList: clickScan.NotDoAdvertiser1D.ListInt64,
			ClickNoArouseLast_1DCnt:  clickScan.NotDoAdvertiser1D.Cnt,
			ClickNoArouseLast_7DList: clickScan.NotDoAdvertiser7D.ListInt64,
			ClickNoArouseLast_7DCnt:  clickScan.NotDoAdvertiser7D.Cnt,

			ArouseLast_1DList:             arouseScan.Advertiser1D.ListInt64,
			ArouseLast_1DCnt:              arouseScan.Advertiser1D.Cnt,
			ArouseLast_7DList:             arouseScan.Advertiser7D.ListInt64,
			ArouseLast_7DCnt:              arouseScan.Advertiser7D.Cnt,
			ArouseNoConversionLast_1DList: arouseScan.NotDoAdvertiser1D.ListInt64,
			ArouseNoConversionLast_1DCnt:  arouseScan.NotDoAdvertiser1D.Cnt,
			ArouseNoConversionLast_7DList: arouseScan.NotDoAdvertiser7D.ListInt64,
			ArouseNoConversionLast_7DCnt:  arouseScan.NotDoAdvertiser7D.Cnt,

			ConversionLast_1DList: convScan.Advertiser1D.ListInt64,
			ConversionLast_1DCnt:  convScan.Advertiser1D.Cnt,
			ConversionLast_7DList: convScan.Advertiser7D.ListInt64,
			ConversionLast_7DCnt:  convScan.Advertiser7D.Cnt,
		},
		LastNByBundle: &featureUser.EffectLeagueLastNString{

			ViewLast_1DList:        viewScan.Bundle1D.ListString,
			ViewLast_1DCnt:         viewScan.Bundle1D.Cnt,
			ViewLast_7DList:        viewScan.Bundle7D.ListString,
			ViewLast_7DCnt:         viewScan.Bundle7D.Cnt,
			ViewNoClickLast_1DList: viewScan.NotDoBundle1D.ListString,
			ViewNoClickLast_1DCnt:  viewScan.NotDoBundle1D.Cnt,
			ViewNoClickLast_7DList: viewScan.NotDoBundle7D.ListString,
			ViewNoClickLast_7DCnt:  viewScan.NotDoBundle7D.Cnt,

			ClickLast_1DList:         clickScan.Bundle1D.ListString,
			ClickLast_1DCnt:          clickScan.Bundle1D.Cnt,
			ClickLast_7DList:         clickScan.Bundle7D.ListString,
			ClickLast_7DCnt:          clickScan.Bundle7D.Cnt,
			ClickNoArouseLast_1DList: clickScan.NotDoBundle1D.ListString,
			ClickNoArouseLast_1DCnt:  clickScan.NotDoBundle1D.Cnt,
			ClickNoArouseLast_7DList: clickScan.NotDoBundle7D.ListString,
			ClickNoArouseLast_7DCnt:  clickScan.NotDoBundle7D.Cnt,

			ArouseLast_1DList:             arouseScan.Bundle1D.ListString,
			ArouseLast_1DCnt:              arouseScan.Bundle1D.Cnt,
			ArouseLast_7DList:             arouseScan.Bundle7D.ListString,
			ArouseLast_7DCnt:              arouseScan.Bundle7D.Cnt,
			ArouseNoConversionLast_1DList: arouseScan.NotDoBundle1D.ListString,
			ArouseNoConversionLast_1DCnt:  arouseScan.NotDoBundle1D.Cnt,
			ArouseNoConversionLast_7DList: arouseScan.NotDoBundle7D.ListString,
			ArouseNoConversionLast_7DCnt:  arouseScan.NotDoBundle7D.Cnt,

			ConversionLast_1DList: convScan.Bundle1D.ListString,
			ConversionLast_1DCnt:  convScan.Bundle1D.Cnt,
			ConversionLast_7DList: convScan.Bundle7D.ListString,
			ConversionLast_7DCnt:  convScan.Bundle7D.Cnt,
		},
	}
}

func (h *UserFeatureHandler) handleLastNFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, userFeature *feature.UserInfo) (*plutusUser.BehaviorScans, error) {

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil, nil
	}

	effectLeagueUser := userFeature.GetEffectLeagueUser()
	if effectLeagueUser == nil {
		return nil, errors.New("effectLeagueUser is nil")
	}

	now := time.Now().Unix()
	start1D := now - windowTime1D
	start7D := now - windowTime7D

	convScan := h.scanBehavior(effectLeagueUser.ArouseSuccesses, start1D, start7D, now, nil)

	arouseScan := h.scanBehavior(effectLeagueUser.ArouseRequests, start1D, start7D, now, &convScan.Keys)
	clickScan := h.scanBehavior(effectLeagueUser.Clicks, start1D, start7D, now, &arouseScan.Keys)
	viewScan := h.scanBehavior(effectLeagueUser.Views, start1D, start7D, now, &clickScan.Keys)

	return &plutusUser.BehaviorScans{
		TotalRequest:              effectLeagueUser.TotalRequest,
		RequestBundleCount:        effectLeagueUser.RequestBundleCount,
		TotalDelivery:             effectLeagueUser.TotalDelivery,
		DeliveryBundleCount:       effectLeagueUser.DeliveryBundleCount,
		TotalActualDelivery:       effectLeagueUser.TotalActualDelivery,
		ActualDeliveryBundleCount: effectLeagueUser.ActualDeliveryBundleCount,
		RequestBundles:            effectLeagueUser.RequestBundles,
		DeliveryBundles:           effectLeagueUser.DeliveryBundles,
		ActualDeliveryBundles:     effectLeagueUser.ActualDeliveryBundles,
		Conv:                      convScan,
		Arouse:                    arouseScan,
		Click:                     clickScan,
		View:                      viewScan,
	}, nil
}

func (h *UserFeatureHandler) scanBehavior(
	list []*featureUser.EffectLeagueBehavior,
	start1D, start7D, end int64,
	nextKeys *plutusUser.BehaviorKeySets,
) *plutusUser.BehaviorScan {
	n := len(list)
	r := plutusUser.BehaviorScan{
		Keys: plutusUser.BehaviorKeySets{
			Creative1D:   make(map[int64]struct{}, n),
			Creative7D:   make(map[int64]struct{}, n),
			Advertiser1D: make(map[int64]struct{}, n),
			Advertiser7D: make(map[int64]struct{}, n),
			Bundle1D:     make(map[string]struct{}, n),
			Bundle7D:     make(map[string]struct{}, n),
		},
	}
	if n == 0 {
		return &r
	}

	doCreative1D := make([]int64, 0, n)
	doCreative7D := make([]int64, 0, n)
	doAdvertiser1D := make([]int64, 0, n)
	doAdvertiser7D := make([]int64, 0, n)
	doBundle1D := make([]string, 0, n)
	doBundle7D := make([]string, 0, n)

	var (
		notCreative1D, notCreative7D             []int64
		notAdvertiser1D, notAdvertiser7D         []int64
		notBundle1D, notBundle7D                 []string
		notCreativeSeen1D, notCreativeSeen7D     map[int64]struct{}
		notAdvertiserSeen1D, notAdvertiserSeen7D map[int64]struct{}
		notBundleSeen1D, notBundleSeen7D         map[string]struct{}
	)
	if nextKeys != nil {
		notCreative1D, notCreative7D = make([]int64, 0, n), make([]int64, 0, n)
		notAdvertiser1D, notAdvertiser7D = make([]int64, 0, n), make([]int64, 0, n)
		notBundle1D, notBundle7D = make([]string, 0, n), make([]string, 0, n)
		notCreativeSeen1D = make(map[int64]struct{}, n)
		notCreativeSeen7D = make(map[int64]struct{}, n)
		notAdvertiserSeen1D = make(map[int64]struct{}, n)
		notAdvertiserSeen7D = make(map[int64]struct{}, n)
		notBundleSeen1D = make(map[string]struct{}, n)
		notBundleSeen7D = make(map[string]struct{}, n)
	}

	for _, b := range list {
		ts := b.GetTimeStamp()
		if ts > end || ts < start7D {
			continue
		}
		cid := b.GetCreativeId()
		aid := b.GetAdvertiserId()
		bid := b.GetBundleId()

		doCreative7D = append(doCreative7D, cid)
		r.Keys.Creative7D[cid] = struct{}{}
		doAdvertiser7D = append(doAdvertiser7D, aid)
		r.Keys.Advertiser7D[aid] = struct{}{}
		doBundle7D = append(doBundle7D, bid)
		r.Keys.Bundle7D[bid] = struct{}{}

		if ts > r.LastTimeStamp {
			r.LastTimeStamp = ts
		}

		if nextKeys != nil {
			if _, ok := nextKeys.Creative7D[cid]; !ok {
				notCreative7D = append(notCreative7D, cid)
				notCreativeSeen7D[cid] = struct{}{}
			}
			if _, ok := nextKeys.Advertiser7D[aid]; !ok {
				notAdvertiser7D = append(notAdvertiser7D, aid)
				notAdvertiserSeen7D[aid] = struct{}{}
			}
			if _, ok := nextKeys.Bundle7D[bid]; !ok {
				notBundle7D = append(notBundle7D, bid)
				notBundleSeen7D[bid] = struct{}{}
			}
		}

		if ts < start1D {
			continue
		}
		doCreative1D = append(doCreative1D, cid)
		r.Keys.Creative1D[cid] = struct{}{}
		doAdvertiser1D = append(doAdvertiser1D, aid)
		r.Keys.Advertiser1D[aid] = struct{}{}
		doBundle1D = append(doBundle1D, bid)
		r.Keys.Bundle1D[bid] = struct{}{}

		if nextKeys != nil {
			if _, ok := nextKeys.Creative1D[cid]; !ok {
				notCreative1D = append(notCreative1D, cid)
				notCreativeSeen1D[cid] = struct{}{}
			}
			if _, ok := nextKeys.Advertiser1D[aid]; !ok {
				notAdvertiser1D = append(notAdvertiser1D, aid)
				notAdvertiserSeen1D[aid] = struct{}{}
			}
			if _, ok := nextKeys.Bundle1D[bid]; !ok {
				notBundle1D = append(notBundle1D, bid)
				notBundleSeen1D[bid] = struct{}{}
			}
		}
	}

	r.Creative1D = plutusUser.ListFeature{ListInt64: doCreative1D, Cnt: int64(len(r.Keys.Creative1D))}
	r.Creative7D = plutusUser.ListFeature{ListInt64: doCreative7D, Cnt: int64(len(r.Keys.Creative7D))}
	r.Advertiser1D = plutusUser.ListFeature{ListInt64: doAdvertiser1D, Cnt: int64(len(r.Keys.Advertiser1D))}
	r.Advertiser7D = plutusUser.ListFeature{ListInt64: doAdvertiser7D, Cnt: int64(len(r.Keys.Advertiser7D))}
	r.Bundle1D = plutusUser.ListFeature{ListString: doBundle1D, Cnt: int64(len(r.Keys.Bundle1D))}
	r.Bundle7D = plutusUser.ListFeature{ListString: doBundle7D, Cnt: int64(len(r.Keys.Bundle7D))}

	if nextKeys != nil {
		r.NotDoCreative1D = plutusUser.ListFeature{ListInt64: notCreative1D, Cnt: int64(len(notCreativeSeen1D))}
		r.NotDoCreative7D = plutusUser.ListFeature{ListInt64: notCreative7D, Cnt: int64(len(notCreativeSeen7D))}
		r.NotDoAdvertiser1D = plutusUser.ListFeature{ListInt64: notAdvertiser1D, Cnt: int64(len(notAdvertiserSeen1D))}
		r.NotDoAdvertiser7D = plutusUser.ListFeature{ListInt64: notAdvertiser7D, Cnt: int64(len(notAdvertiserSeen7D))}
		r.NotDoBundle1D = plutusUser.ListFeature{ListString: notBundle1D, Cnt: int64(len(notBundleSeen1D))}
		r.NotDoBundle7D = plutusUser.ListFeature{ListString: notBundle7D, Cnt: int64(len(notBundleSeen7D))}
	}

	return &r
}

func (h *UserFeatureHandler) getDecayTimeStamp(now, lastTimeStamp int64) int64 {
	if lastTimeStamp > 0 && lastTimeStamp < now {
		return now - lastTimeStamp
	}
	return defaultTimeStamp
}
