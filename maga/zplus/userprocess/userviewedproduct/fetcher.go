package userviewedproduct

import (
	"context"
	"fmt"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type ProductViewCountFetcher struct {
	*model.FrameUserLogic

	ProductViewCountKV db.KV[int64, map[string]int64] `inject:"ProductViewCountKV"`
}

func NewProductViewCountFetcher(
	name string,
	config map[string]string,
	productViewCountKV db.KV[int64, map[string]int64],
) *ProductViewCountFetcher {
	fetcher := &ProductViewCountFetcher{
		FrameUserLogic:     model.NewFrameUserLogic(name, config),
		ProductViewCountKV: productViewCountKV,
	}
	fetcher.UserFunc = fetcher.fetch
	return fetcher
}

func (f *ProductViewCountFetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameUserLogic = model.NewFrameUserLogic(name, config)
	f.UserFunc = f.fetch
	return f, nil
}

func (f *ProductViewCountFetcher) fetch(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser) error {
	bizUser := zplusUser.ZplusUser2(user.GetBizUser().Pandora)

	productViewCount, err := f.ProductViewCountKV.Get(ctx, user.MemberId())
	if err != nil {
		return fmt.Errorf("get product view count: %w", err)
	}

	if bizUser.HistoryData == nil {
		bizUser.HistoryData = &zplusUser.HistoryData{}
	}
	bizUser.HistoryData.UserViewedProductViewCount = productViewCount
	return nil
}
