package rank

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type aRedisKV struct{}

func (r *aRedisKV) Get(ctx context.Context, key struct{}) (float64, error) {
	return 1, nil
}

func (r *aRedisKV) Set(ctx context.Context, key struct{}, v float64) error {
	return nil
}

func (r *aRedisKV) Del(ctx context.Context, key struct{}) error {
	return nil
}

type discountCofKV struct{}

func (r *discountCofKV) Get(ctx context.Context, key zplusUser.AbID) (float64, error) {
	return 1, nil
}

func (r *discountCofKV) Set(ctx context.Context, key zplusUser.AbID, v float64) error {
	return nil
}

func (r *discountCofKV) Del(ctx context.Context, key zplusUser.AbID) error {
	return nil
}

func TestRerankByScoreLogic_Filter(t *testing.T) {
	logic := NewRerankByScoreLogic(
		"rerank_logic_test",
		map[string]string{
			"a":               "a1",
			"__itemListIn__":  "in",
			"__itemListOut__": "out",
		},
	)

	logic2 := NewCalRankScoreLogic(
		"cal_rankscore_logic_test",
		map[string]string{
			"a":               "a1",
			"__itemListIn__":  "in",
			"__itemListOut__": "out",
		},
		new(aRedisKV),
		new(discountCofKV),
		RelationScoreRankScoreFactorFunc,
	)

	bizItems1 := &modelItem.Item{Pandora: &zplusItem.Item{
		Ranking: &zplusItem.RankingData{
			ECPM: float64(1),
		},
		Prediction: zplusItem.Prediction{
			Ctr: 0.1,
			Cvr: 0.1,
		},
		Title: &zplusItem.Title{
			Relation: &zplusItem.Relation{RelationScore: 0.1},
		},
		Business: &zplusItem.BusinessData{},
	}}
	bizItems2 := &modelItem.Item{Pandora: &zplusItem.Item{
		Ranking: &zplusItem.RankingData{
			ECPM: float64(2),
		},
		Prediction: zplusItem.Prediction{
			Ctr: 0.2,
			Cvr: 0.2,
		},
		Title: &zplusItem.Title{
			Relation: &zplusItem.Relation{RelationScore: 0.2},
		},
		Business: &zplusItem.BusinessData{
			IsPlantTree: true,
		},
	}}
	bizItems3 := &modelItem.Item{Pandora: &zplusItem.Item{
		Ranking: &zplusItem.RankingData{
			ECPM: float64(2),
		},
		Prediction: zplusItem.Prediction{
			Ctr: 0.2,
			Cvr: 0.2,
		},
		Title: &zplusItem.Title{
			Relation: &zplusItem.Relation{RelationScore: 0.2},
		},
		Business: &zplusItem.BusinessData{},
	}}
	bizItems4 := &modelItem.Item{Pandora: &zplusItem.Item{
		Ranking: &zplusItem.RankingData{
			ECPM: float64(4),
		},
		Prediction: zplusItem.Prediction{
			Ctr: 0.4,
			Cvr: 0.4,
		},
		Title: &zplusItem.Title{
			Relation: &zplusItem.Relation{RelationScore: 0.4},
		},
		Business: &zplusItem.BusinessData{},
	}}

	reqCtx := model.NewFrameRequestContext()
	bizCtx := &modelContext.Context{Pandora: &zplusContext.Context{
		Features: &zplusContext.FeatureSet{
			QueryInfo: &zplusContext.QueryInfo{
				DomainType: zplusContext.QueryDomainTypeHeadStrong,
			},
		},
	}}
	reqCtx.SetBizContext(bizCtx)

	newItem1 := model.NewFrameItemData(reqCtx)
	newItem1.SetBizItem(bizItems1)

	newItem2 := model.NewFrameItemData(reqCtx)
	newItem2.SetBizItem(bizItems2)

	newItem3 := model.NewFrameItemData(reqCtx)
	newItem3.SetBizItem(bizItems3)

	newItem4 := model.NewFrameItemData(reqCtx)
	newItem4.SetBizItem(bizItems4)

	items := make([]*model.FrameItem, 0)
	items = append(items, []*model.FrameItem{newItem1, newItem2, newItem3, newItem4}...)

	reqUser := model.NewFrameUserData()
	reqUser.SetBizUser(&modelUser.User{Pandora: &zplusUser.User{AbID: zplusUser.AbID{}}})

	resp, _ := logic2.Filter(context.Background(), reqCtx, reqUser, items)
	resp, _ = logic.Filter(context.Background(), reqCtx, reqUser, resp)

	for key, item := range resp {
		if key == 0 {
			assert.Equal(t, true, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Business.IsPlantTree)
			assert.Equal(t, 5.4, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.RankScore)
		}
		fmt.Printf("isPlantTree: %t, rankScore: %0.5f\n", zplusItem.ZplusItem2(item.GetBizItem().Pandora).Business.IsPlantTree, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.RankScore)
	}
}
