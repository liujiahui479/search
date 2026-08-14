package black

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

func (b *BlackFilterLogic) checkVideo(ctx context.Context, requestCtx *model.FrameRequestContext, brq *BlackRequestParam, item *model.FrameItem) bool {
	templateName := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative.GetTemplateName()
	if (brq.ZoneID == modelZone.AdZoneAppAnswerNewBig || brq.ZoneID == modelZone.AdZoneArticleBottom) && brq.UserType == plutusModel.UserTypePU && !b.checkPUVideo(templateName) {
		return false
	}
	if requestCtx.GetBizContext().Headers["device_source"] == "oneid" && zone.IsMIconZone(brq.ZoneID) {
		return true
	}
	return true
}

func (b *BlackFilterLogic) checkPUVideo(template string) bool {
	return template != creativedb.TemplateCardAppFeedVideo
}
