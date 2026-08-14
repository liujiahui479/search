package deliver

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"git.in.zhihu.com/go/cafe/config"

	"github.com/chenyanchen/db"
)

// @TYPE: user
type DeliverTargetLogic struct {
	*target.Logger

	Ray   *tokendb.MysqlKV             `inject:"deliverUserKV"`
	RtaKV db.KV[int64, *rtadb.RTAInfo] `inject:"rtaKV"`
}

func (d *DeliverTargetLogic) InitLogic(name string, config map[string]string) (any, error) {
	d.Logger = target.NewLogger(name, config)
	d.LogFunc = d.deliver
	return d, nil
}

func (d *DeliverTargetLogic) deliver(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if config.GetInt("deliver_switch", 0) == 0 {
		return nil
	}

	udc := d.getDeliverUser()
	if len(udc) == 0 {
		return nil
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.Config = d.filterUser(ctx, requestCtx, udc)
	return nil
}

func (d *DeliverTargetLogic) getDeliverUser() map[int64]*tokendb.UserDeliverConf {
	return d.Ray.GetView5311()
}

func (d *DeliverTargetLogic) filterUser(ctx context.Context, requestCtx *model.FrameRequestContext, udc map[int64]*tokendb.UserDeliverConf) map[int64]*tokendb.UserDeliverConf {
	ret := make(map[int64]*tokendb.UserDeliverConf, len(udc))
	for id, cfg := range udc {
		if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneMAU {
			if info, _ := d.RtaKV.Get(ctx, id); info != nil {
				continue
			}
		}
		ret[id] = cfg
	}
	return ret
}
