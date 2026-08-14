package mark

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/retentionbudget"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type RetentionUser struct {
	Budget   *retentionbudget.RetentionBudget `inject:"retention_budget"`
	XGConfig *xgconfig.XGConfig               `inject:"xg_config"`
}

func (ru *RetentionUser) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return nil
	}

	rtConfig := ru.XGConfig.DRetentionConfig()
	uuids := make([]int64, 0, len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.Cost))
	for uuid := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.Cost {
		if checkUUID(requestCtx, uuid, rtConfig[uuid], &checkData{
			budget:          ru.Budget.Get(uuid),
			nextRetainRatio: 0,
		}) {
			uuids = append(uuids, uuid)
		}
	}
	if len(uuids) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.DeliverUUID = uuids
	}
	return nil
}
