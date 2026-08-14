package relevancefilter

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type RelevanceFilter struct {
	*filter.TelemetryFilter

	Strict         bool     `inject:"strictMode"`
	MinScore       float64  `inject:"minRelevanceScore"`
	QueryBlacklist []string `inject:"queryBlacklist"`

	abConfig *map[string]float64
}

func (f *RelevanceFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)

	if err := apollo.Monitoring("application", "relation_score_ab_config", apollo.ParseAsJSON[map[string]float64], &f.abConfig); err != nil {
		log.Fatal(context.Background(), "monitoring relation_score_ab_config: ", err)
	}
	f.TelemetryFilterFunc = f.Filter
	return f, nil
}

func (f *RelevanceFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	minScore := f.effectiveMinScore(requestCtx)

	diffStat(items, minScore)

	query := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo.Query

	if slices.Contains(f.QueryBlacklist, query) {
		statsd.Increment("zplus_engine.relate_filter.query_blacklist")
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)

		statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title_relevance.%s.request", "1"), 1)

		validTitles := f.filterTitles(bizItem.Titles, "0", minScore)
		if len(validTitles) == 0 {

			statsd.Increment("zplus_engine.relate_filter.dynamic_title.filtered")
			continue
		}

		bizItem.Titles = validTitles

		statsd.Count(fmt.Sprintf("zplus-engine.dynamic_title_relevance.%s.hit", "1"), 1)

		result = append(result, item)
	}

	return result, nil
}

func (f *RelevanceFilter) effectiveMinScore(requestCtx *model.FrameRequestContext) float64 {
	abValue := requestCtx.GetCommonContext().AbMap()["search_biz_domain:sb_zhi_rel"]
	if f.abConfig != nil && (*f.abConfig)[abValue] > 0 {
		return (*f.abConfig)[abValue]
	}
	return f.MinScore
}

func (f *RelevanceFilter) filterTitles(titles []*zplusItem.Title, expFlagValue string, minScore float64) []*zplusItem.Title {
	results := make([]*zplusItem.Title, 0, len(titles))

	allPredicted := true
	containIncorrectPredicted := false

	allCount := len(titles)
	dynamicOKCount := 0
	otherOKCount := 0

	for _, title := range titles {

		relation := title.Relation
		if !relation.RelPredicted {
			allPredicted = false
			containIncorrectPredicted = true
		}
		if f.Strict {
			if !relation.RelPredicted || relation.RelationScore < minScore {

				continue
			}
		} else {
			if relation.RelPredicted && relation.RelationScore < minScore {

				continue
			}
		}
		if title.TitleSource == 0 || title.TitleSource == 10 {
			otherOKCount += 1
		} else {
			dynamicOKCount += 1
		}
		results = append(results, title)
	}

	statsd.Gauge(fmt.Sprintf("zplus_engine.relate_filter.dynamic_title.%s.ok_dynamic_count", expFlagValue), float64(dynamicOKCount))
	statsd.Gauge(fmt.Sprintf("zplus_engine.relate_filter.dynamic_title.%s.ok_other_count", expFlagValue), float64(otherOKCount))
	statsd.Gauge(fmt.Sprintf("zplus_engine.relate_filter.dynamic_title.%s.all_count", expFlagValue), float64(allCount))

	if allPredicted {
		statsd.Increment("zplus_engine.relate_filter.dynamic_title.all_predicted")
	}
	if containIncorrectPredicted {
		statsd.Increment("zplus_engine.relate_filter.dynamic_title.contain_incorrect_predicted")
	}

	return results
}

func isFilteredByDynamicTitles(bizItem *zplusItem.Item) bool {
	return bizItem.Creative.HasSearchDynamicTitle() || bizItem.HasWildcardTitle()
}

func diffStat(items []*model.FrameItem, score float64) {
	noPredictCnt := 0
	noFsCnt := 0
	ZeroCnt := 0
	delOriCnt := 0
	delDynCnt := 0
	delAllDynCnt := 0
	titleCnt := 0

	for _, item := range items {
		val := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if val.Creative.HasSearchDynamicTitle() {

			searchDynamicDocs := val.Titles
			dynamicDocsLength := len(searchDynamicDocs)
			deleteCnt := 0
			for _, title := range searchDynamicDocs {
				relation := title.Relation

				if relation.RelPredicted {
					statsd.TimeInMilliseconds("zplus_engine.relevance.dynamic_title.score", relation.RelationScore*relevanceBase)
				}

				titleCnt++
				if !relation.RelFsCorrect {
					noFsCnt++
				}
				if !relation.RelPredicted {
					noPredictCnt++
				}
				if relation.RelationScore == 0 {
					ZeroCnt++
				}
				if relation.RelPredicted && relation.RelationScore < score {

					delAllDynCnt++
					deleteCnt++
				}
			}
			if deleteCnt == dynamicDocsLength {

				delDynCnt++
			}
		} else {
			titleCnt++
			relation := val.OriginalTitle.Relation

			statsd.Increment("zplus_engine.relevance.origin_title.count")
			if relation.RelPredicted {

				statsd.TimeInMilliseconds("zplus_engine.relevance.origin_title.score", relation.RelationScore*relevanceBase)
			}
			if !relation.RelFsCorrect {
				noFsCnt++
			}
			if relation.RelationScore == 0 {
				ZeroCnt++
			}

			if relation.RelPredicted && relation.RelationScore < score {

				delOriCnt++
			}
		}
	}
	const prefix = "zplus_engine.relate_filter.stat"
	const sep = "."
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "noFsCnt"}, sep), float64(noFsCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "noPredictCnt"}, sep), float64(noPredictCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "ZeroCnt"}, sep), float64(ZeroCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "delOriCnt"}, sep), float64(delOriCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "delDynCnt"}, sep), float64(delDynCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "delAllDynCnt"}, sep), float64(delAllDynCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "titleCnt"}, sep), float64(titleCnt))
	statsd.TimeInMilliseconds(strings.Join([]string{prefix, "dynamic_title", "number"}, sep), float64(titleCnt))
}

const relevanceBase = 1e6
