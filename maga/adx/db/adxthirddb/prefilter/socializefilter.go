package filter

import (
	"context"
	"slices"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
)

func (t *ThirdPreRequestFilter) SocializeFilter(_ context.Context, requestContext *model.FrameRequestContext, _ *model.FrameUser, dsp *adxdsp.AdxDsp, order *adxorder.AdxOrder) (filtered bool, reason string) {

	if dsp.System != adxdsp.SystemGlory && order.GetSaleType() != adxorder.SaleTypePD {
		return
	}
	modelCtx := requestContext.GetBizContext()

	if adzone.AdZoneID(modelCtx.ZoneID) != adzone.AdZoneID_ADZONE_APP_FEED {
		return
	}

	if !version.Compare(modelCtx.ClientVersion, "10.45.0") {
		return
	}

	exp := requestContext.GetCommonContext().AbMap()[adxModel.Socialize]

	exps := config.GetStringArray("socialize_exp", ",", []string{})
	if !slices.Contains(exps, exp) {
		return
	}
	return true, SocializeFilter
}
