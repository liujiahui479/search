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

func TestByEcpmLogic_Filter(t *testing.T) {
	logic := NewByEcpmLogic(
		"rank_byecpm_logic_test",
		map[string]string{
			"a":               "a1",
			"__itemListIn__":  "in",
			"__itemListOut__": "out",
		},
	)

	bizItems1 := &modelItem.Item{
		CreativeID: 1,
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: float64(1),
			},
			Business: &zplusItem.BusinessData{},
		},
	}

	bizItems2 := &modelItem.Item{
		CreativeID: 2,
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: float64(2),
			},
			Business: &zplusItem.BusinessData{
				IsPlantTree: true,
			},
		},
	}

	bizItems3 := &modelItem.Item{
		CreativeID: 3,
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: float64(2),
			},
			Business: &zplusItem.BusinessData{},
		},
	}

	bizItems4 := &modelItem.Item{
		CreativeID: 4,
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: float64(4),
			},
			Business: &zplusItem.BusinessData{},
		},
	}

	reqCtx := model.NewFrameRequestContext()
	bizCtx := &modelContext.Context{
		Pandora: &zplusContext.Context{
			Features: &zplusContext.FeatureSet{
				QueryInfo: &zplusContext.QueryInfo{
					DomainType: zplusContext.QueryDomainTypeHeadStrong,
				},
			},
		},
	}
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

	resp, _ := logic.Filter(context.Background(), reqCtx, reqUser, items)
	for key, item := range resp {
		if key == 0 {
			assert.True(t, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Business.IsPlantTree)
			assert.Equal(t, float64(2), zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.ECPM)
			assert.Equal(t, int64(2), item.GetBizItem().CreativeID)
		}
		fmt.Printf("creativeID: %d, ecpm: %0.2f\n", item.GetBizItem().CreativeID, zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.ECPM)
	}
}
