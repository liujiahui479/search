package rankinginfo

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

// @TYPE: feature_builder
type SetRankingCtrBias struct{}

func (l *SetRankingCtrBias) Load(_ context.Context, _ string, _ map[string]string) error {
	return nil
}

func (l *SetRankingCtrBias) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	for _, frameItem := range items {
		item := zplusItem.ZplusItem3(frameItem)
		if item == nil || item.Promotion == nil {
			continue
		}

		ocpxGoal := item.Promotion.GetOcpxGoal(zoneID)
		if item.Promotion.EcpcStatus == 2 || ocpxGoal == int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION) {
			if item.Prediction.ClueDeepCvr > 0 {
				item.Prediction.DeepCvr = item.Prediction.ClueDeepCvr
			}
		} else {

		}

		if ocpxGoal == int64(businessAd.OcpxGoalEnum_VALID_VIEW) {
			item.Prediction.Cvr = item.Prediction.ValidRead
		}
		if ocpxGoal == int64(businessAd.OcpxGoalEnum_INTERACTIVE) {
			item.Prediction.Cvr = item.Prediction.PosInteraction
		}
	}
	return nil
}
