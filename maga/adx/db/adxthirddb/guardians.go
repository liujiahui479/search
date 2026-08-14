package adxthirddb

import (
	"context"
	"strings"
	"time"

	"git.in.zhihu.com/Security-Platform/go-protos/guardians-go/gen-go/guardians_go_thrift"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"
)

const (
	guardiansEventTypeZhiHuTrafficRtb = "zhihu_traffic_rtb"
)

func (a *AdxThird) needThirdGuardians(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) bool {
	if thirdInfo.AdxDsp.ID == adxdsp.DspIDKuaiShou {
		return true
	}
	return false
}

func (a *AdxThird) needFilterThirdGuardians(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) bool {
	return a.needThirdGuardians(ctx, requestCtx, user, thirdInfo) && adxContext.AdxContext(requestCtx.GetBizContext().Pandora).ThirdGuardians == "1000"
}

func (a *AdxThird) ThirdGuardians(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)

	adxCtx.ThirdGuardiansOnce.Do(func() {
		resp, err := a.GuardiansService.Receive(ctx, &guardians_go_thrift.GuardiansEventParam{
			EventType:  guardiansEventTypeZhiHuTrafficRtb,
			EventProps: a.getGuardiansEventProps(ctx, requestCtx, user, thirdInfo),
		})
		if err != nil {
			log.Errorf(ctx, "GuardiansService.Receive error: %v", err)
			return
		}
		adxCtx.ThirdGuardians = resp.GetCode()
	})
}

func (a *AdxThird) getGuardiansEventProps(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, thirdInfo *third.ThirdInfo) map[string]string {
	pandoraContext := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	bizCtx := requestCtx.GetBizContext()
	props := map[string]string{
		"smDeviceId":  pandoraContext.GuardiansParam["smDeviceId"],
		"runtimeId":   pandoraContext.GuardiansParam["runtimeId"],
		"deviceId":    pandoraContext.GuardiansParam["deviceId"],
		"clientId":    user.ClientId(),
		"memberId":    cast.ToString(user.MemberId()),
		"created":     cast.ToString(time.Now().Unix()),
		"UA":          bizCtx.UserAgent,
		"appVersion":  bizCtx.ClientVersion,
		"refer":       bizCtx.Referer,
		"ip":          bizCtx.UserIP,
		"talentid":    "",
		"appid":       "",
		"wsmDeviceId": "",
	}
	if bizCtx.PlatformType == modelContext.PlatformTypeIOS {
		props["platForm"] = "ios"
	} else if bizCtx.PlatformType == modelContext.PlatformTypeAndroid {
		props["platForm"] = "android"
	}

	if pandoraContext.GuardiansParam["pkg"] != "" {
		props["pkg"] = pandoraContext.GuardiansParam["pkg"]
	} else {
		if bizCtx.UserAgent != "" {
			uaInfos := strings.Split(bizCtx.UserAgent, "/")
			if strings.HasPrefix(bizCtx.UserAgent, "osee") {
				props["pkg"] = "com.zhihu.ios"
			} else if strings.HasPrefix(bizCtx.UserAgent, "com") {
				props["pkg"] = uaInfos[0]
			}
		}
	}

	return props
}
