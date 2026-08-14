package labprepare

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: user
type LabPrepare struct {
	*user.Logger
}

func (r *LabPrepare) InitLogic(name string, config map[string]string) (any, error) {
	r.Logger = user.NewLogger(name, config)
	r.LogFunc = r.LabPrepare
	return r, nil
}

func (r *LabPrepare) LabPrepare(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	appAB := r.AppLab(requestCtx)
	for key, val := range appAB {
		requestCtx.GetBizContext().Headers[key] = val
	}
	if user.GetBizUser().UserFrequency != "" {
		requestCtx.GetBizContext().Headers["user_rfdcm_frequency"] = user.GetBizUser().UserFrequency
	}
	return nil
}

func (r *LabPrepare) AppLab(requestCtx *model.FrameRequestContext) map[string]string {
	result := map[string]string{}
	abMap := requestCtx.GetCommonContext().AbMap()
	if len(requestCtx.GetCommonContext().AbMap()) == 0 {
		return result
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneID != int64(adzone.AdZoneID_ADZONE_APP_FEED) && !adxModel.IsNext(zoneID) {
		return result
	}
	for key, val := range abMap {
		switch key {
		case adxModel.NegativeFeedback:
			result["rm_negfeedback_pn"] = val
		case adxModel.Socialize:
			result["rm_socialize"] = val
		}
	}
	return result
}
