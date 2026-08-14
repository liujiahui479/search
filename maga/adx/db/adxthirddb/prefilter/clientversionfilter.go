package filter

import (
	"context"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

func (t *ThirdPreRequestFilter) ClientVersionFilter(_ context.Context, requestContext *model.FrameRequestContext, _ *model.FrameUser, _ *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (filtered bool, reason string) {
	modelCtx := requestContext.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if len(adxCtx.FlowType) > 0 {
		return
	}

	if requestContext.GetBizContext().ZoneID == modelZone.AdZoneMobileQABottom {
		return
	}
	if modelCtx.ClientVersion == "" {
		return true, ClientVersionFilter
	}
	if adxOrder.DspID == adxdsp.DspIDKuaiShou {
		if !version.Compare(modelCtx.ClientVersion, "10.66.0") {
			return true, ClientVersionFilterPlatform
		}
	}
	iosVersion, androidVersion := adxOrder.Info.GetFilterVersions()
	switch modelCtx.PlatformType {
	case modelContext.PlatformTypeIOS:
		if !version.Compare(modelCtx.ClientVersion, iosVersion) {
			return true, ClientVersionFilterPlatform
		}
	case modelContext.PlatformTypeAndroid:
		if !version.Compare(modelCtx.ClientVersion, androidVersion) {
			return true, ClientVersionFilterPlatform
		}
	}
	return
}
