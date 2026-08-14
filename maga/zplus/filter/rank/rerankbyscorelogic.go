package rank

import (
	"context"
	"fmt"
	"sort"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type RerankByScoreLogic struct {
	*filter.TelemetryFilter
}

func NewRerankByScoreLogic(name string, config map[string]string) *RerankByScoreLogic {
	res := &RerankByScoreLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
	}
	res.TelemetryFilterFunc = res.Filter
	return res
}

func (l *RerankByScoreLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	l.TelemetryFilterFunc = l.Filter
	return l, nil
}

func (l *RerankByScoreLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 || !zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.IsStrongDomainType() {
		return items, nil
	}

	bonusExpVal := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_ecpmctcvr"]
	statsd.Increment(fmt.Sprintf("zplus-engine.ecpmctcvr.exp.%s.count", bonusExpVal))
	ecpmSimExpVal := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_ecpmsim"]
	ecpmKeywordExpVal := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_ecpmkeyword"]
	statsd.Increment(fmt.Sprintf(rerankByScoreStatsd, "req", bonusExpVal, ecpmSimExpVal, ecpmKeywordExpVal))
	originalCreatives := make([]int64, 0, len(items))
	for key, item := range items {
		if key < rerankStatsdCheckItemsCount {
			originalCreatives = append(originalCreatives, item.GetBizItem().CreativeID)
		}
	}

	sort.Sort(filter.OrderByRankScoreDesc(items))
	l.stasdRerankSuccess(originalCreatives, items, bonusExpVal, ecpmSimExpVal, ecpmKeywordExpVal)
	return items, nil
}

func (l *RerankByScoreLogic) stasdRerankSuccess(
	originalCreatives []int64,
	items []*model.FrameItem,
	bonusExpVal, ecpmSimExpVal, ecpmKeywordExpVal string,
) {
	var isSuccess bool
	for key, item := range items {
		if key >= rerankStatsdCheckItemsCount {
			break
		}

		if item.GetBizItem().CreativeID != originalCreatives[key] {
			isSuccess = true
			break
		}
	}

	if isSuccess {
		statsd.Increment(fmt.Sprintf(rerankByScoreStatsd, "success", bonusExpVal, ecpmSimExpVal, ecpmKeywordExpVal))
	}
}
