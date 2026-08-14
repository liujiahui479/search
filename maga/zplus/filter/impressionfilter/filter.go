package impressionfilter

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const defaultImpressionIndexThreshold = 6 * 10

type ImpressionFilter struct {
	*filter.TelemetryFilter
	IndexThreshold int
}

func (f *ImpressionFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	f.IndexThreshold = f.parseIndexThreshold(config["indexThreshold"])
	return f, nil
}

func (f *ImpressionFilter) Filter(_ context.Context, _ *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	loadedQueue := f.loadedQueueMap(user)
	if len(loadedQueue) == 0 {
		return items, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if !f.shouldFilter(item, loadedQueue) {
			results = append(results, item)
			continue
		}

		bizItem := zplusItem.ZplusItem3(item)
		if bizItem != nil {
			if bizItem.Business == nil {
				bizItem.Business = &zplusItem.BusinessData{}
			}
			bizItem.Business.HasCardShow = true
		}
	}
	return results, nil
}

func (f *ImpressionFilter) parseIndexThreshold(raw string) int {
	if raw == "" {
		return defaultImpressionIndexThreshold
	}
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return defaultImpressionIndexThreshold
	}
	return val
}

func (f *ImpressionFilter) loadedQueueMap(user *model.FrameUser) map[string]int {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.HistoryData == nil || bizUser.HistoryData.LoadedQueue == nil {
		return nil
	}
	return bizUser.HistoryData.LoadedQueue.LoadedQueueMap
}

func (f *ImpressionFilter) shouldFilter(item *model.FrameItem, loadedQueue map[string]int) bool {
	bizItem := zplusItem.ZplusItem3(item)
	if bizItem == nil || bizItem.Creative == nil {
		return false
	}

	contentKey := f.normalizeContentKey(bizItem.Creative.Content)
	if contentKey == "" {
		contentKey = f.normalizeContentKey(fmt.Sprintf("%s:%d", bizItem.Creative.ContentType, bizItem.Creative.ContentID))
	}

	idx, ok := loadedQueue[contentKey]
	return ok && idx < f.IndexThreshold
}

func (f *ImpressionFilter) normalizeContentKey(contentKey string) string {
	return strings.ToLower(strings.TrimSpace(contentKey))
}
