package black

import (
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

var frequencys = []string{"F1", "F2", "F3"}

func (b *BlackFilterLogic) checkContentClassify(requestCtx *model.FrameRequestContext) bool {
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneID != modelZone.AdZoneFloatCorner {
		return true
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if pandoraCtx.ContentIsEducation {
		return false
	}
	if pandoraCtx.ContentIsPaid {
		return false
	}
	userFrequency := requestCtx.GetBizContext().Headers["user_rfdcm_frequency"]
	if !slices.Contains(frequencys, userFrequency) {
		return false
	}
	return true
}
