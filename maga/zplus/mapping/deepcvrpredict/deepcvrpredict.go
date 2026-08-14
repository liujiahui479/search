package deepcvrpredict

import (
	"context"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/trackkv"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	businessAd "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	trackLevelDefault int = iota
	trackLevelZoneAdvertiser
	trackLevelAdvertiser
	trackLevelIndustry
)

type DeepCvrPredictLogic struct {
	Rdb     redis.Client `inject:"redis"`
	trackKV *trackkv.TrackTodayKV
}

func (r *DeepCvrPredictLogic) Load(_ context.Context, _ string, _ map[string]string) error {
	r.trackKV = trackkv.NewTrackTodayKV(r.Rdb)
	return nil
}

func (r *DeepCvrPredictLogic) ProcessMapping(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	_ *model.FrameUser,
	items []*model.FrameItem,
) error {
	date := time.Now().Format("20060102")
	zoneID := requestCtx.GetBizContext().ZoneID

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		pt := bizItem.Promotion

		if pt.GetOcpxGoal(zoneID) != int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION) {
			continue
		}

		deepCvr, level := r.predictDeepCvr(ctx, pt, date, zoneID)

		if deepCvr > 0 {
			bizItem.Prediction.DeepCvr = deepCvr
			bizItem.Prediction.DeepCvrLevel = level
		}
	}
	return nil
}

func (r *DeepCvrPredictLogic) predictDeepCvr(
	ctx context.Context,
	pt *promotion.Promotion,
	date string,
	zoneID int64,
) (float64, int) {
	if date == "" || pt == nil {
		return 0, trackLevelDefault
	}

	var (
		itemZoneAdv, itemAdv, itemIndustry *trackkv.TrackItem
		errZoneAdv, errAdv, errIndustry    error
	)

	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		itemZoneAdv, errZoneAdv = r.trackKV.GetZoneAdvertiserTrack(ctx, date, zoneID, pt.AdvertiserID)
	}()
	go func() {
		defer wg.Done()
		itemAdv, errAdv = r.trackKV.GetAdvertiserTrack(ctx, date, pt.AdvertiserID)
	}()
	go func() {
		defer wg.Done()
		itemIndustry, errIndustry = r.trackKV.GetIndustryTrack(ctx, date, pt.UserIndustryID)
	}()
	wg.Wait()

	if errZoneAdv != nil && errAdv != nil && errIndustry != nil {
		log.Warnf(ctx, "[DeepCvrPredictLogic] fetch track data failed: adID=%d errs=%v %v %v",
			pt.AdID, errZoneAdv, errAdv, errIndustry)
		return 0, trackLevelDefault
	}

	if r.isTrackItemValid(itemZoneAdv) {
		return r.calDeepCvr(itemZoneAdv, pt.GetOcpxGoal(zoneID)), trackLevelZoneAdvertiser
	}
	if r.isTrackItemValid(itemAdv) {
		return r.calDeepCvr(itemAdv, pt.GetOcpxGoal(zoneID)), trackLevelAdvertiser
	}
	if r.isTrackItemValid(itemIndustry) {
		return r.calDeepCvr(itemIndustry, pt.GetOcpxGoal(zoneID)), trackLevelIndustry
	}
	return 0, trackLevelDefault
}

func (r *DeepCvrPredictLogic) calDeepCvr(trackItem *trackkv.TrackItem, ocpxGoal int64) float64 {
	if ocpxGoal != int64(businessAd.OcpxGoalEnum_CLUE_COLLECTION) {
		return 1.0
	}
	if trackItem == nil || trackItem.ClickClueCnt <= 0 {
		return 0.0001
	}
	return float64(trackItem.ApiEffClueCnt) / float64(trackItem.ClickClueCnt)
}

func (r *DeepCvrPredictLogic) isTrackItemValid(trackItem *trackkv.TrackItem) bool {
	if trackItem == nil || trackItem.ClickClueCnt <= 0 {
		return false
	}
	return trackItem.ApiEffClueCnt > 0
}
