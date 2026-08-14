package userbrush

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/chenyanchen/db"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	defaultBrushExpire       = 86400
	adZoneAppFeedBrushExpire = 7200
)

// @TYPE: user
type UserBrush struct {
	*user.Logger

	ZhiHuAdZoneKV db.KV[int64, *adxModel.ZhiHuAdZone] `inject:"zhihu_ad_zone_kv"`
	BrushRDB      redis.Client                        `inject:"redis"`
}

func (u *UserBrush) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = user.NewLogger(name, config)
	u.LogFunc = u.UserBrushNum
	return u, nil
}

func (u *UserBrush) parseBrushBidFloorConfig(value string) (map[string][]*brushBidFloorConfig, error) {
	var data map[string][]*brushBidFloorConfig
	err := json.Unmarshal([]byte(value), &data)
	return data, err
}

func (u *UserBrush) UserBrushNum(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	pandoraCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraCtx.ZhihuAdZone == nil || pandoraCtx.ZhihuAdZone.Strategy <= 0 {
		return nil
	}
	modelCtx := requestCtx.GetBizContext()
	userID := user.GetBizUser().UserTrackID
	if user.MemberId() > 0 {
		userID = strconv.FormatInt(user.MemberId(), 10)
	}
	brushExpire := int64(defaultBrushExpire)
	if requestCtx.GetBizContext().ZoneID == int64(adzone.AdZoneID_ADZONE_APP_FEED) {
		brushExpire = adZoneAppFeedBrushExpire
	}
	if modelCtx.StartType == modelContext.StartTypeCold {
		modelCtx.UserBrushNum = 1
		go u.setAndExpire(context.Background(), userID, modelCtx.ZoneID, brushExpire)
		return nil
	}
	requestCtx.GetBizContext().UserBrushNum = u.incrAndSetExpire(ctx, userID, modelCtx.ZoneID, brushExpire)
	return nil
}

func (u *UserBrush) setAndExpire(ctx context.Context, userID string, zoneID, brushExpire int64) {
	key := fmt.Sprintf("ads:user_brush_num:%s:%d", userID, zoneID)
	res, err := u.BrushRDB.SetEX(ctx, key, 1, time.Duration(brushExpire)*time.Second).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(context.Background(), "setAndExpire() SET %s 1 EXPIRE %d failure: %s,%s", key, brushExpire, res, err)
	}
}

func (u *UserBrush) incrAndSetExpire(ctx context.Context, userID string, zoneID, brushExpire int64) int64 {
	key := fmt.Sprintf("ads:user_brush_num:%s:%d", userID, zoneID)
	num, err := u.BrushRDB.Incr(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(context.Background(), "incrAndSetExpire() INCR %s failure: %s", key, err)
		num = 0
	}
	if err = u.BrushRDB.Expire(ctx, key, time.Duration(brushExpire)*time.Second).Err(); err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(context.Background(), "incrAndSetExpire() EXPIRE %s %d failure: %d,%s", key, brushExpire, num, err)
	}
	return num
}
