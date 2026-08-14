package rta

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/rta/contract"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/cafe/config"

	"github.com/chenyanchen/db"
)

// @TYPE: mapping
type RTALogic struct {
	RTAConfig db.KV[int64, *rtadb.RTAInfo] `inject:"rtaConfigKV"`
	Rdb       redis.Client                 `inject:"rtaRedis"`

	handler *Handler
}

func (r *RTALogic) Load(_ context.Context, _ string, _ map[string]string) error {
	r.handler = NewHandler(r.Rdb)
	return nil
}

func (r *RTALogic) ProcessMapping(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	items []*model.FrameItem,
) error {
	if config.GetStringByNamespace("application", "is_open_rta", "0") == "0" {
		return nil
	}
	if r.handler == nil || len(items) == 0 {
		return nil
	}

	did, didType := r.getDeviceInfo(requestCtx, user)
	now := requestCtx.GetBizContext().Timestamp

	param := &contract.HandleParam{
		Items:         items,
		RequestZone:   requestCtx.GetBizContext().ZoneID,
		CurrentTime:   now,
		Platform:      r.toHandlePlatform(user.GetBizUser().DeviceInfo.PlatformOS),
		Did:           did,
		DidType:       didType,
		RequestID:     zplusContext.ZplusContext3(requestCtx).RequestID,
		LoginUserID:   int64(user.MemberId()),
		Ip:            requestCtx.GetBizContext().UserIP,
		ClientVersion: requestCtx.GetBizContext().ClientVersion,
		Gender:        int64(user.GetBizUser().Gender),
		Age:           user.GetBizUser().Age,
	}

	r.handler.Do(ctx, param, r.RTAConfig)
	return nil
}

func (r *RTALogic) toHandlePlatform(platformType int64) int {
	switch platformType {
	case 1:
		return contract.PlatformTypeIOS
	case 2:
		return contract.PlatformTypeAndroid
	case 3:
		return contract.PlatformTypeMacosx
	case 4:
		return contract.PlatformTypeWindows
	default:
		return contract.PlatformTypeDefault
	}
}

func (r *RTALogic) getDeviceInfo(requestCtx *model.FrameRequestContext, user *model.FrameUser) (string, contract.DidType) {
	bizUser := user.GetBizUser()
	if bizUser.DeviceInfo == nil {
		return "", contract.DidTypeDefault
	}
	if bizUser.DeviceInfo.IDFA != "" {
		return bizUser.DeviceInfo.IDFA, contract.DidTypeIDFA
	}
	if bizUser.DeviceInfo.IMEI != "" {
		return bizUser.DeviceInfo.IMEI, contract.DidTypeIMEI
	}
	if bizUser.DeviceInfo.AndroidID != "" {
		return bizUser.DeviceInfo.AndroidID, contract.DidTypeAndroidID
	}
	if bizUser.DeviceInfo.OAID != "" {
		return bizUser.DeviceInfo.OAID, contract.DidTypeOAID
	}
	if len(bizUser.DeviceInfo.CAIDs) > 0 && bizUser.DeviceInfo.CAIDs[0] != nil {
		return bizUser.DeviceInfo.CAIDs[0].Caid, contract.DidTypeCAID
	}
	return "", contract.DidTypeDefault
}
