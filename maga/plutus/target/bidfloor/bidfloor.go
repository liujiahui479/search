package bidfloor

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/zonedb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/chenyanchen/db"
)

type BidFloorLogic struct {
	*target.Logger

	ZoneKV db.KV[int64, *zonedb.Zone] `inject:"zoneKV"`
}

func NewBidFloorLogic(name string, config map[string]string, zoneKV db.KV[int64, *zonedb.Zone]) *BidFloorLogic {
	res := &BidFloorLogic{
		Logger: target.NewLogger(name, config),
		ZoneKV: zoneKV,
	}
	res.LogFunc = res.bidFloor
	return res
}

func (b *BidFloorLogic) InitLogic(name string, config map[string]string) (any, error) {
	b.Logger = target.NewLogger(name, config)
	b.LogFunc = b.bidFloor
	return b, nil
}

func (b *BidFloorLogic) bidFloor(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	zoneInfo, _ := b.ZoneKV.Get(ctx, zoneID)
	if zoneInfo == nil || zoneInfo.CpcBidFloor < 0 || zoneInfo.CpmBidFloor < 0 {
		log.Errorf(ctx, "get bidfloor by zone[%d]", zoneID)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor = -1
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor = -1
		return nil
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpcBidFloor = zoneInfo.CpcBidFloor

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CpmBidFloor = zoneInfo.CpmBidFloor

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPCSecondBidFloor = zoneInfo.OCPCSecondBidFloor

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).OCPMSecondBidFloor = zoneInfo.OCPMSecondBidFloor

	statsd.TimeInMilliseconds(fmt.Sprintf("%s.bid_floor.%d.cpc", zae.Service(), zoneID), zoneInfo.CpcBidFloor)
	statsd.TimeInMilliseconds(fmt.Sprintf("%s.bid_floor.%d.cpm", zae.Service(), zoneID), zoneInfo.CpmBidFloor)
	statsd.TimeInMilliseconds(fmt.Sprintf("%s.bid_floor.%d.ocpc", zae.Service(), zoneID), zoneInfo.OCPCSecondBidFloor)
	statsd.TimeInMilliseconds(fmt.Sprintf("%s.bid_floor.%d.ocpm", zae.Service(), zoneID), zoneInfo.OCPMSecondBidFloor)
	return nil
}
