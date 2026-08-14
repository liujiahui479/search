package userclose

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	redisProductCloseAllPrex  = "ad-effect:close-all:pdi"
	redisCreativeClickAllPrex = "ad-effect:click:creative"
	redisNegativeUserPrex     = "ad-effect:negative-all"
)

type UserCloseLogic struct {
	*target.Logger
	Rdb redis.Client `inject:"redis"`
}

func (c *UserCloseLogic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.close
	return c, nil
}

//nolint:nilerr
func (c *UserCloseLogic) close(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	zoneID := requestCtx.GetBizContext().ZoneID
	if zone.IsNuwaFamily(zoneID) {
		return nil
	}

	keys := c.getKeys(requestCtx, user)
	res, err := c.Rdb.MGet(ctx, keys...).Result()
	if err != nil || len(res) != len(keys) {
		return nil
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	now := requestCtx.GetBizContext().Timestamp.Unix()

	pandoraCtx.ProductClose = make(map[int64]int64)
	pandoraCtx.NegativeFeedbackProductClose = make(map[int64]int64)
	pandoraCtx.CreativeClick = make(map[int64]int64)
	pandoraCtx.CreativeClose = make(map[int64]int64)

	for i, key := range keys {
		if res[i] == nil {
			continue
		}
		value, ok := res[i].(string)
		if !ok || value == "" {
			continue
		}
		switch {
		case strings.HasPrefix(key, redisProductCloseAllPrex):
			pandoraCtx.ProductClose = c.parseValue(ctx, value)
		case strings.HasPrefix(key, redisCreativeClickAllPrex):
			pandoraCtx.CreativeClick = c.parseValue(ctx, value)
		case strings.HasPrefix(key, redisNegativeUserPrex):
			ret := c.parseNegativeInfo(ctx, value)
			if ret == nil {
				continue
			}
			c.negativeInfo(ctx, pandoraCtx, ret, now, key)
		}
	}

	return nil
}

func (c *UserCloseLogic) negativeInfo(ctx context.Context, pandoraCtx *plutusContext.Context, closeData *plutusContext.NegativeFeedbackData, now int64, key string) {

	originalProductSize := len(closeData.Product)
	originalDisinclineSize := len(closeData.Disincline)
	originalCreativeSize := len(closeData.Creative)

	creativeClose := c.constructNegativeFeedbackClose(now, MonthSeconds*3, closeData.Creative)
	closeData.Creative = creativeClose
	pandoraCtx.CreativeClose = creativeClose

	productClose := c.constructNegativeFeedbackClose(now, ThreeWeeksSeconds, closeData.Product)
	closeData.Product = productClose
	pandoraCtx.NegativeFeedbackProductClose = productClose

	disinclineSet, cleanedDisincline := c.constructDisinclineProductClose(now, closeData.Disincline)
	closeData.Disincline = cleanedDisincline
	pandoraCtx.DisinclineProductClose = disinclineSet
	pandoraCtx.Irrelevant = closeData.Irrelevant

	if len(closeData.Product) < originalProductSize || len(closeData.Disincline) < originalDisinclineSize || len(closeData.Creative) < originalCreativeSize {
		_ = ants.Submit(func() {
			c.updateNegativeFeedbackDataInRedis(ctx, closeData, key)
		})
	}
}

func (c *UserCloseLogic) updateNegativeFeedbackDataInRedis(ctx context.Context, data *plutusContext.NegativeFeedbackData, key string) {

	updatedData, err := json.Marshal(data)
	if err != nil {
		log.Errorf(ctx, "Failed to marshal negative feedback data, key: %s, error: %s", key, err.Error())
		return
	}

	if err = c.Rdb.Set(ctx, key, string(updatedData), time.Duration(MonthSeconds)*time.Second).Err(); err != nil {
		log.Errorf(ctx, "Failed to update negative feedback data in redis, key: %s, error: %s", key, err.Error())
	}
}

func (c *UserCloseLogic) constructNegativeFeedbackClose(now, day int64, data map[int64]int64) map[int64]int64 {
	if len(data) == 0 {
		data = map[int64]int64{}
		return data
	}

	for pid, expire := range data {
		if now-expire >= day {
			delete(data, pid)
		}
	}
	return data
}

func (c *UserCloseLogic) getKeys(requestCtx *model.FrameRequestContext, user *model.FrameUser) []string {
	var member string
	memberID := user.MemberId()
	userTrackID := plutusUser.PlutusUser(user.GetBizUser().Pandora).UserTrackID
	oneID := plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID

	if memberID > 0 {
		member = strconv.FormatInt(memberID, 10)
	} else if oneID > 0 {
		member = strconv.FormatInt(oneID, 10)
	} else if userTrackID != "" {
		member = userTrackID
	}

	keys := make([]string, 4)
	keys = append(keys, redisCreativeClickAllPrex+":"+member)

	if zone.IsNegFeedbackZones(requestCtx.GetBizContext().ZoneID) {
		keys = append(keys, redisNegativeUserPrex+":"+member)
	} else if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		keys = append(keys, redisProductCloseAllPrex+":"+member)
	}
	return keys
}

func (c *UserCloseLogic) parseValue(ctx context.Context, value string) map[int64]int64 {
	ret := make(map[int64]int64)
	if e := json.Unmarshal([]byte(value), &ret); e != nil {
		log.Errorf(ctx, "CloseTarget unmarshal error: %s", e.Error())
	}
	return ret
}

func (c *UserCloseLogic) parseNegativeInfo(ctx context.Context, value string) *plutusContext.NegativeFeedbackData {
	var ret *plutusContext.NegativeFeedbackData
	if e := json.Unmarshal([]byte(value), &ret); e != nil {
		log.Errorf(ctx, "CloseTarget unmarshal val: %s error: %s", value, e.Error())
		return nil
	}
	return ret
}

func (c *UserCloseLogic) constructDisinclineProductClose(now int64, dpc map[int64]*plutusContext.NegativeDisincline) (map[int64]struct{}, map[int64]*plutusContext.NegativeDisincline) {
	result := make(map[int64]struct{}, len(dpc))
	data := make(map[int64]*plutusContext.NegativeDisincline, len(dpc))
	for k, v := range dpc {
		var expire int64
		switch v.Counter {
		case Click0, Click1:
			expire = WeekSeconds
		case Click2:
			expire = HalfMonthSeconds
		default:
			expire = MonthSeconds
		}
		if now-v.LastFeedbackTime >= expire {
			continue
		}
		data[k] = v
		result[k] = struct{}{}
	}
	return result, data
}
