package specialdaysecurityFilter

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxspecialdaysecuritydb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/filter"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: filter
type SpecialDaySecurityFilter struct {
	*filter.TelemetryFilter
	SpecialDaySecurity *adxspecialdaysecuritydb.MysqlDB `inject:"special_day_security_db"`
}

func (s *SpecialDaySecurityFilter) InitLogic(name string, config map[string]string) (any, error) {
	s.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	s.TelemetryFilterFunc = s.Filter
	return s, nil
}

func (s *SpecialDaySecurityFilter) Filter(_ context.Context, reqCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	adxCtx := adxContext.AdxContext(reqCtx.GetBizContext().Pandora)
	if adxCtx.SkipFilter(reqCtx) {
		return items, nil
	}
	if reqCtx.GetBizContext().ZoneID != int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH) {
		return items, nil
	}
	for _, item := range items {
		adxIt := adxItem.AdxItem(item.GetBizItem().Pandora)
		if !adxIt.IsFilter() || adxIt.IsGloryPDB() {
			continue
		}
		if adxIt.AdxOrder.GetSaleType() != adxorder.SaleTypeRTB {
			continue
		}
		if len(adxIt.Creatives) == 0 || adxIt.Creatives[0].GetThirdCreativeID() == "" || adxIt.Creatives[0].GetThirdCreativeID() == "0" {
			continue
		}
		if s.SpecialDaySecurity.Get(adxIt.AdxOrder.DspID, adxIt.Creatives[0].GetThirdCreativeID()) {
			adxIt.Reason = adxItem.ThirdSpecialDaySecurity
		}
	}
	return items, nil
}
