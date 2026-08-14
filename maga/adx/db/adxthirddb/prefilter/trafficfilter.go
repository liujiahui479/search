package filter

import (
	"context"
	"math/rand"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxtrafficcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func (t *ThirdPreRequestFilter) TrafficFilter(_ context.Context, _ *model.FrameRequestContext, _ *model.FrameUser, adxDsp *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (filtered bool, reason string) {
	param := &adxtrafficcontroldb.ControlParam{
		DspName:          adxDsp.Name,
		DspID:            adxDsp.ID,
		DealID:           strconv.FormatInt(adxOrder.DealID, 10),
		TrafficThreshold: adxOrder.TrafficCtrl,
	}
	ratio := t.TrafficControl.GetRatio(param)
	if ratio == 0 {
		return
	}

	if rand.Int63n(100) >= ratio {
		return true, TrafficControlFilter
	}
	return
}
