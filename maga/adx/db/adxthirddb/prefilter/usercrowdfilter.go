package filter

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/usercrowddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

var crowd = map[int64]string{
	27937369511236: "5760398",
	28219738415816: "5760399",
}

func (t *ThirdPreRequestFilter) UserCrowdFilter(ctx context.Context, _ *model.FrameRequestContext, user *model.FrameUser, _ *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (filtered bool, err string) {
	crowdID, ok := crowd[adxOrder.DealID]
	if !ok {
		return
	}
	isInCrowd, _ := t.DmpUserCrowd.Get(ctx, usercrowddb.Key{
		MemberID: user.MemberId(),
		CrowdID:  crowdID,
	})
	if isInCrowd {
		return
	}
	return true, CrowdFilter
}
