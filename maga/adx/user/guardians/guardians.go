package guardians

import (
	"context"
	"time"

	"git.in.zhihu.com/Security-Platform/go-protos/guardians-go/gen-go/guardians_go_thrift"
	"github.com/spf13/cast"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: user
type Guardians struct {
	GuardiansService guardians_go_thrift.EventReceiveService `inject:"rpc_service"`
}

func (g *Guardians) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	if !modelZone.IsRewardZone(zoneID) {
		return nil
	}
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	bizCtx := requestCtx.GetBizContext()
	props := map[string]string{
		"smDeviceId":     pandoraContext.GuardiansParam["smDeviceId"],
		"runtimeId":      pandoraContext.GuardiansParam["runtimeId"],
		"deviceId":       pandoraContext.GuardiansParam["deviceId"],
		"sdid":           pandoraContext.GuardiansParam["sdid"],
		"encryptVersion": pandoraContext.GuardiansParam["encryptVersion"],
		"memberId":       cast.ToString(user.MemberId()),
		"created":        cast.ToString(time.Now().Unix()),
		"UA":             bizCtx.UserAgent,
		"appVersion":     bizCtx.ClientVersion,
		"refer":          bizCtx.Referer,
		"ip":             bizCtx.UserIP,
	}
	if bizCtx.PlatformType == modelContext.PlatformTypeIOS {
		props["platForm"] = "ios"
	} else if bizCtx.PlatformType == modelContext.PlatformTypeAndroid {
		props["platForm"] = "android"
	}
	eventParam := &guardians_go_thrift.GuardiansEventParam{
		EventType:  "rewardvideoad_click_entrance",
		EventProps: props,
	}
	resp, _ := g.GuardiansService.Receive(ctx, eventParam)
	if resp == nil {
		return nil
	}
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).RewardGuardians = resp.GetCode()
	return nil
}
