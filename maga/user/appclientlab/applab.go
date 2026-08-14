package appclientlab

import (
	"context"
	"fmt"

	"git.in.zhihu.com/data/zlab-proto/zlabpb"
	"git.in.zhihu.com/go/base/telemetry/log"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/adx/model"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: user
type APPClientLab struct {
	*model.FrameUserLogic

	Client       zlabpb.ABServiceClient `inject:"app_ab_service"`
	APPLalParams []string               `inject:"app_lab_params"`
}

func (a *APPClientLab) InitLogic(name string, config map[string]string) (any, error) {
	a.FrameUserLogic = model.NewFrameUserLogic(name, config)
	a.UserFunc = a.APPLab
	return a, nil
}

func (a *APPClientLab) APPLab(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if modelZone.IsDreamZone(requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	idInfo := &zlabpb.IDInfo{
		ClientId: user.GetBizUser().DeviceInfo.UDID,
		MemberId: uint64(user.MemberId()),
	}
	res, err := a.Client.GetParams(ctx, &zlabpb.BatchParamRequest{
		IdInfo: idInfo,
		Params: a.APPLalParams,
	})
	if err != nil {
		log.Errorf(ctx, "app lab get params error: %v", err)
		return nil
	}
	if res == nil {
		return nil
	}
	for key, param := range res.Params {
		key = fmt.Sprintf("app_lab:%s", key)
		requestCtx.GetCommonContext().PutAbMap(key, param.Value)
	}
	return nil
}
