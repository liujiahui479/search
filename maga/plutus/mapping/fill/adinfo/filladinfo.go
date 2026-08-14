package adinfo

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/addb"
	"git.in.zhihu.com/ad-engine/tower/maga/util/mapslice"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/go/cafe/config"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"github.com/chenyanchen/db"
)

type FillAdInfoLogic struct {
	*mapping.Logger

	AdKV    db.KV[int64, *addb.Ad]           `inject:"adKV"`
	TopicKV db.KV[int64, map[int64]struct{}] `inject:"topicKV"`
}

func (p *FillAdInfoLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = mapping.NewLogger(name, config)
	p.LogFunc = p.fill
	return p, nil
}

func (p *FillAdInfoLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	now := time.Now()
	zoneID := requestCtx.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf("plutus-adserver-tower.filladinfo.zone.%d.convert.time", zoneID), time.Since(now))
	}()

	param := &FillAdInfoParam{
		weekday:              WeekDay(time.Now()),
		crowdMap:             plutusModel.GetUserDMPCrowdIDs(ctx, user),
		userDMPAppCategories: plutusModel.GetUserDMPAppCategories(ctx, user),
		userDMPAppPkgs:       plutusModel.GetUserDMPAppPkgs(ctx, user),
		userDMPAgeScope:      user.GetBizUser().Age,
	}
	contextTopic := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextTopic
	if contextTopic != nil {
		param.contextTopics = typeconv.ToValue(contextTopic)
	}

	pageSize := config.GetInt("FILL_AD_PAGE_SIZE", text.N100)
	allItems := append(items, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsRecall...)
	slices.PaginateWithoutRet(allItems, pageSize, func(m []*model.FrameItem) {
		for _, item := range m {
			if !plutusModel.GetBottom(ctx, item) {
				p.fillAdInfo(ctx, item, param)
				p.fillParentAd(ctx, item)
			}
		}
	})
	return items, nil
}

func (p *FillAdInfoLogic) fillAdInfo(
	ctx context.Context,
	item *model.FrameItem,
	param *FillAdInfoParam,
) {
	indexAd := plutusModel.GetIndexAd(ctx, item)
	if adInfo, _ := p.AdKV.Get(ctx, plutusModel.GetAdID(ctx, item)); adInfo != nil {

		indexAd.Hours = adInfo.TargetInfo.Time[param.weekday]
		indexAd.PositionIds = adInfo.PositionID
		indexAd.CrowdIds = mapslice.Intersect(param.crowdMap, adInfo.TargetInfo.CrowdInclude)
		indexAd.AppCategory = mapslice.Intersect(adInfo.AppCategoryMap, param.userDMPAppCategories)
		indexAd.AppPkg = mapslice.Intersect(adInfo.AppMap, param.userDMPAppPkgs)
		if len(adInfo.TargetInfo.AgeScope) > 0 {
			indexAd.AgeScope = &param.userDMPAgeScope
		}
		if len(param.contextTopics) > 0 {
			if adTopic, _ := p.TopicKV.Get(ctx, plutusModel.GetIndexAd(ctx, item).GetProductID()); len(adTopic) > 0 {
				indexAd.Topics = mapslice.Intersect(adTopic, param.contextTopics)
			}
		}

		indexAd.IntelligentConvLevel = &adInfo.IntelligentConvLevel
		indexAd.CrowdPaid = &adInfo.TargetInfo.CrowdPaid
		indexAd.CommodityLibrary = &adInfo.DPAInfo.CommodityLibrary
		indexAd.StrategyID = &adInfo.DPAInfo.StrategyID
		indexAd.CategoryID = &adInfo.DPAInfo.CategoryID
		indexAd.SubCategoryID = &adInfo.DPAInfo.SubCategoryID
		indexAd.ThirdCategoryID = &adInfo.DPAInfo.ThirdCategoryID
		indexAd.TrafficSource = &adInfo.TrafficSource
		indexAd.ProductName = &adInfo.ProductName
	}
}

func (p *FillAdInfoLogic) fillParentAd(
	ctx context.Context,
	item *model.FrameItem,
) {
	parentID := plutusModel.GetIndexAd(ctx, item).GetAdParentID()

	if parentID == 0 {
		return
	}

	if parentAdInfo, _ := p.AdKV.Get(ctx, parentID); parentAdInfo != nil {
		plutusModel.SetParentAd(ctx, item, parentAdInfo)
	}
}
