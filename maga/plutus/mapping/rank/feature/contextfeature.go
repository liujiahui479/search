package feature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/feature/contextfeaturehandler"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusfeature "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/feature"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type ContextFeatureLogic struct {
	handler *contextfeaturehandler.ContextFeatureHandler

	Bundle7DStatsFeatureKV db.KV[string, *plutusfeature.StatsFeature] `inject:"bundle7DStatsFeatureKV"`
	Bundle1DStatsFeatureKV db.KV[string, *plutusfeature.StatsFeature] `inject:"bundle1DStatsFeatureKV"`
	NewContext             int                                        `option:"new_context"`

	holiday *[]string
}

func (f *ContextFeatureLogic) Load(ctx context.Context, name string, config map[string]string) error {
	if err := apollo.Monitoring("application", "holiday", apollo.ParseAsJSON[[]string], &f.holiday); err != nil {
		log.Fatal(context.Background(), "monitoring holiday: ", err)
	}
	f.handler = contextfeaturehandler.NewContextFeatureHandler(f.Bundle7DStatsFeatureKV, f.Bundle1DStatsFeatureKV, f.holiday)

	return nil
}

func (f *ContextFeatureLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if len(items) == 0 {
		return nil
	}

	if f.NewContext == 1 {
		ctx = context.Background()
	}
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if pandoraCtx.Feature == nil {
		pandoraCtx.Feature = f.handler.GenerateContextFeature(ctx, requestCtx, user)
	}
	return nil
}
