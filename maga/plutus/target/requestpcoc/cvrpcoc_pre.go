package requestpcoc

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type CvrPcocPreLogic struct{}

func (c *CvrPcocPreLogic) ProcessMapping(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, _ []*model.FrameItem) error {
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ModelLaunchExpID = requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_zy_quicklaunch"]
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID = requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_cvrpcoc0605"]

	return nil
}
