package ecpminherit

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

func TestNewInheritLogic(t *testing.T) {
	logic := NewInheritLogic(
		"ecpm_inherit_test",
		map[string]string{
			"__itemListIn__":  "in",
			"__itemListOut__": "out",
		},
		WithGetNeedInheritItemsFunc(SearchGetNeedInheritItemsFunc),
	)

	bizItems1 := &modelItem.Item{
		CreativeID: 1,
		Pandora: &zplusItem.Item{
			Promotion: &promotion.Promotion{},
			Ranking: &zplusItem.RankingData{
				ECPM: 1.1,
			},
			Business: &zplusItem.BusinessData{},
		}}
	bizItems2 := &modelItem.Item{
		Pandora: &zplusItem.Item{
			Promotion: &promotion.Promotion{},
			Ranking: &zplusItem.RankingData{
				ECPM: 2.2,
			},
			Business: &zplusItem.BusinessData{
				IsPlantTree: true,
			},
		},
		CreativeID: 2,
	}
	bizItems3 := &modelItem.Item{
		Pandora: &zplusItem.Item{
			Promotion: &promotion.Promotion{},
			Ranking: &zplusItem.RankingData{
				ECPM: 3.3,
			},
			Business: &zplusItem.BusinessData{},
		},
		CreativeID: 3,
	}

	reqCtx := model.NewFrameRequestContext()
	bizCtx := &modelContext.Context{Pandora: &zplusContext.Context{
		Features: &zplusContext.FeatureSet{
			QueryInfo: &zplusContext.QueryInfo{
				DomainType: zplusContext.QueryDomainTypeHeadStrong,
			},
		},
		Internal: &zplusContext.InternalData{
			OriginalEcpms: []float64{1, 3, 4},
		},
	}}
	reqCtx.SetBizContext(bizCtx)

	newItem1 := model.NewFrameItemData(reqCtx)
	newItem1.SetBizItem(bizItems1)

	newItem2 := model.NewFrameItemData(reqCtx)
	newItem2.SetBizItem(bizItems2)

	newItem3 := model.NewFrameItemData(reqCtx)
	newItem3.SetBizItem(bizItems3)

	items := make([]*model.FrameItem, 0)
	items = append(items, []*model.FrameItem{newItem1, newItem2, newItem3}...)

	reqUser := model.NewFrameUserData()
	reqUser.SetBizUser(&modelUser.User{Pandora: &zplusUser.User{AbID: zplusUser.AbID{}}})
	newItems, _ := logic.do(context.Background(), reqCtx, reqUser, items)
	for idx, item := range newItems {
		if idx == 0 {
			assert.Equal(t, float64(1), zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.ECPM)
		} else if idx == 2 {
			assert.Equal(t, float64(3), zplusItem.ZplusItem2(item.GetBizItem().Pandora).Ranking.ECPM)
		}
	}

}
