package clickedadvertisers

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type ClickedAdvertisersFetcher struct {
	*model.FrameUserLogic

	clickedAdvertiserKV db.KV[int64, []int64]
}

func NewClickedAdvertisersFetcher(name string, config map[string]string, clickedAdvertiserKV db.KV[int64, []int64]) *ClickedAdvertisersFetcher {
	fetcher := &ClickedAdvertisersFetcher{
		FrameUserLogic:      model.NewFrameUserLogic(name, config),
		clickedAdvertiserKV: clickedAdvertiserKV,
	}
	fetcher.UserFunc = fetcher.fetch
	return fetcher
}

func (p *ClickedAdvertisersFetcher) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizUser := zplusUser.ZplusUser2(user.GetBizUser().Pandora)
	clickedAdvertisers, err := p.clickedAdvertiserKV.Get(ctx, user.MemberId())
	if err != nil {
		return err
	}
	if bizUser.HistoryData == nil {
		bizUser.HistoryData = &zplusUser.HistoryData{}
	}
	bizUser.HistoryData.ClickedAdvertisers = clickedAdvertisers
	return nil
}
