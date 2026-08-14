package freqfilter

import (
	"context"
	"slices"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

// @TYPE: filter
type DeliverFilter struct {
	*filter.TelemetryFilter

	Interval int64              `config:"interval"`
	TokenKV  *tokendb.MysqlKV   `inject:"tokenKV"`
	XGConfig *xgconfig.XGConfig `inject:"xg_config"`
}

func (df *DeliverFilter) InitLogic(name string, config map[string]string) (any, error) {
	df.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	df.TelemetryFilterFunc = df.filter
	return df, nil
}

func (df *DeliverFilter) filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppRewardSelfWelfare {
		return items, nil
	}

	result := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if df.check(requestCtx, item) {
			result = append(result, item)
		}
	}
	return result, nil
}

func (df *DeliverFilter) check(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {
	if df.TokenKV.No5311Freq(item.GetBizItem().UserID) {
		return true
	}
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed && requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid &&
		df.XGConfig.NewInstallRetargetConfig()[pandoraItem.IndexAd.GetProductUUID()] != nil &&
		slices.Contains(pandoraCtx.NewInstallRetargetData.PackageNameList, pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)) {
		return true
	}
	_, ok := pandoraCtx.Deliver.Config[item.GetBizItem().UserID]
	if !ok {
		return true
	}
	return pandoraCtx.Deliver.DeliverXTime[item.GetBizItem().UserID]+df.Interval < requestCtx.GetBizContext().Timestamp.Unix()
}
