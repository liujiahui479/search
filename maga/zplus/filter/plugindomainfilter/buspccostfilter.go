package plugindomainfilter

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	apollo "git.in.zhihu.com/go/cafe/config"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/creativecostdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type BusPcCostFilter struct {
	*filter.TelemetryFilter
	costStartPoint db.KV[string, int]
	costProportion db.KV[string, float64]
	CreativeCostKV db.KV[int64, *creativecostdb.CreativeCost] `inject:"creativeCostKV"`
}

func NewBusPcCostFilter(
	name string,
	config map[string]string,
	costStartPoint db.KV[string, int],
	costProportion db.KV[string, float64],
	creativeCostKV db.KV[int64, *creativecostdb.CreativeCost],
) *BusPcCostFilter {
	filter := &BusPcCostFilter{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		costStartPoint:  costStartPoint,
		costProportion:  costProportion,
		CreativeCostKV:  creativeCostKV,
	}

	filter.TelemetryFilterFunc = filter.Filter
	return filter
}

func (f *BusPcCostFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter

	var e error
	f.costStartPoint, e = genericdb.NewApolloKV(apollo.DefaultNamespace, genericdb.ParseAsInt)
	if e != nil {
		return nil, e
	}

	f.costProportion, e = genericdb.NewApolloKV(apollo.DefaultNamespace, genericdb.ParseAsFloat64)
	if e != nil {
		return nil, e
	}

	return f, nil
}

func (f *BusPcCostFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !user.GetBizUser().DeviceInfo.IsPcRequest() {
		return items, nil
	}

	costStart, err := f.costStartPoint.Get(ctx, apolloPcBusPDomainCostStart)
	costProportion, err2 := f.costProportion.Get(ctx, apolloPcBusPDomainCostProp)
	if err != nil || err2 != nil || costStart <= 0 || costProportion <= 0 || costProportion > 1 {
		log.Warnf(ctx, "[BusPcCostFilter] err: %+v, err2: %+v", err, err2)
		return items, nil
	}

	newItems := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		if !bizItem.Creative.IsBusPluginDomain() {
			newItems = append(newItems, item)
			continue
		}

		cost, err := f.CreativeCostKV.Get(ctx, item.GetBizItem().CreativeID)
		if err != nil || cost == nil {
			continue
		}

		if cost.AppCost < float64(costStart) || cost.PcCost/cost.AppCost > costProportion {
			continue
		}
		newItems = append(newItems, item)
	}
	return newItems, nil
}
