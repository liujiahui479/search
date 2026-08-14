package advertiser

import (
	"context"
	"math/rand"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/deliver/telemetry"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type Advertiser struct {
	*telemetry.TelemetryFilter

	Rate *deliverdb.RateDB `inject:"deliver_rate"`
}

func (adv *Advertiser) InitLogic(name string, config map[string]string) (any, error) {
	adv.TelemetryFilter = telemetry.NewTelemetryFilter(name, config)
	adv.TelemetryFunc = adv.filter
	return adv, nil
}

func (adv *Advertiser) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	userItems := adv.groupByUserID(items)
	ret := make([]*model.FrameItem, 0, len(userItems))

	for id, list := range userItems {
		cfg, slt := adv.selectItem(requestCtx, id, list)
		if slt == nil || cfg == nil {
			continue
		}
		if !adv.checkRepeat(ret, slt) {
			continue
		}
		ret = append(ret, slt)
	}
	return ret, nil
}

func (adv *Advertiser) groupByUserID(items []*model.FrameItem) map[int64][]*model.FrameItem {
	ret := make(map[int64][]*model.FrameItem, len(items))
	for _, item := range items {
		ret[item.GetBizItem().UserID] = append(ret[item.GetBizItem().UserID], item)
	}
	return ret
}

func (adv *Advertiser) selectItem(requestCtx *model.FrameRequestContext, id int64, items []*model.FrameItem) (*tokendb.UserDeliverConf, *model.FrameItem) {
	cfg := adv.getConfig(items)
	if cfg == nil {
		return nil, nil
	}

	noClick := false
	if cfg.MinCVR > 0 && cfg.MinCVR > plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.UserPCvr {
		noClick = true
	}

	if !noClick {
		permillage := adv.getPermillage(requestCtx, id, cfg)

		if rand.Intn(1000) >= permillage {
			noClick = true
		}
	}

	if len(items) == 0 {
		return nil, nil
	}

	repeatAdID := make([]int64, 0, len(items))
	sum := 0
	var ret *model.FrameItem
	for _, item := range items {
		if slices.Contains(repeatAdID, item.GetBizItem().AdID) {
			continue
		}
		repeatAdID = append(repeatAdID, item.GetBizItem().AdID)
		click := adv.getClick(item)
		sum += click

		if rand.Intn(sum) < click {
			ret = item
		}
	}

	if len(plutusItem.PlutusItem(ret.GetBizItem().Pandora).CreativeInfo.S2SImpTracks) > 0 {
		plutusItem.PlutusItem(ret.GetBizItem().Pandora).Deliver.NoClick = noClick
		return cfg, ret
	}

	if noClick {
		return nil, nil
	}

	return cfg, ret
}

func (adv *Advertiser) getClick(item *model.FrameItem) int {
	adData := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.AdData
	if adData == nil || adData.Click < 1 {
		return 1
	}
	return adData.Click
}

func (adv *Advertiser) getConfig(items []*model.FrameItem) *tokendb.UserDeliverConf {
	for _, item := range items {
		return plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf
	}
	return nil
}

func (adv *Advertiser) getPermillage(requestCtx *model.FrameRequestContext, id int64, cfg *tokendb.UserDeliverConf) int {
	rate := adv.Rate.Get(id)
	zone := requestCtx.GetBizContext().ZoneID

	switch zone {
	case modelZone.AdZoneMAU:
		if rate == nil || rate.Close5208 == 1 || cfg.Close5208 == 1 {
			return 0
		}
		return int(rate.Five208 * 1000)
	case modelZone.AdZoneNuwa, modelZone.AdZoneZhiMengFeed:
		if rate == nil || rate.Close5209 == 1 || cfg.Close5209 == 1 {
			return 0
		}
		return int(rate.Five209 * 1000)
	default:
		if cfg.Close5311 == 1 {
			return 0
		}
		if rate == nil {
			return cfg.Permillage
		}
		if rate.Close5311 == 1 {
			return 0
		}
		return int(rate.Five311 * 1000)
	}
}

func (adv *Advertiser) checkRepeat(selectd []*model.FrameItem, item *model.FrameItem) bool {
	if item == nil {
		return false
	}
	uuid := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductUUID()
	for _, sd := range selectd {
		if uuid == plutusItem.PlutusItem(sd.GetBizItem().Pandora).IndexAd.GetProductUUID() {
			return false
		}
	}
	return true
}
