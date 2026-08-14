package relBiddingFactor

import (
	"context"
	"fmt"
	"math"
	"sort"

	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

const (
	rerankStatsdCheckItemsCount = 7
	rerankByMulScoreStatsd      = "zplus-engine.rerank_by_mul_score.%s.relbidding_%s.count"
)

type RelBiddingLogic struct {
	*filter.TelemetryFilter

	RelAvgKV          db.KV[int64, float64] `inject:"RelBiddingAvgKV"`
	MinFactor         float64               `inject:"MinRelBiddingFactor"`
	MaxFactor         float64               `inject:"MaxRelBiddingFactor"`
	HeadRelThresh1    float64               `inject:"HeadRelThresh1"`
	HeadRelThresh2    float64               `inject:"HeadRelThresh2"`
	HeadEcpmThresh1   float64               `inject:"HeadEcpmThresh1"`
	HeadEcpmThresh2   float64               `inject:"HeadEcpmThresh2"`
	CommonRelThresh1  float64               `inject:"CommonRelThresh1"`
	CommonRelThresh2  float64               `inject:"CommonRelThresh2"`
	CommonEcpmThresh1 float64               `inject:"CommonEcpmThresh1"`
	CommonEcpmThresh2 float64               `inject:"CommonEcpmThresh2"`
	OriginalEcpm      bool                  `inject:"OriginalEcpm"`
}

func New(name string, config map[string]string, relAvgKV db.KV[int64, float64], min float64, max float64,
	headRelThresh1 float64, headRelThresh2 float64, headEcpmThresh1 float64, headEcpmThresh2 float64,
	commonRelThresh1 float64, commonRelThresh2 float64, commonEcpmThresh1 float64, commonEcpmThresh2 float64, originalEcpm bool,
) *RelBiddingLogic {
	res := &RelBiddingLogic{
		TelemetryFilter:   filter.NewTelemetryFilter(name, config),
		RelAvgKV:          relAvgKV,
		MinFactor:         min,
		MaxFactor:         max,
		HeadRelThresh1:    headRelThresh1,
		HeadRelThresh2:    headRelThresh2,
		HeadEcpmThresh1:   headEcpmThresh1,
		HeadEcpmThresh2:   headEcpmThresh2,
		CommonRelThresh1:  commonRelThresh1,
		CommonRelThresh2:  commonRelThresh2,
		CommonEcpmThresh1: commonEcpmThresh1,
		CommonEcpmThresh2: commonEcpmThresh2,
		OriginalEcpm:      originalEcpm,
	}
	res.TelemetryFilterFunc = res.Filter
	return res
}

func (r *RelBiddingLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	r.TelemetryFilterFunc = r.Filter
	return r, nil
}

func (r *RelBiddingLogic) Filter(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	if r.OriginalEcpm {
		return items, nil
	}

	r.getRelBiddingFactor(ctx, requestCtx, user, items)

	queryInfo := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo
	if queryInfo.IsHeadStrong() {
		r.calStrongRankscore(ctx, requestCtx, user, items, r.HeadRelThresh1, r.HeadRelThresh2, r.HeadEcpmThresh1, r.HeadEcpmThresh2)
	} else if queryInfo.IsCommonStrong() {
		r.calStrongRankscore(ctx, requestCtx, user, items, r.CommonRelThresh1, r.CommonRelThresh2, r.CommonEcpmThresh1, r.CommonEcpmThresh2)
	} else {
		r.calRerankRankScore(ctx, requestCtx, user, items)
	}
	return items, nil
}

func (r *RelBiddingLogic) calRerankRankScore(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	var maxRankScore float64
	plantTreeIdxs := make([]int, 0, 2)
	for key, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		bizItem.GetRanking().RankScore = bizItem.GetRanking().ECPM
		if bizItem.GetBusiness().IsPlantTree {
			plantTreeIdxs = append(plantTreeIdxs, key)
			continue
		}

		rankScore := bizItem.GetRanking().ECPM * bizItem.GetRanking().AlgFactor.RelBiddingFactor
		bizItem.GetRanking().RankScore = rankScore
		bizItem.GetRanking().ECPM = rankScore
		if rankScore > maxRankScore {
			maxRankScore = rankScore
		}
	}

	for i, idx := range plantTreeIdxs {
		delta := float64(len(plantTreeIdxs) - i)
		zplusItem.ZplusItem3(items[idx]).GetRanking().RankScore = maxRankScore + delta
		zplusItem.ZplusItem3(items[idx]).GetRanking().ECPM = maxRankScore + delta
	}

	plantTreeList, commonItemList := filter.SplitItemsByPlatTree(items)

	sort.Sort(filter.OrderByECPMDesc(commonItemList))
	return append(plantTreeList, commonItemList...), nil
}

