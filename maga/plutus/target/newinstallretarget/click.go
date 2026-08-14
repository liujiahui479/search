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

// @TYPE: user
type NewInstallRetargetLogic struct {
	Redis redis.Client `inject:"redis"`
}

func (n *NewInstallRetargetLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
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

	bundleID := requestCtx.GetBizContext().BundleID
	if bundleID == "" {
		return nil
	}

	count, err := n.getClickCount(ctx, requestCtx.GetBizContext().Timestamp, deviceInfo.OAID, bundleID)
	if err != nil {
		return nil
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NewInstallRetargetData.Click = count
	return nil
}

func (n *NewInstallRetargetLogic) getClickCount(ctx context.Context, now time.Time, oaid, bundleID string) (int64, error) {
	key := fmt.Sprintf("new-install-click:%s:%s", oaid, bundleID)
	min := strconv.FormatInt(now.Add(-24*time.Hour).Unix(), 10)
	max := strconv.FormatInt(now.Unix(), 10)

	count, err := n.Redis.ZCount(ctx, key, min, max).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return 0, nil
		}
		log.Errorf(ctx, "newinstallretarget: get click count error for oaid %s bundleID %s: %v", oaid, bundleID, err)
		return 0, err
	}
	return count, nil
}
