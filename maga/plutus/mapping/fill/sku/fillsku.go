package sku

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skudb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type FillSkuLogic struct {
	*mapping.Paginator

	SkuKV db.KV[skudb.Key, string] `inject:"skuKV"`
}

func NewFillSkuLogic(
	name string,
	config map[string]string,
	skuKV db.KV[skudb.Key, string],
) *FillSkuLogic {
	res := &FillSkuLogic{
		Paginator: mapping.NewPaginator(name, config),
		SkuKV:     skuKV,
	}
	res.Func = res.fill
	return res
}

func (f *FillSkuLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.Paginator = mapping.NewPaginator(name, config)
	f.Func = f.fill
	return f, nil
}

func (f *FillSkuLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeDPA {
			plutusModel.SetSkuObj(ctx, item, f.getSku(ctx, requestCtx, item))
		}
	}
	return items, nil
}

func (f *FillSkuLogic) getSku(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *skudb.SkuInfo {
	skuInfo := f.getSkuFromCache(ctx, requestCtx, item)
	return f.parseSku(ctx, skuInfo)
}

func (f *FillSkuLogic) getSkuFromCache(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) string {
	strategySkus := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).StrategySkus
	if len(strategySkus) == 0 {
		return ""
	}

	indexAd := plutusModel.GetIndexAd(ctx, item)
	commodityLibrary := indexAd.GetCommodityLibrary()
	skuID := strategySkus[indexAd.GetStrategyID()]
	skuInfo, err := f.SkuKV.Get(ctx, skudb.Key{
		CommodityLibrary: commodityLibrary,
		SkuID:            skuID,
	})
	if err != nil {
		log.Errorf(ctx, "[FillSkuLogic] get sku,commodity library: %d, skuID: %s,err: %v", commodityLibrary, skuID, err)
		return ""
	}
	return skuInfo
}

func (f *FillSkuLogic) parseSku(ctx context.Context, skuInfo string) *skudb.SkuInfo {
	sku := &skudb.SkuInfo{}
	if err := json.Unmarshal([]byte(skuInfo), sku); err != nil {
		log.Errorf(ctx, "[FillSkuLogic] parse sku, sku: %s, err: %v", skuInfo, err)
		return nil
	}
	return sku
}
