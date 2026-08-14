package zonetemplate

import (
	"context"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter/appversion"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

type ZoneTemplateLogic struct {
	*target.Logger
	ZoneTemplateKV db.KV[int64, []int64]         `inject:"zoneTemplateKV"`
	RiskControlKV  db.KV[riskcontroldb.Key, any] `inject:"riskControlKV"`
}

func (z *ZoneTemplateLogic) InitLogic(name string, config map[string]string) (any, error) {
	z.Logger = target.NewLogger(name, config)
	z.LogFunc = z.supportTemplate
	return z, nil
}

func (z *ZoneTemplateLogic) supportTemplate(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser,
) error {

	zoneID := requestCtx.GetBizContext().ZoneID
	templateAny, _ := z.RiskControlKV.Get(ctx, riskcontroldb.Key{ItemID: zoneID, ItemType: plutusModel.RiskControlZoneTemplate})
	template, _ := templateAny.([]int64)
	if len(template) == 0 {
		template, _ = z.ZoneTemplateKV.Get(ctx, zoneID)
	}
	clientVersion := requestCtx.GetBizContext().ClientVersion

	if appversion.IsStyle10(zoneID, clientVersion) {
		template = z.removeNotFuCardSameTemplate(template)
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch && requestCtx.GetBizContext().AppType == modelContext.APPTypeLite {
		if len(template) > 0 {
			template = append(template, 11006, 11007)
		} else {
			template = []int64{
				11006, 11007,
			}
		}
	}
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SupportTemplateID = template
	return nil
}

func (z *ZoneTemplateLogic) removeNotFuCardSameTemplate(templates []int64) []int64 {
	ret := make([]int64, 0, len(templates))
	for _, tpl := range templates {

		if tpl == creativedb.TemplateIDMultiImagesPlutus || tpl == creativedb.TemplateIDAppTopstoryHaveLive || tpl == creativedb.TemplateIDAppTopstoryNoLive {
			continue
		}
		ret = append(ret, tpl)
	}
	return ret
}
