package oneid

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/one-rpc-go/thrift-user_prod/user_prod_thrift/one_user_id"
)

// @TYPE: user
type OneID struct {
	*target.Logger

	OneIDClient *one_user_id.OneUserIDServiceClient `inject:"one_id_client"`
}

func (od *OneID) InitLogic(name string, config map[string]string) (any, error) {
	od.Logger = target.NewLogger(name, config)
	od.LogFunc = od.fetch
	return od, nil
}

func (od *OneID) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() != 0 {
		return nil
	}
	if !zone.IsMIconZone(requestCtx.GetBizContext().ZoneID) {
		return nil
	}

	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil {
		return nil
	}
	if deviceInfo.OAID == "" && deviceInfo.OAIDMd5 == "" && deviceInfo.IDFA == "" && deviceInfo.IDFAMd5 == "" {
		return nil
	}

	resp, e := od.getOneID(ctx, deviceInfo)
	if e != nil {
		log.Errorf(ctx, "oneid fetch error [%s]", e.Error())
		return nil
	}
	if resp == nil {
		log.Error(ctx, "oneid fetch nil")
		return nil
	}
	if resp.IsSetMemberid() {
		user.SetMemberId(resp.GetMemberid())
	}
	return nil
}

func (od *OneID) getOneID(ctx context.Context, deviceInfo *user.DeviceInfo) (*one_user_id.DeviceOneIDResp, error) {
	return od.OneIDClient.GetOrCreateDeviceOneID(ctx, &one_user_id.GetOneUserIDParam{
		Oaid:    od.emptyNil(deviceInfo.OAID),
		OaidMd5: od.emptyNil(deviceInfo.OAIDMd5),
		Idfa:    od.emptyNil(deviceInfo.IDFA),
		IdfaMd5: od.emptyNil(deviceInfo.IDFAMd5),
	})
}

func (od *OneID) emptyNil(str string) *string {
	if str == "" {
		return nil
	}
	return &str
}
