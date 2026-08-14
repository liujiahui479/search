package predictor

import (
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
	"git.in.zhihu.com/one-rpc-go/thrift-plutus_adindex_thrift/plutus_adindex_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

func newPredictorTestRequest(channelID, zoneID int64) *model.FrameRequestContext {
	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(&modelContext.Context{
		ChannelID: channelID,
		ZoneID:    zoneID,
	})
	return requestCtx
}

func newPredictorTestItem(industryID int64, targetType string) *model.FrameItem {
	item := model.NewFrameItemData(newPredictorTestRequest(0, 0))
	item.SetBizItem(&modelItem.Item{
		Pandora: &plutusItem.Item{
			IndexAd: &plutus_adindex_thrift.Ad{
				IndustryID: industryID,
				TargetType: &targetType,
			},
		},
	})
	return item
}

func newPredictorTestDeepOCPMItem() *model.FrameItem {
	ocpcGoal := int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT)
	item := newPredictorTestItem(100010001, "")
	item.GetBizItem().OcpcStatus = plutusModel.OCPCStage2
	plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.BidType = plutusModel.BidTypeOCPM
	plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.OcpcGoal = &ocpcGoal
	return item
}
