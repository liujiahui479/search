package track

import (
	"context"
	"fmt"
	"math/rand"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
)

func (g *Generator) isMovethirdTrackToViewTracks(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
) bool {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneAppAnswerNewBig:
		return true
	case modelZone.AdZoneAppFeed:
		return true
	case modelZone.AdZoneAppQuestionFeed:
		return true
	case modelZone.AdZoneArticleBottom:
		return true
	case modelZone.AdZoneShortContainerAnswer:
		return true
	case modelZone.AdZoneShortContainerArticle:
		return true
	case modelZone.AdZoneAppAnswerRecommend:
		return true
	case modelZone.AdZoneAppCommentsCard:
		return true
	}
	return false
}

func (g *Generator) canViewAsClick(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, clickInterval int64) (int64, bool) {

	vac := g.ray.ViewAsClick(item.GetBizItem().UserID)
	if vac == nil {
		return 0, false
	}
	if vac.Percent <= 0 {
		return 0, false
	}

	flag := "view_click"
	defer func() {
		statsd.Increment(fmt.Sprintf(viewAsClickStatus, zae.Service(), plutusModel.GetUserID(ctx, item), plutusModel.GetCreativeID(ctx, item), flag))
	}()

	if plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelConvRate > 0 && plutusItem.PlutusItem(item.GetBizItem().Pandora).ModelConvRate < vac.ModelCVR {
		flag = "model_cvr"
		return vac.Percent, false
	}

	if rand.Int63n(randBase) >= vac.Percent {
		flag = "ratio"
		return vac.Percent, false
	}

	if plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeCPM && plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeOCPM {
		flag = "bid_type"
		return vac.Percent, false
	}
	templateName := plutusModel.GetIndexCreative(ctx, item).GetTemplateName()
	newTemplateName := plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()

	if templateName != creativedb.TemplateCardAppFeedVideo && templateName != creativedb.TemplateCardAppFeedWord &&
		newTemplateName != creativedb.TemplateBigImage && newTemplateName != creativedb.TemplateNonStandard &&
		templateName != creativedb.TemplateVerticalVideo && templateName != creativedb.TemplateVerticalImage &&
		templateName != creativedb.TemplateVerticalVideoV2 && templateName != creativedb.TemplateVerticalImageV2 {
		flag = "template"
		return vac.Percent, false
	}

	if !g.checkClick(requestCtx, item, clickInterval) {
		flag = "click"
		return vac.Percent, false
	}

	return vac.Percent, true
}

func (g *Generator) canPlayClick(requestCtx *model.FrameRequestContext, item *model.FrameItem, clickInterval int64) bool {
	bidType := item.GetBizItem().BidType
	templateName := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative.GetTemplateName()
	targetType := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType()

	if bidType != plutusModel.BidTypeCPM && bidType != plutusModel.BidTypeOCPM {
		return false
	}

	if templateName != creativedb.TemplateCardAppFeedVideo && templateName != creativedb.TemplateVerticalVideo && templateName != creativedb.TemplateVerticalVideoV2 {
		return false
	}

	if targetType != creativedb.TargetTypeAndroid && targetType != creativedb.TargetTypeIOS {
		return false
	}

	if !g.ray.CanPlayClick(item.GetBizItem().UserID) {
		return false
	}

	if !g.checkClick(requestCtx, item, clickInterval) {
		return false
	}
	return true
}

func (g *Generator) checkClick(requestCtx *model.FrameRequestContext, item *model.FrameItem, clickInterval int64) bool {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	lastClickTime, ok := pandoraCtx.CreativeClick[item.GetBizItem().CreativeID]
	if udc := pandoraCtx.Deliver.Config[item.GetBizItem().UserID]; udc != nil && udc.UUIDClickIntervalHour > 0 {
		lastClickTime, ok = pandoraCtx.Deliver.UUIDClick[pandoraItem.IndexAd.GetProductUUID()]
		clickInterval = int64(udc.UUIDClickIntervalHour) * SecondOfHour
	}

	if ok && lastClickTime+clickInterval > requestCtx.GetBizContext().Timestamp.Unix() {
		return false
	}
	return true
}
