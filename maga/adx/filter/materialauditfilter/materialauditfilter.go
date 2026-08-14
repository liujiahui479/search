package materialauditfilter

import (
	"context"
	"fmt"
	"runtime/debug"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-adx_dsp/adx_dsp_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxcreativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	auditPassStatus = 1
)

// @TYPE: filter
type MaterialAuditFilter struct {
	*filter.TelemetryFilter

	Client        adx_dsp_thrift.AdxDspService                          `inject:"rpc"`
	AdxCreativeKV db.KV[adxcreativedb.Key, *adx_dsp_thrift.AdxCreative] `inject:"adx_creative_kv"`
}

func (m *MaterialAuditFilter) InitLogic(name string, config map[string]string) (any, error) {
	m.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	m.TelemetryFilterFunc = m.Filter
	return m, nil
}

func (m *MaterialAuditFilter) Filter(ctx context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adxCtx := adxContext.AdxContext(reqCtx.GetBizContext().Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	zoneID := reqCtx.GetBizContext().ZoneID
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !pandoraItem.IsFilter() || pandoraItem.IsGloryPDB() || pandoraItem.AdxOrder == nil {
			continue
		}
		if pandoraItem.HumanAuditStatus || !pandoraItem.AdxOrder.IsMachineAudit() {
			continue
		}
		go func() {
			m.pushAdxCreativeAudit(pandoraItem, zoneID, pandoraItem.AdxDsp.ID)
		}()
		creativeID := typeconv.ToValue(pandoraItem.Creatives[0].ThirdCreativeID)
		creative := m.dealAuditCreative(ctx, pandoraItem.AdxDsp.ID, creativeID)
		if creative == nil || creative.Status != auditPassStatus {
			pandoraItem.Reason = adxItem.ThirdMachineAudit
		}
	}
	return items, nil
}

func (m *MaterialAuditFilter) pushAdxCreativeAudit(item *adxItem.Item, zoneID, dspID int64) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Errorf(context.Background(), "pushAdxCreativeAudit panic: %v %s", rec, debug.Stack())
		}
	}()
	creative := item.Creatives[0]
	if creative.GetThirdCreativeID() == "" {
		return
	}
	statsd.Increment(fmt.Sprintf(adxModel.PushAdxCreativeAuditMetricsBucket, dspID))
	pushParam := &adx_dsp_thrift.AdxCreative{
		Cid:        creative.GetThirdCreativeID(),
		DspID:      item.AdxDsp.ID,
		Name:       typeconv.ToPointer(item.AdxDsp.Name),
		Asset:      m.constructAsset(item),
		TemplateID: m.templateID(item, zoneID),
		DealID:     typeconv.ToPointer(item.AdxOrder.DealID),
		AdZoneID:   typeconv.ToPointer(zoneID),
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond*200)
	defer cancel()
	_, _ = m.Client.PushAdxCreativeAudit(ctx, pushParam)
}

func (m *MaterialAuditFilter) constructAsset(item *adxItem.Item) *adx_dsp_thrift.Asset {
	creative := item.Creatives[0]
	asset := &adx_dsp_thrift.Asset{
		Title:       creative.Title,
		Brand:       m.brandName(item),
		BrandLogo:   m.brandLogo(item),
		AdvName:     typeconv.ToPointer(item.AdVerb),
		Description: creative.Description,
		Cta:         typeconv.ToPointer("查看详情"),
		LandingURL:  typeconv.ToPointer(creative.LandingURL),
		DeeplinkURL: creative.DeepURL,
		PackageName: creative.PackageName,
	}
	images := m.images(item)
	if len(images) > 0 {
		asset.Image = typeconv.ToPointer(images[0])
	}
	if creative.DeepURL != nil && typeconv.ToValue(creative.DeepURL) != "" {
		asset.Cta = typeconv.ToPointer("立即打开")
	}
	return asset
}

func (m *MaterialAuditFilter) dealAuditCreative(ctx context.Context, dspID int64, creativeID string) *adx_dsp_thrift.AdxCreative {
	ctx, cancel := context.WithTimeout(ctx, time.Millisecond*20)
	defer cancel()
	result, _ := m.AdxCreativeKV.Get(ctx, adxcreativedb.Key{DspID: dspID, CreativeID: creativeID})
	if result == nil {
		return nil
	}
	return result
}

func (m *MaterialAuditFilter) templateID(item *adxItem.Item, zoneID int64) int64 {
	creative := item.Creatives[0]
	isVideo := (creative.VideoID != nil && typeconv.ToValue(creative.VideoID) > 0) || (creative.VideoData != nil && creative.VideoData.GetURL() != "")
	if zoneID == int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH) {
		if isVideo {
			return template.TemplateIDVideoAppLaunch
		}
		if creative.Image != nil && typeconv.ToValue(creative.Image) != "" {
			return template.TemplateIDImageAppLaunch
		}
	}
	if isVideo {
		return template.TemplateIDFeedVideo
	}
	if len(creative.Gallery) >= 3 {
		return template.TemplateIDFeedMultiImage
	}
	if creative.Image != nil && typeconv.ToValue(creative.Image) != "" {
		return template.TemplateIDFeedBigImage
	}
	return 0
}

func (m *MaterialAuditFilter) brandName(item *adxItem.Item) *string {
	creative := item.Creatives[0]
	if creative.Brand != nil && len(creative.Brand.Name) > 0 {
		return typeconv.ToPointer(creative.Brand.Name)
	}
	return item.AdxDsp.GetBrandName()
}

func (m *MaterialAuditFilter) brandLogo(item *adxItem.Item) *string {
	creative := item.Creatives[0]
	if creative.Brand != nil && len(creative.Brand.Logo) > 0 {
		return typeconv.ToPointer(creative.Brand.Logo)
	}
	return item.AdxDsp.GetBrandLogo()
}

func (m *MaterialAuditFilter) images(item *adxItem.Item) []string {
	images := make([]string, 0)
	creative := item.Creatives[0]
	if creative.Image != nil && typeconv.ToValue(creative.Image) != "" {
		images = append(images, typeconv.ToValue(creative.Image))
		return images
	}
	if len(creative.Gallery) == 0 {
		return images
	}
	for _, image := range creative.Gallery {
		images = append(images, image.URL)
	}
	return images
}
