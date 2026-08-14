package vipfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"github.com/chenyanchen/db"
)

type VIPFilterLogic struct {
	*filter.TelemetryFilter

	apolloKV db.KV[string, []int64]
}

func NewVIPFilterLogic(
	name string,
	config map[string]string,
	apolloKV db.KV[string, []int64],
) *VIPFilterLogic {
	f := &VIPFilterLogic{
		TelemetryFilter: filter.NewTelemetryFilter(name, config),
		apolloKV:        apolloKV,
	}
	f.TelemetryFilterFunc = f.Filter
	return f
}

func (v *VIPFilterLogic) InitLogic(name string, config map[string]string) (any, error) {
	v.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	v.TelemetryFilterFunc = v.Filter
	return v, nil
}

func (v *VIPFilterLogic) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adZoneID := requestCtx.GetBizContext().ZoneID
	if adZoneID != modelZone.AdZoneAppLaunch {
		return items, nil
	}
	vipType := plutusModel.GetVIPType(ctx, user)
	if vipType != int64(assigner_engine_thrift.VipType_SVIP) {
		return items, nil
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if v.check(ctx, item) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (v *VIPFilterLogic) check(ctx context.Context, item *model.FrameItem) bool {
	if slices.Contains(internalAgents, plutusModel.GetIndexAd(ctx, item).GetAgentID()) {
		return false
	}
	return plutusModel.GetCreativeInfo(ctx, item).AdSign == zone.AdSignHide
}
