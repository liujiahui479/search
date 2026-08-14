package feature

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/effectcreativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/feature/contentfeaturehandler"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusFeature "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

type ItemFeatureLogic struct {
	leagueFeatureHandler *contentfeaturehandler.ContentFeatureHandler

	Creative7DStatsFeatureKV      db.KV[int64, *plutusFeature.StatsFeature]                 `inject:"creative7DStatsFeatureKV"`
	Advertiser7DStatsFeatureKV    db.KV[int64, *plutusFeature.StatsFeature]                 `inject:"advertiser7DStatsFeatureKV"`
	Creative1DStatsFeatureKV      db.KV[int64, *plutusFeature.StatsFeature]                 `inject:"creative1DStatsFeatureKV"`
	Advertiser1DStatsFeatureKV    db.KV[int64, *plutusFeature.StatsFeature]                 `inject:"advertiser1DStatsFeatureKV"`
	CreativeRollingStatsFeatureKV db.BatchKV[int64, *effectcreativedb.CreativeRollingStats] `inject:"creativeRollingStatsFeatureKV"`
	NewContext                    int                                                       `option:"new_context"`
}

func (f *ItemFeatureLogic) Load(ctx context.Context, name string, config map[string]string) error {
	f.leagueFeatureHandler = contentfeaturehandler.NewLeagueFeatureHandler(f.Creative7DStatsFeatureKV, f.Advertiser7DStatsFeatureKV, f.Creative1DStatsFeatureKV, f.Advertiser1DStatsFeatureKV, f.CreativeRollingStatsFeatureKV)
	return nil
}

func (f *ItemFeatureLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if f.NewContext == 1 {
		ctx = context.Background()
	}
	var rollByCreative map[int64]*effectcreativedb.CreativeRollingStats
	if f.CreativeRollingStatsFeatureKV != nil && len(items) > 0 {
		ids := make([]int64, 0, len(items))
		for _, item := range items {
			ids = append(ids, plutusModel.GetCreativeID(ctx, item))
		}
		var err error
		rollByCreative, err = f.CreativeRollingStatsFeatureKV.Get(ctx, ids)
		if err != nil {
			rollByCreative = nil
		}
	}

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		cid := plutusModel.GetCreativeID(ctx, item)
		var pre *effectcreativedb.CreativeRollingStats
		if rollByCreative != nil {
			pre = rollByCreative[cid]
		}
		pandoraItem.Feature = f.leagueFeatureHandler.GenerateItemFeature(ctx, requestCtx, user, item, pre)
	}

	return nil
}
