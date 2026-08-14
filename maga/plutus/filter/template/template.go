package template

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/trafficblockdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"github.com/chenyanchen/db"

	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type TemplateFilterLogic struct {
	*filter.TelemetryFilter
	TrafficBlockKV db.KV[int64, *trafficblockdb.TrafficBlock] `inject:"trafficBlockKV"`
}

func (t *TemplateFilterLogic) InitLogic(name string, config map[string]string) (any, error) {
	t.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	t.TelemetryFilterFunc = t.Filter
	return t, nil
}

func (t *TemplateFilterLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	zmImageRatio := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZMImageRatio
	contentLength := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContentLength
	homePageType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType
	zoneID := requestCtx.GetBizContext().ZoneID
	adCount := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdCount
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if t.check(ctx, item, zmImageRatio, zoneID, contentLength, int64(adCount), homePageType) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (t *TemplateFilterLogic) check(
	ctx context.Context,
	item *model.FrameItem,
	zmImageRatio []string,
	zoneID, contentLength, adCount int64,
	homePageType string,
) bool {
	advertiserID := plutusModel.GetUserID(ctx, item)
	templateName := plutusModel.GetIndexCreative(ctx, item).GetTemplateName()
	newTemplateName := plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()
	return t.checkTrafficBlocking(ctx, zoneID, advertiserID, templateName) &&
		t.checkLive(newTemplateName, homePageType, zoneID) &&
		t.checkShortContent(zoneID, contentLength, templateName) &&
		t.checkZMImageRatio(zoneID, templateName, zmImageRatio) && t.checkZmImage(zoneID, adCount, newTemplateName)
}

func (t *TemplateFilterLogic) checkTrafficBlocking(ctx context.Context, zoneID, advertiserID int64, templateName string) bool {
	tb, _ := t.TrafficBlockKV.Get(ctx, advertiserID)
	if tb == nil {
		return true
	}
	zone := true
	if len(tb.AdZoneIDs) > 0 {
		zone = slices.Contains(tb.AdZoneIDs, zoneID)
	}
	if !zone {
		return true
	}
	tmpl := true
	if len(tb.Templates) > 0 {
		tmpl = slices.Contains(tb.Templates, templateName)
	}
	if !tmpl {
		return true
	}
	return false
}

func (t *TemplateFilterLogic) checkLive(newTemplateName, homePageType string, zoneID int64) bool {
	if newTemplateName != creativedb.TemplateHaveLive && newTemplateName != creativedb.TemplateNoLive {
		return true
	}
	if zoneID != modelZone.AdZoneAppFeed {
		return false
	}
	if homePageType != zone.HomePageRecommend {
		return false
	}
	return true
}

func (t *TemplateFilterLogic) checkShortContent(zoneID, contentLength int64, template string) bool {
	if zoneID == modelZone.AdZoneAppAnswerNewBig && contentLength <= maxContentLength && template == creativedb.TemplateCardAppFeedVideo {
		return false
	}
	return true
}

func (t *TemplateFilterLogic) checkZMImageRatio(zoneID int64, templateName string, zmImageRatio []string) bool {
	if zoneID != modelZone.AdZoneZhiMengFeed || templateName != creativedb.TemplateZMBigImage {
		return true
	}
	if len(zmImageRatio) == 0 {
		return true
	}
	for _, ratio := range zmImageRatio {
		if slices.Contains(ZMBigImageSupportRatio, ratio) {
			return true
		}
	}
	return false
}

func (t *TemplateFilterLogic) checkZmImage(zoneID int64, adCount int64, newTemplateName string) bool {
	if zoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	if adCount <= 1 {
		return true
	}
	if newTemplateName == creativedb.TemplateWord {
		return false
	}
	return true
}
