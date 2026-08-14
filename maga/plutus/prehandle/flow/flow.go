package flow

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/prehandle"
)

type FlowPreHandler struct {
	*prehandle.TelemetryPreparer
	defaultPreHandlers []preHandler
	preHandlers        map[int64][]preHandler
}

func (f *FlowPreHandler) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryPreparer = prehandle.NewTelemetryPreparer(name, config)
	f.defaultPreHandlers = []preHandler{preZone, android5, harmonyVersion}
	f.preHandlers = map[int64][]preHandler{
		modelZone.AdZoneAppCommentsCard:       {ios4631},
		modelZone.AdZoneAppSearchPage:         {searchWord33, searchAndroid511, searchLocation10},
		modelZone.AdZoneAppBlackVideo:         {blackVideo},
		modelZone.AdZoneShortContainerAnswer:  {shortContainer},
		modelZone.AdZoneShortContainerArticle: {shortContainer},
		modelZone.AdZoneZhiMengFeed:           {zmMediaType},
	}
	f.TelemetryPreparerFunc = f.realFillUser
	f.MergeUserFunc = f.merge
	f.SetChooseKeyFunc(f.chooseKey)
	return f, nil
}

func (f *FlowPreHandler) realFillUser(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) (bool, error) {
	filterReason := OK
	defer func() {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NoAd = filterReason
	}()
	preHandlers := f.defaultPreHandlers
	preHandlers = append(preHandlers, f.preHandlers[requestCtx.GetBizContext().ZoneID]...)
	for _, ph := range preHandlers {
		if ok, reason := ph(ctx, requestCtx); !ok {
			filterReason = reason
			return false, nil
		}
	}

	return true, nil
}

func (f *FlowPreHandler) merge(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	res bool,
) error {
	plutusModel.SetIsBlockTraffic(ctx, user, !res)
	return nil
}

func (f *FlowPreHandler) chooseKey(ctx context.Context, param *model.FrameworkContext) string {
	user, _ := param.RequestContext.GetCommonContext().GetLogicData(model.FrameUserKey).(*model.FrameUser)
	selectBool := plutusModel.GetIsBlockTraffic(ctx, user)
	if selectBool {
		return "isBlockTraffic"
	} else {
		return "notBlockTraffic"
	}
}
