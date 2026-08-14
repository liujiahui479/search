package third

import (
	"context"
	"slices"
	"strings"
	"sync"

	"git.in.zhihu.com/go/base/telemetry/log"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/recall"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

// @TYPE: recall
type RecallThird struct {
	*recall.TelemetryRecall

	UpstreamIndex         int `inject:"upstream_index"`
	ZhihuLiteSupportZones *[]int64
}

func (r *RecallThird) InitLogic(name string, config map[string]string) (any, error) {
	r.TelemetryRecall = recall.NewTelemetry(name, config)
	r.TelemetryRecallFunc = r.Recall
	if err := apollo.Monitoring("application", "zhihulite_support_plutus_zones", apollo.ParseAsJSON[[]int64], &r.ZhihuLiteSupportZones); err != nil {
		log.Errorf(context.Background(), "RecallThird monitoring zhihulite_support_plutus_zones: %s", err)
	}
	return r, nil
}

func (r *RecallThird) Recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {

	if strings.Contains(reqContext.GetBizContext().UserAgent, "ZhihuLite") && !slices.Contains(*r.ZhihuLiteSupportZones, reqContext.GetBizContext().ZoneID) {
		return nil, nil
	}
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if adxCtx.IsAdQuantity {
		return nil, nil
	}
	if len(adxCtx.Upstreams) == 0 || r.UpstreamIndex >= len(adxCtx.Upstreams) {
		return nil, nil
	}
	upstreams := adxCtx.Upstreams[r.UpstreamIndex]

	if !slices.Contains(upstreams, adxorder.UpstreamAdxPD) {
		return nil, nil
	}
	if r.UpstreamIndex == 0 {
		if adxCtx.PreviewThirdRecallers == nil {
			return nil, nil
		}
		return r.recall(ctx, reqContext, user, []*third.ThirdRecaller{adxCtx.PreviewThirdRecallers}), nil
	}
	recallers := adxCtx.ThirdRecallers
	if len(recallers) == 0 {
		return nil, nil
	}
	return r.recall(ctx, reqContext, user, recallers), nil
}

func (r *RecallThird) recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, recallers []*third.ThirdRecaller) []*model.FrameItem {
	ads := make(chan *model.FrameItem, len(recallers)*2*2)
	items := make([]*model.FrameItem, 0, len(recallers)*2*2)
	wg := &sync.WaitGroup{}
	for _, cc := range recallers {
		wg.Add(1)
		go r.getAds(ctx, reqContext, user, cc, ads, wg)
	}
	go func() {
		wg.Wait()
		close(ads)
	}()

	for ad := range ads {
		items = append(items, ad)
	}
	return items
}

func (r *RecallThird) getAds(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, cc *third.ThirdRecaller, ads chan<- *model.FrameItem, wg *sync.WaitGroup) {
	defer wg.Done()
	adItem := cc.Recaller(ctx, reqContext, user, cc.ThirdInfo)
	r.addAd(adItem, ads)
}

func (r *RecallThird) addAd(items []*model.FrameItem, ads chan<- *model.FrameItem) {
	if len(items) == 0 {
		return
	}
	for _, item := range items {
		ads <- item
	}
}
