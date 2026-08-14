package similarfreqfilter

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

// @TYPE: filter
type SimilarFreqFilter struct {
	*filter.TelemetryFilter

	Redis redis.Client `inject:"rdb"`
}

func (s *SimilarFreqFilter) InitLogic(name string, config map[string]string) (any, error) {
	s.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	s.TelemetryFilterFunc = s.Filter
	return s, nil
}

func (s *SimilarFreqFilter) Filter(ctx context.Context, reqCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adxCtx := adxContext.AdxContext(reqCtx.GetBizContext().Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	if reqCtx.GetBizContext().ZoneID != modelZone.AdZoneAppFeed && reqCtx.GetBizContext().ZoneID != modelZone.AdZoneAppFollowFeed {
		return items, nil
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !adxIt.IsFilter() || adxIt.IsGloryPDB() {
			continue
		}
		if adxIt.AdxOrder.GetSaleType() != adxorder.SaleTypeRTB {
			continue
		}
		similarID := adxIt.GetThirdSimilarID()
		if similarID == "1" {
			continue
		}
		if similarID == "" {
			adxIt.Reason = adxItem.ThirdSimilarFreq
			continue
		}
		key := fmt.Sprintf("third:similar_freq:%s:%s", s.getUserID(user), similarID)
		count, err := s.Redis.Get(ctx, key).Int64()
		if err == nil && count > 0 {
			adxIt.Reason = adxItem.ThirdSimilarFreq
			continue
		}
	}
	return items, nil
}

func (s *SimilarFreqFilter) getUserID(user *model.FrameUser) string {
	if user.MemberId() > 0 {
		return fmt.Sprintf("%d", user.MemberId())
	}
	if user.GetBizUser().UserTrackID != "" {
		return user.GetBizUser().UserTrackID
	}
	return ""
}
