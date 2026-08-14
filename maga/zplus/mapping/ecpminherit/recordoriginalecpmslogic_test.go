package ecpminherit

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

func TestNewRecordOriginalEcpmsLogic(t *testing.T) {
	logic := NewRecordOriginalEcpmsLogic(
		"record_original_ecpm_test",
		map[string]string{
			"__itemListIn__":  "in",
			"__itemListOut__": "out",
		},
		WithGetNeedInheritItemsFunc(SearchGetNeedInheritItemsFunc),
	)

	bizItems1 := &modelItem.Item{
		CreativeID: 1,
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: 1,
			},
			Promotion: &promotion.Promotion{},
			Business:  &zplusItem.BusinessData{},
		}}
	bizItems2 := &modelItem.Item{
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: 2,
			},
			Business: &zplusItem.BusinessData{
				IsPlantTree: true,
			},
			Promotion: &promotion.Promotion{},
		},
		CreativeID: 2,
	}

	bizItems3 := &modelItem.Item{
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: 3,
			},
			Promotion: &promotion.Promotion{},
			Business:  &zplusItem.BusinessData{},
		},
		CreativeID: 3,
	}
	bizItems4 := &modelItem.Item{
		Pandora: &zplusItem.Item{
			Ranking: &zplusItem.RankingData{
				ECPM: 4,
			},
			Promotion: &promotion.Promotion{},
			Business:  &zplusItem.BusinessData{},
		},
		CreativeID: 4,
	}

	reqCtx := model.NewFrameRequestContext()
	bizCtx := &modelContext.Context{Pandora: &zplusContext.Context{
		Features: &zplusContext.FeatureSet{
			QueryInfo: &zplusContext.QueryInfo{
				DomainType: zplusContext.QueryDomainTypeHeadStrong,
			},
		},
		Internal: &zplusContext.InternalData{
			LowEcpmItems: make(map[macro.ContentUnit]struct{}, 10),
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
	_, _ = logic.do(context.Background(), reqCtx, reqUser, items)
	assert.Equal(t, []float64{1, 3, 4}, zplusContext.ZplusContext2(reqCtx.GetBizContext().Pandora).Internal.OriginalEcpms)
}
