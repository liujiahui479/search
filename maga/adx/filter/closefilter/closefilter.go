package closefilter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/panjf2000/ants/v2"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	rtbClosePrefixKey           = "ad-effect:close:adx:%s"
	adxNegativeFeedbackCreative = "third-negative-feedback-%d:%s:%s"
	adxNegativeFeedbackDeal     = "third-negative-feedback-deal-%d:%d:%s"
)

const monthSeconds int64 = 86400 * 30

// @TYPE: filter
type CloseFilter struct {
	*filter.TelemetryFilter

	Redis redis.Client `inject:"rdb"`
}

func (c *CloseFilter) InitLogic(name string, config map[string]string) (any, error) {
	c.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	c.TelemetryFilterFunc = c.Filter
	return c, nil
}

func (c *CloseFilter) Filter(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	modelCtx := reqCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	zoneID := modelCtx.ZoneID
	if adzone.AdZoneID(zoneID) == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return items, nil
	}
	userID := c.getUserID(user)
	key := fmt.Sprintf(rtbClosePrefixKey, userID)
	closed, _ := c.getJSONKeyWithEx(ctx, key)
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !pandoraItem.IsFilter() || pandoraItem.IsGloryPDB() || pandoraItem.AdxOrder == nil {
			continue
		}
		creative := pandoraItem.Creatives[0]
		if creative.ThirdCreativeID == nil || typeconv.ToValue(creative.ThirdCreativeID) == "" {
			pandoraItem.Reason = adxItem.ThirdNoCreativeID
			continue
		}
		k := fmt.Sprintf("%d:%d:%s", pandoraItem.AdxDsp.ID, pandoraItem.AdxOrder.DealID, typeconv.ToValue(creative.ThirdCreativeID))
		if _, found := closed[k]; found {
			pandoraItem.Reason = adxItem.ThirdClose
			continue
		}
		if c.thirdNegativeFilter(ctx, reqCtx, pandoraItem, zoneID, userID) {
			pandoraItem.Reason = adxItem.ThirdNegativeFeedback
		}
	}
	return items, nil
}

func (c *CloseFilter) thirdNegativeFilter(ctx context.Context, reqCtx *model.FrameRequestContext, pandoraItem *adxItem.Item, adZoneID int64, userID string) bool {
	if adzone.AdZoneID(adZoneID) != adzone.AdZoneID_ADZONE_APP_FEED && !adxModel.IsNext(adZoneID) && !c.isNegFeedbackExpZones(reqCtx) {
		return false
	}
	key := fmt.Sprintf(adxNegativeFeedbackCreative, pandoraItem.AdxDsp.ID, typeconv.ToValue(pandoraItem.Creatives[0].ThirdCreativeID), userID)
	dealKey := fmt.Sprintf(adxNegativeFeedbackDeal, pandoraItem.AdxDsp.ID, pandoraItem.AdxOrder.DealID, userID)
	r, _ := c.Redis.Get(ctx, key).Int64()
	if r > 0 {
		return true
	}
	if dealKey != "" {
		r, _ = c.Redis.Get(ctx, dealKey).Int64()
	}
	return r > 0
}

func (c *CloseFilter) getUserID(user *model.FrameUser) string {
	if user.MemberId() > 0 {
		return fmt.Sprintf("%d", user.MemberId())
	}
	if user.GetBizUser().UserTrackID != "" {
		return user.GetBizUser().UserTrackID
	}
	return ""
}

func (c *CloseFilter) getJSONKeyWithEx(ctx context.Context, key string) (result map[string]int64, err error) {
	timestamp := time.Now().Unix()
	result = map[string]int64{}
	var res string
	res, err = c.Redis.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		err = nil
	}
	if err != nil {
		return result, err
	}
	if res == "" {
		return result, err
	}
	if err = json.Unmarshal([]byte(res), &result); err != nil {
		return result, err
	}

	timeout := monthSeconds / 2
	hasExpiredData := false
	for k, v := range result {
		if timestamp-v > timeout {
			delete(result, k)
			hasExpiredData = true
		}
	}

	if hasExpiredData {
		_ = ants.Submit(func() {
			cleanedData, _ := json.Marshal(result)
			c.Redis.Set(ctx, key, string(cleanedData), time.Duration(timeout)*time.Second)
		})
	}

	return result, err
}

func (c *CloseFilter) isNegFeedbackExpZones(reqCtx *model.FrameRequestContext) bool {
	return adxModel.IsNegFeedbackExpZones(reqCtx.GetBizContext().ZoneID)
}
