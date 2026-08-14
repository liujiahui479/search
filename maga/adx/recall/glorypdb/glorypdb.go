package glorypdb

import (
	"context"
	"fmt"
	"runtime/debug"
	"sync"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirdadzonedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/zhuhutemplatedb"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxthirdadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	modelThird "git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: recall
type RecallGloryPDB struct {
	*model.FrameFilterLogic

	AdxDspKV        db.KV[int64, *adxdsp.AdxDsp]                                `inject:"adx_dsp_kv"`
	AdxThirdAdZone  db.KV[adxthirdadzonedb.Key, *adxthirdadzone.AdxThirdAdZone] `inject:"adx_third_ad_zone_kv"`
	ZhiHuTemplateKV db.KV[zhuhutemplatedb.Key, *template.ZhiHuTemplate]         `inject:"zhihu_template_kv"`

	UpstreamIndex int                  `inject:"upstream_index"`
	AdxThird      *adxthirddb.AdxThird `inject:"adx_third"`
}

func (r *RecallGloryPDB) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameFilterLogic = model.NewFrameFilterLogic(name, config)
	r.FilterFunc = r.Recall
	return r, nil
}

func (r *RecallGloryPDB) Recall(ctx context.Context, reqContext *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	serviceName := zae.Service()
	now := time.Now()
	defer func() {
		statsd.Timing(fmt.Sprintf("%s.graph.%s.recall.RecallGloryPDB.zone.%d.time", serviceName, r.GetConfig(model.FrameGraphNameKey), reqContext.GetBizContext().ZoneID), time.Since(now))
	}()
	bizContext := reqContext.GetBizContext()
	adxCtx := adxContext.AdxContext(bizContext.Pandora)
	if len(adxCtx.PDBThirds) == 0 {
		return items, nil
	}
	ads := make(chan *model.FrameItem, len(adxCtx.PDBThirds)*2*2)
	wg := &sync.WaitGroup{}
	for _, pdbThird := range adxCtx.PDBThirds {
		wg.Add(1)
		go func(pdbThird *adxItem.PDBThird) {
			defer wg.Done()
			pdbRecall := r.newPDBRecall(ctx, reqContext, pdbThird)
			if pdbRecall == nil {
				return
			}
			pdbItems := pdbRecall.Recaller(ctx, reqContext, user, pdbRecall.ThirdInfo)
			r.addAd(pdbItems, ads)
		}(pdbThird)
	}
	go func() {
		wg.Wait()
		close(ads)
	}()

	for ad := range ads {
		items = append(items, ad)
	}
	adxCtx.PDBThirds = nil
	return items, nil
}

func (r *RecallGloryPDB) addAd(items []*model.FrameItem, ads chan<- *model.FrameItem) {
	if len(items) == 0 {
		return
	}
	for _, item := range items {
		ads <- item
	}
}

func (r *RecallGloryPDB) newPDBRecall(ctx context.Context, requestCtx *model.FrameRequestContext, pdbThird *adxItem.PDBThird) *modelThird.ThirdRecaller {
	defer func() {
		if rec := recover(); rec != nil {
			log.Errorf(context.Background(), "newPDBRecall panic: %v %s", r, debug.Stack())
		}
	}()
	order := r.newAdxOrderItem(pdbThird)
	dsp, _ := r.AdxDspKV.Get(ctx, order.DspID)
	if dsp == nil {
		return nil
	}
	adxTemplate := r.getZhiHuTemplate(ctx, order, dsp.System, requestCtx.GetBizContext().Location)
	zoneID := requestCtx.GetBizContext().ZoneID
	if pdbThird != nil && pdbThird.DarkZone != 0 {
		zoneID = int64(pdbThird.DarkZone)
	}

	adxThirdAdKey := adxthirdadzonedb.Key{
		DspID:    dsp.ID,
		ZoneID:   zoneID,
		Platform: requestCtx.GetBizContext().PlatformType,
		Type:     0,
	}

	if order.GetThirdZID() != "" {
		adxThirdAdKey = adxthirdadzonedb.Key{
			ZoneID:   zoneID,
			ThZoneID: order.GetThirdZID(),
			Type:     1,
		}
	}

	adxThirdAdZone, _ := r.AdxThirdAdZone.Get(ctx, adxThirdAdKey)
	return modelThird.NewThirdRecaller(r.AdxThird.RecallAds, dsp, order, adxThirdAdZone, adxTemplate, pdbThird)
}

func (r *RecallGloryPDB) newAdxOrderItem(third *adxItem.PDBThird) *adxorder.AdxOrder {
	orderItem := &adxorder.AdxOrder{
		DealID:   third.ZhDealID,
		DspID:    third.PlatformID,
		Type:     string(adxorder.SaleTypePDB),
		Priority: adxorder.PriorityPDB,
		Extension: &adxorder.Extension{
			ADID:               &third.AdID,
			CampaignID:         &third.CampaignID,
			AdvertiserID:       &third.AdUserID,
			ThirdDealID:        third.DealID,
			TemplateName:       third.TemplateName,
			Style:              third.Style,
			NewStyle:           third.NewStyle,
			MaskSwitch:         third.MaskSwitch,
			IntelSplice:        third.IntelSplice,
			RealtimeLanding:    third.RealtimeLanding,
			AnimateStyleConfig: third.AnimateStyleConfig,
			CloseLogo:          third.CloseLogo,
			DoubleJump:         third.DoubleJump,
			InterceptCall:      third.InterceptCall,
			GroundControl:      third.GroundControl,
		},
		RequestDailyLimit: adxorder.RequestDailyLimitUnset,
		CPMLimit:          adxorder.DailyLimitUnset,
		Status:            adxContext.StatusDataValid,
	}
	if third.StartTime > 0 {
		orderItem.DateBegin = &[]time.Time{time.Unix(third.StartTime, 0)}[0]
	}
	if third.EndTime > 0 {
		orderItem.DateEnd = &[]time.Time{time.Unix(third.EndTime, 0)}[0]
	}
	return orderItem
}

func (r *RecallGloryPDB) getZhiHuTemplate(ctx context.Context, order *adxorder.AdxOrder, system int64, location string) *template.ZhiHuTemplate {

	orderTemplateName := order.Extension.GetExtensionTemplateName()
	var orderTemplate *template.ZhiHuTemplate
	if orderTemplateName != "" {
		orderTemplate, _ = r.ZhiHuTemplateKV.Get(ctx, zhuhutemplatedb.Key{
			System:       system,
			TemplateName: orderTemplateName,
		})

		style := order.Extension.GetExtensionNewStyle(location)
		if style != nil && orderTemplate != nil {
			orderTemplate.NewStyle = *style
		}
	}
	return orderTemplate
}
