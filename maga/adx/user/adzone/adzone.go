package adzone

import (
	"context"

	"github.com/chenyanchen/db"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: user
type AdZone struct {
	*user.Logger

	AdxAdZoneKV   db.KV[int64, *adxadzone.AdxAdZone]     `inject:"adx_ad_zone_kv"`
	ZhihuAdZoneKV db.KV[int64, *zhihuadzone.ZhiHuAdZone] `inject:"zhihu_ad_zone_kv"`
}

func (a *AdZone) InitLogic(name string, config map[string]string) (any, error) {
	a.Logger = user.NewLogger(name, config)
	a.LogFunc = a.Zone
	return a, nil
}

func (a *AdZone) Zone(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	zoneID := requestCtx.GetBizContext().ZoneID
	adxZone, _ := a.AdxAdZoneKV.Get(ctx, zoneID)
	if adxZone != nil && adxZone.Status == adxContext.StatusDataValid {
		adxCtx.AdxAdZone = adxZone
	}
	zhiHuZone, _ := a.ZhihuAdZoneKV.Get(ctx, zoneID)
	if zhiHuZone != nil && zhiHuZone.Status == adxContext.StatusDataValid {
		adxCtx.ZhihuAdZone = zhiHuZone
	}
	return nil
}
