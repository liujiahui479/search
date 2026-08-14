package newinstallretargetdb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

const keyFormat = "ad-effect:device:new-install:%s"

// @TYPE: user
type InstallPackageLogic struct {
	Redis redis.Client `inject:"redis"`
}

func (i *InstallPackageLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK {
		return nil
	}
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK = true
		return nil
	}

	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil || deviceInfo.OAID == "" {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK = true
		return nil
	}

	packages, err := i.getPackages(ctx, requestCtx.GetBizContext().Timestamp, deviceInfo.OAID)
	if err != nil {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK = true
		return nil
	}

	if len(packages) == 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.RequestNotOK = true
		return nil
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.PackageNameList = packages
	return nil
}

func (i *InstallPackageLogic) getPackages(ctx context.Context, now time.Time, oaid string) ([]string, error) {
	key := fmt.Sprintf(keyFormat, oaid)

	result, err := i.Redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(now.Add(-time.Hour*12).UnixMilli(), 10),
		Max: strconv.FormatInt(now.UnixMilli(), 10),
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		log.Errorf(ctx, "newinstallretarget: get install package error for oaid %s: %v", oaid, err)
		return nil, err
	}
	return result, nil
}
