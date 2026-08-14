package launchscorefilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	abKey      = "zhimeng_bu_client_offsite_all_domain:fe_zy_quicklaunch"
	threshold2 = 0.2
	threshold1 = 0.1
)

// @TYPE: filter
type LaunchScoreFilter struct{}

func (f *LaunchScoreFilter) Load(_ context.Context, _ string, _ map[string]string) error {
	return nil
}

func (f *LaunchScoreFilter) ProcessFilter(
	_ context.Context,
	requestCtx *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	threshold := f.getThreshold(requestCtx)
	if threshold <= 0 {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		pItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

		if pItem.IndexAd.GetTargetType() != creativedb.TargetTypeQuickApp {
			result = append(result, item)
			continue
		}
		if pItem.ModelLaunchScore < threshold {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (f *LaunchScoreFilter) getThreshold(requestCtx *model.FrameRequestContext) float64 {
	switch requestCtx.GetCommonContext().AbMap()[abKey] {
	case "2":
		return threshold1
	default:
		return threshold2
	}
}
