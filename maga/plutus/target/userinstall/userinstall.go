package userinstall

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: user
type UserInstallLogic struct {
	Redis redis.Client `inject:"redis"`
}

func (u *UserInstallLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return nil
	}

	deviceInfo := user.GetBizUser().DeviceInfo
	if deviceInfo == nil || deviceInfo.OAID == "" {
		return nil
	}

	installMap, err := u.getFromRedis(ctx, requestCtx, deviceInfo.OAID)
	if err != nil {
		log.Errorf(ctx, "userinstall: get converted products error for oaid %s: %v", deviceInfo.OAID, err)
		return nil
	}

	ocpxInstallMap := make(map[int64][]int64, len(installMap))
	for eventType, uuids := range installMap {
		goal, ok := eventTpyeOcpxGoal[eventType]
		if !ok {
			continue
		}
		ocpxInstallMap[goal] = append(ocpxInstallMap[goal], uuids...)
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ConvList = ocpxInstallMap
	return nil
}

func (u *UserInstallLogic) getFromRedis(ctx context.Context, requestCtx *model.FrameRequestContext, oaid string) (map[string][]int64, error) {
	ts := requestCtx.GetBizContext().Timestamp
	key := fmt.Sprintf("ad-effect:device-conversion-zset:%s", oaid)
	result, err := u.Redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(ts.AddDate(0, 0, -15).UnixMilli(), 10),
		Max: strconv.FormatInt(ts.UnixMilli(), 10),
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}

	installMap := make(map[string][]int64, len(result))
	for _, member := range result {
		parts := strings.SplitN(member, "|", 2)
		if len(parts) != 2 {
			log.Errorf(ctx, "userinstall: invalid member format [%s], expect UUID|type", member)
			continue
		}
		productUUID, err := strconv.ParseInt(parts[1], 10, 64)
		if err != nil {
			log.Errorf(ctx, "userinstall: parse product uuid [%s] error: %v", parts[0], err)
			continue
		}
		installMap[parts[0]] = append(installMap[parts[0]], productUUID)
	}
	return installMap, nil
}
