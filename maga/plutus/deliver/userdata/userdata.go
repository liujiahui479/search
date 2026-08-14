package userdata

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: user
type UserData struct {
	*model.FrameConsumeLogic

	DeliverUserDataKV *userdatadb.RedisKV `inject:"deliverUserDataKV"`
}

func (ud *UserData) InitLogic(name string, config map[string]string) (any, error) {
	ud.FrameConsumeLogic = model.NewFrameConsumeLogic(name, config)
	ud.ConsumeFunc = ud.fetch
	return ud, nil
}

func (ud *UserData) fetch(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraCtx.Deliver.Data = make(map[int64]*plutusContext.ADData, len(pandoraCtx.Deliver.Config))

	for id, cfg := range pandoraCtx.Deliver.Config {

		if _, ok := pandoraCtx.Deliver.Data[id]; ok {
			continue
		}

		value, err := ud.DeliverUserDataKV.Get(ctx, id, cfg)
		if err != nil {
			log.Errorf(ctx, "deliver: get user data[%d]%s", id, err.Error())
		}
		yesterdayValue, err := ud.DeliverUserDataKV.GetYesterdayData(ctx, id, cfg)
		if err != nil {
			log.Errorf(ctx, "deliver: get yesterday user data[%d]%s", id, err.Error())

		}
		pandoraCtx.Deliver.Data[id] = &plutusContext.ADData{
			User:          value,
			YesterdayUser: yesterdayValue,
		}
	}
	return nil
}
