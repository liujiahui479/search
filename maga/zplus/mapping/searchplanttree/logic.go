package searchplanttree

import (
	"context"
	"slices"
	"sort"
	"strconv"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type Logic struct {
	*mapping.Paginator
	AllowIndustryIdsKV db.KV[string, []int64]
	EcpmThresholdKV    db.KV[string, float64]
}

func NewLogic(
	name string,
	config map[string]string,
	allowIndustryIdsKV db.KV[string, []int64],
	ecpmThreholdKV db.KV[string, float64],
) *Logic {
	logic := &Logic{
		Paginator:          mapping.NewPaginator(name, config),
		AllowIndustryIdsKV: allowIndustryIdsKV,
		EcpmThresholdKV:    ecpmThreholdKV,
	}
	logic.Func = logic.do

	return logic
}

func (l *Logic) InitLogic(name string, config map[string]string) (any, error) {
	var err error
	l.AllowIndustryIdsKV, err = genericdb.NewApolloKV("application", genericdb.ParseAsJSON[[]int64])
	if err != nil {
		return nil, err
	}

	l.EcpmThresholdKV, err = genericdb.NewApolloKV("application", genericdb.ParseAsJSON[float64])
	if err != nil {
		return nil, err
	}

	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.do
	return l, nil
}

func (l *Logic) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if !l.isPlantTreeReq(requestCtx) {
		return items, nil
	}

	return l.markPlantTreeItem(ctx, items), nil
}

func (l *Logic) isPlantTreeReq(requestCtx *model.FrameRequestContext) bool {
	val, ok := requestCtx.GetBizContext().Headers[headerIsPlantTreeReq]
	if !ok {
		return false
	}

	return val == plantTreeReqVal
}

func (l *Logic) markPlantTreeItem(ctx context.Context, items []*model.FrameItem) []*model.FrameItem {
	top := l.findTopNEcpmItems(ctx, items, maxPlantTreeCount)
	for _, c := range top {
		bizItem := zplusItem.ZplusItem3(items[c.idx])
		bizItem.GetBusiness().IsPlantTree = true
		bizItem.GetRanking().ECPM = c.ecpm
	}
	return items
}

type plantTreeCand struct {
	idx  int
	ecpm float64
}

func (l *Logic) findTopNEcpmItems(ctx context.Context, items []*model.FrameItem, n int) []plantTreeCand {
	if n <= 0 {
		return nil
	}
	allowedIndustryIDs, err := l.AllowIndustryIdsKV.Get(ctx, apolloPtIndustryIDs)
	if err != nil {
		return nil
	}
	minEcpm, err := l.EcpmThresholdKV.Get(ctx, apolloPtMinEcpm)
	if err != nil {
		return nil
	}

	var cands []plantTreeCand
	for idx, item := range items {
		bizItem := zplusItem.ZplusItem3(item)

		bizItem.GetRanking().PremiumECPM = bizItem.GetRanking().ECPM
		bizItem.GetBill().PremiumBidPrice = bizItem.GetBill().BidPrice
		premCoe := l.getPremiumCoef(item)
		if premCoe > defaultPremiumCoefficient {
			bizItem.GetRanking().PremiumECPM = bizItem.GetRanking().ECPM * premCoe
			bizItem.GetBill().PremiumBidPrice = bizItem.GetBill().BidPrice * premCoe
		}

		if idx <= 0 {
			continue
		}

		if !l.checkItem(item, allowedIndustryIDs, minEcpm) {
			continue
		}

		cands = append(cands, plantTreeCand{idx: idx, ecpm: bizItem.GetRanking().PremiumECPM})
	}

	sort.Slice(cands, func(i, j int) bool {
		if cands[i].ecpm != cands[j].ecpm {
			return cands[i].ecpm > cands[j].ecpm
		}
		return cands[i].idx < cands[j].idx
	})
	if len(cands) > n {
		cands = cands[:n]
	}
	return cands
}

func (l *Logic) checkItem(item *model.FrameItem, allowedIndustryIDs []int64, minEcpm float64) bool {
	bizItem := zplusItem.ZplusItem3(item)

	if bizItem.GetBusiness().SearchMatchKeyword == nil {
		return false
	}

	if !slices.Contains(allowedIndustryIDs, bizItem.Promotion.UserIndustryID) {
		return false
	}

	if !l.checkContentLevel(item) {
		return false
	}

	if !l.checkEcpm(item, minEcpm) {
		return false
	}

	return true
}

func (l *Logic) checkContentLevel(item *model.FrameItem) bool {
	level, err := strconv.Atoi(zplusItem.ZplusItem3(item).Content.Level)
	if err != nil {
		return false
	}
	return level >= minContentLevel
}

func (l *Logic) checkEcpm(item *model.FrameItem, minEcpm float64) bool {

	if !zplusItem.ZplusItem3(item).Creative.IsBuySearchKeywordCreative() {
		return false
	}

	return zplusItem.ZplusItem3(item).GetRanking().PremiumECPM >= minEcpm
}

func (l *Logic) getPremiumCoef(item *model.FrameItem) float64 {
	bizItem := zplusItem.ZplusItem3(item)
	var coef float64 = defaultPremiumCoefficient
	if bizItem.GetBusiness().SearchMatchKeyword != nil && bizItem.GetBusiness().SearchMatchKeyword.GetPremiumCoefficient() >= defaultPremiumCoefficient {
		coef = bizItem.GetBusiness().SearchMatchKeyword.GetPremiumCoefficient()
	}

	return coef
}
