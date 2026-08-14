package ocpxgoalfilter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

type OcpxGoalFilter struct{}

func (f *OcpxGoalFilter) ProcessFilter(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) ([]*model.FrameItem, error) {
	zoneID := requestCtx.GetBizContext().ZoneID
	result := make([]*model.FrameItem, 0, len(items))

	for _, item := range items {
		pt := zplusItem.ZplusItem3(item).Promotion
		if pt.GetOcpxGoal(zoneID) == int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION) {
			continue
		}
		result = append(result, item)
	}

	return result, nil
}
