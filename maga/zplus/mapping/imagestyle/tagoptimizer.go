package imagestyle

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/itemstatisticsdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type TagOptimizerLogic struct {
	*mapping.Paginator
}

func (l *TagOptimizerLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.optimizeTag
	return l, nil
}

func (l *TagOptimizerLogic) optimizeTag(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		if requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_imagese"] == "1" {

			tagCandidates := l.selectTag(ctx, item)
			if len(tagCandidates) > 0 {

				bizItem.GetBusiness().OptimalStyle.TagStyleToken = tagCandidates[0].token

				bizItem.GetBusiness().AlgNeedStyle.Tag = l.generateRedisHashMapKey(bizItem.GetBusiness().OptimalStyle.TagStyleToken)
			}
		} else {

			if len(bizItem.Creative.SearchCardTag) > 0 && bizItem.Creative.SearchCardTag[0] != "" {
				bizItem.GetBusiness().AlgNeedStyle.Tag = l.generateRedisHashMapKey(bizItem.Creative.SearchCardTag[0])
			}
		}

	}

	return items, nil
}

func (l *TagOptimizerLogic) buildTagCandidates(statisticsFeature map[string]int64, tagList []string) []imageCandidate {
	candidates := make([]imageCandidate, 0, len(tagList)+1)

	for _, tag := range tagList {
		tagKey := l.generateRedisHashMapKey(tag)
		view := statisticsFeature[itemstatisticsdb.GenerateTagViewKey(tagKey)]
		click := statisticsFeature[itemstatisticsdb.GenerateTagClickKey(tagKey)]
		sampledRate := SampleBetaCTR(view, click)

		candidates = append(candidates, imageCandidate{
			token:       tag,
			view:        view,
			click:       click,
			sampledRate: sampledRate,
		})
	}

	return candidates
}

func (l *TagOptimizerLogic) generateRedisHashMapKey(tag string) string {

	runes := []rune(tag)
	if len(runes) <= 2 {
		return tag
	}

	lastTwo := string(runes[len(runes)-2:])
	return lastTwo
}

func (l *TagOptimizerLogic) selectTag(ctx context.Context, item *model.FrameItem) []imageCandidate {

	bizItem := zplusItem.ZplusItem3(item)
	statisticsFeature := itemstatisticsdb.GetStatisticsFeature(ctx, item)
	tagList := bizItem.Creative.SearchCardTag

	statsd.Increment("zplus.tag.thompson_sampling.statistics.count")
	if statisticsFeature == nil {
		bizItem.GetBusiness().AlgNeedStyle.Tag = ""
		statsd.Increment("zplus.tag.thompson_sampling.no_statistics.count")
		return nil
	}

	if len(tagList) == 0 {
		return nil
	}

	candidates := l.buildTagCandidates(statisticsFeature, tagList)

	candidates = SortCandidates(candidates)

	return candidates
}
