package uservip

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/one-rpc-go/thrift-user_core/user_core_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-user_core/user_core_thrift/app_extension"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const expiresAt = 172800

// @TYPE: user
type UserVIP struct {
	*user.Logger

	UserVIPRedis    redis.Client                 `inject:"redis"`
	UserCoreService user_core_thrift.UserService `inject:"rpc_service"`
}

func (u *UserVIP) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = user.NewLogger(name, config)
	u.LogFunc = u.UserVIP
	return u, nil
}

func (u *UserVIP) UserVIP(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	if adxModel.IsDreamZone(requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	userCoreResult := u.getUserCore(ctx, user.MemberId())
	if userCoreResult == nil {
		vipTypeRedis := u.getVipFromRedis(ctx, user.MemberId())
		if vipTypeRedis != nil {
			user.GetBizUser().VIPType = vipTypeRedis
		}
		statsd.Increment("ad-assigner-tower.user_vip.rpc_fail")
		return nil
	}
	if userCoreResult.GetAppData() == nil || userCoreResult.GetAppData().GetZhihu() == nil || userCoreResult.GetAppData().GetZhihu().GetZhihuVip() == nil {
		statsd.Increment("ad-assigner-tower.user_vip.app_data_empty")
		return nil
	}
	expires, vipType := u.constructVipFromUserCore(userCoreResult.GetAppData().GetZhihu().GetZhihuVip())
	if vipType == nil {
		return nil
	}
	user.GetBizUser().VIPType = vipType
	if typeconv.ToValue(vipType) == modelUser.VIPTypeSVIP {
		go u.writeSVIP(context.Background(), expires, user.MemberId())
	}
	return nil
}

func (u *UserVIP) getUserCore(ctx context.Context, memberID int64) *user_core_thrift.User {
	param := &user_core_thrift.BatchGetUserParam{
		Ids: typeconv.ToPointer([]int64{memberID}),
		WithFields: &[]string{
			user_core_thrift.AppExtensionZhihuVipField,
		},
	}
	res, err := u.UserCoreService.BatchGetUser(ctx, param)
	if err != nil || len(res) == 0 {
		return nil
	}
	return res[0]
}

func (u *UserVIP) getVipFromRedis(ctx context.Context, memberID int64) *modelUser.VIPType {
	res, err := u.UserVIPRedis.Get(ctx, fmt.Sprintf("svip:%d", memberID)).Int64()
	if errors.Is(err, redis.Nil) {
		statsd.Increment(fmt.Sprintf("%s.process.svip.not_sure", zae.Service()))
		return nil
	}
	if err != nil {
		statsd.Increment(fmt.Sprintf("%s.process.svip.not_sure", zae.Service()))
		log.Errorf(ctx, "get svip from redis err: %s", err)
		return nil
	}
	if res <= time.Now().Unix() {
		return nil
	}
	return typeconv.ToPointer(modelUser.VIPTypeSVIP)
}

func (u *UserVIP) constructVipFromUserCore(info *app_extension.ZhihuVip) (*int64, *modelUser.VIPType) {
	if !info.GetIsVip() {
		statsd.Increment("ad-assigner-tower.user_vip.not_vip")
		return nil, nil
	}
	if !info.IsSetVipType() {
		return info.ExpiresAt, typeconv.ToPointer(modelUser.VIPTypeUnKnown)
	}
	var vipType *modelUser.VIPType
	switch info.GetVipType() {
	case app_extension.VipType_VIP:
		vipType = typeconv.ToPointer(modelUser.VIPTypeVIP)
	case app_extension.VipType_SVIP:
		vipType = typeconv.ToPointer(modelUser.VIPTypeSVIP)
	default:
		vipType = typeconv.ToPointer(modelUser.VIPTypeUnKnown)
	}
	return info.ExpiresAt, vipType
}

func (u *UserVIP) writeSVIP(ctx context.Context, expires *int64, memberID int64) {
	var value int64
	if expires != nil {
		value = *expires
	} else {
		value = time.Now().Unix() + expiresAt
	}
	key := fmt.Sprintf("svip:%d", memberID)
	u.UserVIPRedis.SetEX(ctx, key, strconv.FormatInt(value, 10), time.Duration(expiresAt)*time.Second)
}
