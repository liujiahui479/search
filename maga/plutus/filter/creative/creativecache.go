package creative

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"

	"github.com/chenyanchen/db"
)

type CreativeCacheFilter struct {
	*filter.TelemetryFilter

	TokenKV db.KV[tokendb.PlutusTokenKey, *tokendb.PlutusToken] `inject:"tokenKV"`
}

func NewCreativeCacheFilter(
	name string,
	config map[string]string,
	tokenKV db.KV[tokendb.PlutusTokenKey, *tokendb.PlutusToken],
) *CreativeCacheFilter {
	f := &CreativeCacheFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),

		TokenKV: tokenKV,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (cc *CreativeCacheFilter) InitLogic(name string, config map[string]string) (any, error) {
	cc.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	cc.TelemetryFilterFunc = cc.Filter
	return cc, nil
}

func (cc *CreativeCacheFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	adVideo := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdVideo
	homePageType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !cc.filter(ctx, item, zoneID, homePageType, adVideo) {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

func (cc *CreativeCacheFilter) filter(
	ctx context.Context,
	item *model.FrameItem,
	zoneID int64,
	homePageType, adVideo string,
) bool {
	creativeID := plutusModel.GetCreativeID(ctx, item)
	creativeInfo := plutusModel.GetCreativeInfo(ctx, item)
	return creativeInfo != nil && cc.checkAdVideo(ctx, adVideo, creativeID) &&
		cc.checkAdStory(creativeInfo.AdSign, zoneID, homePageType) &&
		cc.checkLandingURL(zoneID, creativeInfo.ZMLandingURL) &&
		cc.checkTargetType(zoneID, plutusModel.GetIndexAd(ctx, item).GetTargetType())
}

func (cc *CreativeCacheFilter) checkAdVideo(ctx context.Context, adVideo string, cid int64) bool {
	v, _ := tokendb.GetAmAdVideoExp(cc.TokenKV, ctx, cid)
	if v == nil {
		return true
	}
	return adVideo == v.Expand
}

func (cc *CreativeCacheFilter) checkAdStory(adSign, zoneID int64, homePageType string) bool {
	if adSign != zone.AdSignAdStory {
		return true
	}
	return zoneID == modelZone.AdZoneAppFeed && homePageType == zone.HomePageRecommend
}

func (cc *CreativeCacheFilter) checkLandingURL(zoneID int64, zmLandingURL string) bool {
	if zoneID == modelZone.AdZoneZhiMengFeed && zmLandingURL == "" {
		return false
	}
	return true
}

func (cc *CreativeCacheFilter) checkTargetType(zoneID int64, targetType string) bool {
	if zoneID == modelZone.AdZoneZhiMengVideo && targetType != creativedb.TargetTypeAndroid && targetType != creativedb.TargetTypeIOS {
		return false
	}
	return true
}
