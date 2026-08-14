package frequency

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"

	"github.com/spf13/cast"
)

type freqViewInfo struct {
	zoneID         int64
	productUID     int64
	productNewUUID int64
	timestamp      int64
	creativeID     int64
	userID         int64
	source         string
}

// @TYPE: user
type FrequencyView5311Logic struct {
	*target.Logger

	RedisClient redis.Client `inject:"redis"`
}

func (c *FrequencyView5311Logic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.frequency
	return c, nil
}

func (c *FrequencyView5311Logic) frequency(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	if config.GetInt("deliver_view_switch", 0) != 1 {
		return nil
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if len(pandoraCtx.Deliver.Config) == 0 {
		return nil
	}

	memberID := user.MemberId()
	if memberID == 0 {
		pandoraCtx.Deliver.UserViewData5311 = map[int64][]int64{}
	}

	var viewList map[string]int64
	var err error

	if viewList, err = c.getRedisViewData(ctx, requestCtx, memberID); err != nil {
		log.Errorf(ctx, "frequency:view5311: get redis view data error: %s", err.Error())
		return nil
	}

	pandoraCtx.Deliver.UserViewData5311 = map[int64][]int64{}

	if len(viewList) == 0 {
		return nil
	}

	viewData := c.parseView5311(viewList)

	if len(viewData) == 0 {
		return nil
	}

	userData := c.get5311Data(ctx, requestCtx, user, viewData)
	pandoraCtx.Deliver.UserViewData5311 = userData
	return nil
}

func (c *FrequencyView5311Logic) getRedisViewData(ctx context.Context, requestCtx *model.FrameRequestContext, memberID int64) (map[string]int64, error) {
	key := redisFrequencyViewPrex + ":" + cast.ToString(memberID)
	min := (requestCtx.GetBizContext().Timestamp.Unix() - 86400) * 1000
	result, e := c.RedisClient.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min: strconv.FormatInt(min, 10),
		Max: "+inf",
	}).Result()

	if e != nil && !errors.Is(e, redis.Nil) {
		return nil, fmt.Errorf("target:frequency:view,%w", e)
	}

	if len(result) == 0 {
		return nil, nil
	}
	data := make(map[string]int64, len(result))
	for _, val := range result {
		data[cast.ToString(val.Member)] = cast.ToInt64(val.Score)
	}
	return data, nil
}

func (c *FrequencyView5311Logic) parseView5311(viewList map[string]int64) []*freqViewInfo {
	viewData := make([]*freqViewInfo, 0, len(viewList))
	for vl, ms := range viewList {
		if vd := c.parseViewInfo5311(vl, ms); vd != nil {
			viewData = append(viewData, vd)
		}
	}
	return viewData
}

const (
	len2 = 2
	len3 = 3
	len4 = 4
)

func (c *FrequencyView5311Logic) parseViewInfo5311(viewInfo string, timeMS int64) *freqViewInfo {
	b := strings.Split(viewInfo, "|")
	if len(b) == 0 {
		return nil
	}
	if len(b) < len2 {
		return &freqViewInfo{
			userID:    cast.ToInt64(b[0]),
			timestamp: timeMS / 1000,
		}
	}

	userID, err := strconv.ParseInt(b[0], 10, 64)
	if err != nil || userID == 0 {
		return nil
	}

	var productUID int64
	if len(b) >= len3 {
		if productUID, err = strconv.ParseInt(b[2], 10, 64); err != nil || productUID == 0 {
			return nil
		}
	}

	var productNewUUID int64
	if len(b) >= len4 {
		if productNewUUID, err = strconv.ParseInt(b[3], 10, 64); err != nil {
			return nil
		}
	}
	return &freqViewInfo{
		userID:         userID,
		timestamp:      timeMS / text.N1K,
		productUID:     productUID,
		productNewUUID: productNewUUID,
		source:         viewInfo,
	}
}

//nolint:unparam
func (c *FrequencyView5311Logic) get5311Data(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, viewData []*freqViewInfo) map[int64][]int64 {
	return c.getUserFreq5311(ctx, requestCtx, user, viewData)
}

func (c *FrequencyView5311Logic) getUserFreq5311(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, viewData []*freqViewInfo) map[int64][]int64 {
	minTimestamp := requestCtx.GetBizContext().Timestamp.Add(-text.T24H).Unix()

	userFreq := make(map[int64][]int64, len(viewData))
	for _, viewInfo := range viewData {
		userFreq[viewInfo.userID] = append(userFreq[viewInfo.userID], viewInfo.timestamp)
	}

	go func() {
		key := redisFrequencyViewPrex + ":" + strconv.FormatInt(plutusModel.GetMemberID(ctx, user), 10)
		//nolint:contextcheck
		_ = c.RedisClient.ZRemRangeByScore(context.Background(), key, "0", strconv.FormatInt(minTimestamp*1000, 10))
	}()
	return userFreq
}
