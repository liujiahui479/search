package hourclick

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/redis"

	"github.com/spf13/cast"
)

type HourClickData struct {
	HourClick       map[int64]int64 `json:"hour_click"`
	HourAttrClick   map[int64]int64 `json:"hour_attr_click"`
	SecondAttrClick map[int64]int64 `json:"second_attr_click"`
}

type HourClickLogic struct {
	*mapping.Paginator

	RedisClient redis.Client     `inject:"redis"`
	Ray         *tokendb.MysqlKV `inject:"tokenKV"`
}

func (hc *HourClickLogic) InitLogic(name string, config map[string]string) (any, error) {
	hc.Paginator = mapping.NewPaginator(name, config)
	hc.Func = hc.do
	return hc, nil
}

func (hc *HourClickLogic) do(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	userIDs := hc.getUserID(requestCtx, items)
	if len(userIDs) == 0 {
		return items, nil
	}

	hourClickData, err := hc.MGetHourClickData(ctx, requestCtx, userIDs)
	if err != nil {
		return nil, err
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HourClick = hourClickData.HourClick
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HourAttrClick = hourClickData.HourAttrClick
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SecondAttrClick = hourClickData.SecondAttrClick
	return items, nil
}

func (hc *HourClickLogic) getUserID(requestCtx *model.FrameRequestContext, items []*model.FrameItem) []int64 {
	hourClickConfig := hc.Ray.HourClick()
	if len(hourClickConfig) == 0 {
		return nil
	}
	userIDMap := make(map[int64]struct{}, len(items))
	for _, item := range items {
		userIDMap[item.GetBizItem().UserID] = struct{}{}
	}

	for _, item := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsRecall {
		userIDMap[item.GetBizItem().UserID] = struct{}{}
	}

	userIDs := make([]int64, 0, len(hourClickConfig))
	for userID := range userIDMap {
		if _, ok := hourClickConfig[userID]; ok {
			userIDs = append(userIDs, userID)
		}
	}
	return userIDs
}

func (hc *HourClickLogic) getHourClickKeys(ctx context.Context, requestCtx *model.FrameRequestContext, userIDs []int64) []string {
	keys := make([]string, 0, len(userIDs))
	hourDate := requestCtx.GetBizContext().Timestamp.Format("2006010215")

	for _, id := range userIDs {
		keys = append(keys, fmt.Sprintf("ad-effect:click:advertiser:%s:%d", hourDate, id))
	}
	return keys
}

func (hc *HourClickLogic) getHourAttrClickKeys(ctx context.Context, requestCtx *model.FrameRequestContext, userIDs []int64) []string {
	keys := make([]string, 0, len(userIDs))
	hourDate := requestCtx.GetBizContext().Timestamp.Format("2006010215")

	for _, id := range userIDs {
		keys = append(keys, fmt.Sprintf("ad-effect:click:advertiser:zone:attr_zone:%s:%d", hourDate, id))
	}
	return keys
}

func (hc *HourClickLogic) getSecondAttrClickKeys(ctx context.Context, requestCtx *model.FrameRequestContext, userIDs []int64) []string {
	keys := make([]string, 0, len(userIDs))
	secondDate := requestCtx.GetBizContext().Timestamp.Format("20060102150405")

	for _, id := range userIDs {
		keys = append(keys, fmt.Sprintf("ad-effect:click:advertiser:zone:attr_zone:%s:%d", secondDate, id))
	}
	return keys
}

func (hc *HourClickLogic) MGetHourClickData(ctx context.Context, requestCtx *model.FrameRequestContext, userIDs []int64) (*HourClickData, error) {
	hourClickKeys := hc.getHourClickKeys(ctx, requestCtx, userIDs)
	hourAttrClickKeys := hc.getHourAttrClickKeys(ctx, requestCtx, userIDs)
	secondAttrClickKeys := hc.getSecondAttrClickKeys(ctx, requestCtx, userIDs)

	pipe := hc.RedisClient.Pipeline()
	hourClickCmd := pipe.MGet(ctx, hourClickKeys...)
	hourAttrClickCmd := pipe.MGet(ctx, hourAttrClickKeys...)
	secondAttrClickCmd := pipe.MGet(ctx, secondAttrClickKeys...)

	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}

	hourClickValues, err := hourClickCmd.Result()
	if err != nil {
		return nil, err
	}
	hourAttrClickValues, err := hourAttrClickCmd.Result()
	if err != nil {
		return nil, err
	}
	secondAttrClickValues, err := secondAttrClickCmd.Result()
	if err != nil {
		return nil, err
	}

	return &HourClickData{
		HourClick:       hc.buildClickMap(userIDs, hourClickValues),
		HourAttrClick:   hc.buildClickMap(userIDs, hourAttrClickValues),
		SecondAttrClick: hc.buildClickMap(userIDs, secondAttrClickValues),
	}, nil
}

func (hc *HourClickLogic) buildClickMap(userIDs []int64, values []interface{}) map[int64]int64 {
	if len(values) != len(userIDs) {
		return nil
	}
	result := make(map[int64]int64, len(userIDs))
	for i, value := range values {
		result[userIDs[i]] = cast.ToInt64(value)
	}
	return result
}
