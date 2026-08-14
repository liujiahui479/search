package deviceprice

import (
	"context"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/devicepricedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
)

type DevicePriceLogic struct {
	*target.Logger

	DevicePriceKV db.KV[devicepricedb.Key, int64] `inject:"devicePriceKV"`
}

func (p *DevicePriceLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Logger = target.NewLogger(name, config)
	p.LogFunc = p.get
	return p, nil
}

func (p *DevicePriceLogic) get(
	ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
) error {
	deviceBrand := user.GetBizUser().DeviceInfo.Brand
	deviceModel := user.GetBizUser().DeviceInfo.Model

	if deviceModel == "" && deviceBrand == "" {
		return nil
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid && requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS {
		return nil
	}

	price, _ := p.DevicePriceKV.Get(ctx, devicepricedb.Key{
		Brand: deviceBrand,
		Model: deviceModel,
	})

	plutusModel.SetEquipmentPrice(ctx, user, price)
	return nil
}
