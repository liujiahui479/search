package prerank

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

func TestPrerankEcpmLogic_ProcessMapping_CPCSearch(t *testing.T) {
	logic := &PrerankEcpmLogic{}
	assert.NoError(t, logic.Load(context.Background(), "prerank-ecpm", nil))

	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneSearch})

	frameItem := buildPrerankFrameItem(reqCtx, &zplusItem.Item{
		Promotion: &promotion.Promotion{
			SearchCostType:   promotion.CostTypeCPC,
			SearchBidPrice:   100,
			AdSearchBidPrice: 120,
		},
		Ranking: &zplusItem.RankingData{
			AlgFactor: &zplusItem.AlgFactor{
				BootFactor: 1.1,
				Ecpc:       1.2,
				WeightCoef: 1.3,
			},
		},
		Bill: &zplusItem.Billing{},
		Prediction: zplusItem.Prediction{
			PrerankCtr: 0.2,
		},
	}, 1, 11)

	assert.NoError(t, logic.ProcessMapping(context.Background(), reqCtx, nil, []*model.FrameItem{frameItem}))

	bizItem := zplusItem.ZplusItem3(frameItem)
	assert.InDelta(t, 24.0, bizItem.GetRanking().PrerankOriginalECpm, 1e-9)
	assert.Equal(t, 1.0, bizItem.GetRanking().AlgFactor.AlgorithmWeight)
	assert.Equal(t, 1.0, bizItem.GetRanking().AlgFactor.BudgetFactorValue)
}

func TestPrerankEcpmLogic_ProcessMapping_ValidViewUsesFinishAndGoalFactor(t *testing.T) {
	logic := &PrerankEcpmLogic{
		GoalFactorByValidView: 1.7,
	}
	assert.NoError(t, logic.Load(context.Background(), "prerank-ecpm", nil))

	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneSearch})

	frameItem := buildPrerankFrameItem(reqCtx, &zplusItem.Item{
		Promotion: &promotion.Promotion{
			SearchCostType:  promotion.CostTypeOCPX,
			SearchOcpxType:  int64(promotion.OcpxTypeOCPC),
			SearchOcpxPrice: 500,
			SearchOcpxGoal:  int64(businessAd.OcpxGoalEnum_VALID_VIEW),
		},
		Ranking: &zplusItem.RankingData{
			AlgFactor: &zplusItem.AlgFactor{
				OcpcBf:     1.5,
				BootFactor: 1.1,
				Ecpc:       1.2,
				WeightCoef: 1.3,
			},
		},
		Bill: &zplusItem.Billing{},
		Prediction: zplusItem.Prediction{
			PrerankCtr:    0.1,
			PrerankCvr:    0.3,
			PrerankFinish: 0.4,
		},
	}, 2, 22)

	assert.NoError(t, logic.ProcessMapping(context.Background(), reqCtx, nil, []*model.FrameItem{frameItem}))

	bizItem := zplusItem.ZplusItem3(frameItem)
	assert.InDelta(t, 20.0, bizItem.GetRanking().PrerankOriginalECpm, 1e-9)
	assert.InDelta(t, 0.4, bizItem.GetRanking().PrerankOcpxCvr, 1e-9)
}

func TestPrerankEcpmLogic_ProcessMapping_TopstoryClueUsesClueDvrAndPromotion(t *testing.T) {
	logic := &PrerankEcpmLogic{
		CluePromotion: 2.0,
	}
	assert.NoError(t, logic.Load(context.Background(), "prerank-ecpm", nil))

	reqCtx := model.NewFrameRequestContext()
	reqCtx.SetBizContext(&modelContext.Context{ZoneID: zone.AdZoneTopstory})

	frameItem := buildPrerankFrameItem(reqCtx, &zplusItem.Item{
		Promotion: &promotion.Promotion{
			CostType:  promotion.CostTypeOCPX,
			OcpxType:  int8(promotion.OcpxTypeOCPC),
			OcpxPrice: 1000,
			OcpxGoal:  int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION),
			BidPrice:  100,
		},
		Ranking: &zplusItem.RankingData{
			AlgFactor: &zplusItem.AlgFactor{
				OcpcBf:     1.5,
				BootFactor: 1.2,
				Ecpc:       1.1,
				WeightCoef: 1.3,
			},
		},
		Bill: &zplusItem.Billing{},
		Prediction: zplusItem.Prediction{
			PrerankCtr:     0.1,
			PrerankCvr:     0.05,
			PrerankDeepCvr: 0.05,
			PrerankClueDvr: 0.2,
		},
	}, 3, 33)

	assert.NoError(t, logic.ProcessMapping(context.Background(), reqCtx, nil, []*model.FrameItem{frameItem}))

	bizItem := zplusItem.ZplusItem3(frameItem)
	assert.InDelta(t, 20.0, bizItem.GetRanking().PrerankOriginalECpm, 1e-9)
	assert.InDelta(t, 0.2, bizItem.GetRanking().PrerankOcpxCvr, 1e-9)
}

func buildPrerankFrameItem(reqCtx *model.FrameRequestContext, bizItem *zplusItem.Item, creativeID int64, advertiserID int64) *model.FrameItem {
	frameItem := model.NewFrameItemData(reqCtx)
	frameItem.SetBizItem(&modelItem.Item{
		CreativeID: creativeID,
		UserID:     advertiserID,
		Pandora:    bizItem,
	})
	return frameItem
}
