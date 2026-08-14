package auctionprice

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	alpha = 0.9
	beta  = 0.1
)

// @TYPE: filter
type AuctionPrices struct {
	*model.FrameMappingLogic
	TokenKV *tokendb.MysqlKV `inject:"tokenKV"`
}

func (a *AuctionPrices) InitLogic(name string, config map[string]string) (any, error) {
	a.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	a.MappingFunc = a.ComputePrice
	return a, nil
}

func (a *AuctionPrices) ComputePrice(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		a.computePrice(ctx, requestCtx, item)
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		for _, carouselItem := range pandoraItem.CarouselItems {
			a.computePrice(ctx, requestCtx, carouselItem)
		}
	}
	return nil
}

func (a *AuctionPrices) computePrice(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) {
	a.computeEcpmPrice(ctx, requestCtx, item)
}
