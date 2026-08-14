package hourclick

import (
	"context"
	"math"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/globalclickdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type HourClickFilter struct {
	*filter.TelemetryFilter

	Ray         *tokendb.MysqlKV             `inject:"tokenKV"`
	GlobalClick *globalclickdb.GlobalClickDB `inject:"globalClickDB"`
	Scene       string                       `config:"scene"`
}

func (hcf *HourClickFilter) InitLogic(name string, config map[string]string) (any, error) {
	hcf.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	hcf.TelemetryFilterFunc = hcf.filter

	return hcf, nil
}

func (hcf *HourClickFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	pCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if len(pCtx.HourClick) == 0 {
		return items, nil
	}

	isAttr := hcf.Scene == "attr"
	hourClickConfig := hcf.Ray.HourClick()
	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {

		if hcf.isHourClickOver(pCtx.HourClick, hourClickConfig, item) {
			continue
		}

		if isAttr && (hcf.isAttrHourClickOver(pCtx.HourAttrClick, item) || hcf.isAttrSecondClickOver(pCtx.SecondAttrClick, item)) {
			continue
		}
		result = append(result, item)
	}
	return result, nil
}

func (hcf *HourClickFilter) isHourClickOver(hourClickData map[int64]int64, hourClickConfig map[int64]int64, item *model.FrameItem) bool {
	userID := item.GetBizItem().UserID
	maxClick := hourClickConfig[userID]
	return maxClick != 0 && hourClickData[userID] >= maxClick
}

func (hcf *HourClickFilter) isAttrHourClickOver(hourAttrClickData map[int64]int64, item *model.FrameItem) bool {
	userID := item.GetBizItem().UserID
	maxAttrHourClick := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf.AttrHourClickLimit
	return maxAttrHourClick != 0 && hourAttrClickData[userID] >= maxAttrHourClick
}

func (hcf *HourClickFilter) isAttrSecondClickOver(secondAttrClickData map[int64]int64, item *model.FrameItem) bool {
	deliverConf := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf
	if deliverConf == nil {
		return false
	}
	if deliverConf.IsOpenSmoothAttr == 0 {
		return false
	}

	maxAttrSecClick := hcf.getAttrSecClickLimit(item)
	return maxAttrSecClick != 0 && secondAttrClickData[item.GetBizItem().UserID] >= maxAttrSecClick
}

func (hcf *HourClickFilter) getAttrSecClickLimit(item *model.FrameItem) int64 {
	deliverConf := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf
	if deliverConf == nil {
		return 0
	}
	if deliverConf.IsOpenSmoothAttr == 0 {
		return 0
	}

	t := time.Now()
	global7DSecondClickRatio, global1DSecondClickRatio := hcf.GlobalClick.Get()
	sec := t.Format("20060102150405")

	if v, ok := global7DSecondClickRatio[sec]; ok && v > 0 {
		return int64(math.Floor(float64(deliverConf.AttrHourClickLimit) * v))
	}

	if v, ok := global1DSecondClickRatio[sec]; ok && v > 0 {
		return int64(math.Floor(float64(deliverConf.AttrHourClickLimit) * v))
	}

	return int64(math.Floor(float64(deliverConf.AttrHourClickLimit) / 3600))
}
