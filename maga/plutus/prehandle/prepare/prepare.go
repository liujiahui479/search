package prepare

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

// @TYPE: user
type ContextPrepare struct {
	*model.FrameUserLogic
}

func (cp *ContextPrepare) InitLogic(name string, config map[string]string) (any, error) {
	cp.FrameUserLogic = model.NewFrameUserLogic(name, config)
	cp.UserFunc = cp.do
	return cp, nil
}

func (cp *ContextPrepare) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	cp.freq(requestCtx, user)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.Valid = cp.mobileRTAValid(requestCtx)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag = cp.getEcpmCalExpFlag(requestCtx)
	return nil
}

func (cp *ContextPrepare) freq(requestCtx *model.FrameRequestContext, user *model.FrameUser) {
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FrequencyType = cp.freqType(requestCtx, user)
}

func (cp *ContextPrepare) freqType(requestCtx *model.FrameRequestContext, _ *model.FrameUser) int64 {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneFloatCorner:
		return plutusContext.FrequencyType777
	case modelZone.AdZoneZhiMengFeed:
		return plutusContext.FrequencyTypeFeed
	case modelZone.AdZoneWebHomeRectangle,
		modelZone.AdZoneWebHomeFollowRectangle,
		modelZone.AdZoneWebContentRectangle,
		modelZone.AdZoneWebContentFollowRectangle,
		modelZone.AdZoneFeed,
		modelZone.AdZoneWebQuestionFeed,
		modelZone.AdZoneWebArticleRight,
		modelZone.AdZoneWebArticleSearch,
		modelZone.AdZoneWebAnswerFeed,
		modelZone.AdZoneWebArticleBottom:
		return plutusContext.FrequencyTypePC
	default:
		return plutusContext.FrequencyType26Q2
	}
}

func (cp *ContextPrepare) mobileRTAValid(requestCtx *model.FrameRequestContext) bool {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneNuwa:
		return requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_mb"] == "1"
	default:
		return requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_mb"] == "1"
	}
}

func (cp *ContextPrepare) getEcpmCalExpFlag(requestCtx *model.FrameRequestContext) string {

	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed, modelZone.AdZoneNuwa:
		return requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_ecpmcal"]
	default:
		return requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_ecpmcal"]
	}
}
