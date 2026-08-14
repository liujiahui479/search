package reportedindusties

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type ReportFetcher struct {
	*model.FrameUserLogic

	ReportedIndustryKV db.KV[int64, []int64] `inject:"ReportedIndustryKV"`
}

func NewReportFetcher(name string, config map[string]string, reportedIndustryKV db.KV[int64, []int64]) *ReportFetcher {
	fetcher := &ReportFetcher{
		FrameUserLogic:     model.NewFrameUserLogic(name, config),
		ReportedIndustryKV: reportedIndustryKV,
	}
	fetcher.UserFunc = fetcher.fetch
	return fetcher
}

func (f *ReportFetcher) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameUserLogic = model.NewFrameUserLogic(name, config)
	f.UserFunc = f.fetch
	return f, nil
}

func (f *ReportFetcher) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizUser := zplusUser.ZplusUser2(user.GetBizUser().Pandora)

	reportedIndustries, err := f.ReportedIndustryKV.Get(ctx, user.MemberId())
	if err != nil {
		return err
	}

	if bizUser.HistoryData == nil {
		bizUser.HistoryData = &zplusUser.HistoryData{}
	}
	bizUser.HistoryData.ReportedIndustries = reportedIndustries

	return nil
}
