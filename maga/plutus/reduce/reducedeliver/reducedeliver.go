package reducedeliver

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type ReduceDeliver struct {
}

func (rd *ReduceDeliver) ProcessMerge(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, itemLists [][]*model.FrameItem) ([]*model.FrameItem, error) {
	var items []*model.FrameItem
	for _, list := range itemLists {
		if len(list) == 0 {
			continue
		}
		if rd.commonAd(list[0]) {
			items = list
			break
		}
	}

	exp := ""
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneZhiMengFeed:
		exp = requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_rpnum"]
	case modelZone.AdZoneNuwa, modelZone.AdZoneMAU:
		exp = ""
	default:
		exp = requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_rpnum"]
	}

	if exp != "" {
		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-service.reduce_deliver.zone.exp.%s.zone.%d.time",
			exp, requestCtx.GetBizContext().ZoneID), float64(len(items)))
	}

	return items, nil
}

func (rd *ReduceDeliver) commonAd(item *model.FrameItem) bool {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).Common
}
