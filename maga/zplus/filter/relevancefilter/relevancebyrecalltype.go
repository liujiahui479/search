package relevancefilter

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type Config struct {
	StrictMode bool
	MinScore   float64
}

type RelevanceByRecallTypeFilter struct {
	*filter.TelemetryFilter

	ConfigMap map[string]*Config `inject:"RelevanceFilterConfigByRecallType"`
}

func NewRelevanceByRecallTypeFilter(name string, config map[string]string, configMap map[string]*Config) *RelevanceByRecallTypeFilter {
	f := &RelevanceByRecallTypeFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		ConfigMap:       configMap,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (f *RelevanceByRecallTypeFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *RelevanceByRecallTypeFilter) Filter(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(items))
	oneRecallType := 0

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		recallType := bizItem.GetRecall().Types

		if len(recallType) != 1 {
			result = append(result, item)
			continue
		}

		oneRecallType++

		recallTypeUnique := recallType[0].String()
		filterConfig, ok := f.ConfigMap[recallTypeUnique]
		if !ok {
			result = append(result, item)
			continue
		}

		if isFilteredByDynamicTitles(bizItem) {
			validTitles := f.filterTitles(bizItem.Titles, filterConfig)

			if len(validTitles) == 0 {
				continue
			}

			bizItem.Titles = validTitles

			result = append(result, item)
			continue
		}

		title := bizItem.OriginalTitle
		if title == nil {
			continue
		}

		if !f.isValidRelation(title.Relation, filterConfig) {
			continue
		}
		result = append(result, item)
	}
	statsd.TimeInMilliseconds("zplus_engine.relevance_filter.one_recall_type", float64(oneRecallType))

	var (
		originTitleItems  float64
		dynamicTitleItems float64
	)

	for _, item := range result {
		if zplusItem.ZplusItem2(item.GetBizItem().Pandora).Creative.HasSearchDynamicTitle() {
			dynamicTitleItems++
		} else {
			originTitleItems++
		}
	}

	const metricName = "zplus_engine.relate_filter.stat."

	statsd.TimeInMilliseconds(metricName+"orignalTitleCreativeNum", originTitleItems)
	statsd.TimeInMilliseconds(metricName+"dynTitleTitleCreativeNum", dynamicTitleItems)

	return result, nil
}

func (f *RelevanceByRecallTypeFilter) filterTitles(titles []*zplusItem.Title, config *Config) []*zplusItem.Title {
	results := make([]*zplusItem.Title, 0, len(titles))
	for _, doc := range titles {
		if f.isValidRelation(doc.Relation, config) {
			results = append(results, doc)
		}
	}
	return results
}

func (f *RelevanceByRecallTypeFilter) isValidRelation(relation *zplusItem.Relation, config *Config) bool {
	if config.StrictMode {
		if !relation.RelPredicted || relation.RelationScore < config.MinScore {
			return false
		}
	} else {
		if relation.RelPredicted && relation.RelationScore < config.MinScore {
			return false
		}
	}
	return true
}