func (r *RelBiddingLogic) calStrongRankscore(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem,
	relThresh1 float64, relThresh2 float64, ecpmThresh1 float64, ecpmThresh2 float64,
) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	plantTreeList, commonItemList := filter.SplitItemsByPlatTree(items)

	if commonRerankItemList, err := r.rankItemsByRelEcpm(ctx, requestCtx, user, commonItemList, relThresh1, relThresh2, ecpmThresh1, ecpmThresh2); err == nil {
		return append(plantTreeList, commonRerankItemList...), nil
	}
	return append(plantTreeList, commonItemList...), nil
}

func (r *RelBiddingLogic) getRelBiddingFactor(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		key := item.GetBizItem().CreativeID
		bizItem.GetRanking().AlgFactor.RelBiddingFactor = 1.0

		avg, err := r.RelAvgKV.Get(ctx, key)
		if err != nil {
			log.Errorf(ctx, "Error getting avg for key %v: %v", key, err)
			continue
		}

		if avg == 0 {
			log.Errorf(ctx, "Average value for key %v is zero, skipping calculation", key)
			continue
		}

		if bizItem.Title == nil || bizItem.Title.Relation == nil {
			log.Errorf(ctx, "Title or Relation is nil for creativeId %v, skipping", key)
			continue
		}

		if bizItem.Title.Relation.RelationScore > 0 {
			relFactor := bizItem.Title.Relation.RelationScore / avg
			relFactor = math.Max(r.MinFactor, math.Min(r.MaxFactor, relFactor))
			bizItem.GetRanking().AlgFactor.RelBiddingFactor = relFactor
		}
	}

	return items, nil
}

func (r *RelBiddingLogic) stasdRerankSuccess(
	originalCreatives []int64,
	items []*model.FrameItem,
	relBiddingExpVal string,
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
		statsd.Increment(fmt.Sprintf(rerankByMulScoreStatsd, "success", relBiddingExpVal))
	}
}

func (r *RelBiddingLogic) rankItemsByRelEcpm(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, relThresh1 float64, relThresh2 float64, ecpmThresh1 float64, ecpmThresh2 float64) ([]*model.FrameItem, error) {

	if len(items) == 0 {
		return items, nil
	}
	partStrong := make([]*model.FrameItem, 0, len(items))
	partMedium := make([]*model.FrameItem, 0, len(items))
	partWeak := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		relScore := bizItem.Title.Relation.RelationScore
		ecpm := bizItem.GetRanking().ECPM
		if relScore >= relThresh1 && ecpm >= ecpmThresh1 {
			partStrong = append(partStrong, item)
		} else if relScore >= relThresh2 && ecpm >= ecpmThresh2 {
			partMedium = append(partMedium, item)
		} else {
			partWeak = append(partWeak, item)
		}
	}

	sort.Sort(filter.OrderByECPMDesc(partStrong))
	sort.Sort(filter.OrderByECPMDesc(partMedium))
	sort.Sort(filter.OrderByECPMDesc(partWeak))
	result := append(partStrong, partMedium...)
	result = append(result, partWeak...)
	return result, nil
}
