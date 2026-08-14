package contentfilter

import (
	"context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	item2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type ContentTypeFilter struct{}

func (f *ContentTypeFilter) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	results := make([]*model.FrameItem, 0, len(items))
	zone := requestCtx.GetBizContext().ZoneID
	if zone != modelZone.AdZoneAppFollowFeed {
		return items, nil
	}
	for _, item := range items {
		zpItem := item2.ZplusItem3(item)
		if zpItem == nil || zpItem.GetCreative() == nil {
			log.Warnf(ctx, "content type filter, zone: %d, item: %d, creative is nil", zone, zpItem.DocID.Id)
			continue
		}
		if zpItem.GetCreative().VideoFlag == promotion.VideoFlagPin {
			continue
		}
		results = append(results, item)
	}
	return results, nil
}
