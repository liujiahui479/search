package userspuids

import (
	"context"
	"fmt"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type SpuViewCountFetcher struct {
	*model.FrameUserLogic

	SpuViewCountKV db.KV[int64, map[int64]int64] `inject:"SpuViewCountKV"`
}

func NewSpuViewCountFetcher(
	name string,
	config map[string]string,
	spuViewCountKV db.KV[int64, map[int64]int64],
) *SpuViewCountFetcher {
	fetcher := &SpuViewCountFetcher{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		SpuViewCountKV: spuViewCountKV,
	}
	fetcher.UserFunc = fetcher.fetch
	return fetcher
}

func (f *SpuViewCountFetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameUserLogic = model.NewFrameUserLogic(name, config)
	f.UserFunc = f.fetch
	return f, nil
}

func (f *SpuViewCountFetcher) fetch(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser) error {
	bizUser := zplusUser.ZplusUser2(user.GetBizUser().Pandora)

	spuViewCount, err := f.SpuViewCountKV.Get(ctx, user.MemberId())
	if err != nil {
		return fmt.Errorf("get spu view count: %w", err)
	}

	if bizUser.HistoryData == nil {
		bizUser.HistoryData = &zplusUser.HistoryData{}
	}
	bizUser.HistoryData.UserSpuViewCount = spuViewCount
	return nil
}
