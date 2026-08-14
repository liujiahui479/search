package blackinfo

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/blackdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/riskcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"

	"github.com/chenyanchen/db"
)

type BlackLogic struct {
	*target.Logger

	BlackKV db.KV[int64, blackdb.Val]     `inject:"blackKV"`
	RiskKV  db.KV[riskcontroldb.Key, any] `inject:"riskControlKV"`
}

func NewBlackLogic(name string, config map[string]string, blackKV db.KV[int64, blackdb.Val], riskKV db.KV[riskcontroldb.Key, any]) *BlackLogic {
	res := &BlackLogic{
		Logger:  target.NewLogger(name, config),
		BlackKV: blackKV,
		RiskKV:  riskKV,
	}
	res.LogFunc = res.black
	return res
}

func (b *BlackLogic) InitLogic(name string, config map[string]string) (any, error) {
	b.Logger = target.NewLogger(name, config)
	b.LogFunc = b.black
	return b, nil
}

func (b *BlackLogic) black(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	cityCode := requestCtx.GetBizContext().CityCode
	zoneID := requestCtx.GetBizContext().ZoneID
	memberID := plutusModel.GetMemberID(ctx, user)

	plutusModel.SetUserType(ctx, user, plutusModel.UserTypeActive)

	if memberID > 0 {
		if pu, _ := b.BlackKV.Get(ctx, memberID); pu.IsExist {
			plutusModel.SetUserType(ctx, user, plutusModel.UserTypePU)
			plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).AdvertiserBlack = pu.UserIDs
		}
	}

	if black := b.zoneProductAreaBlack(ctx, cityCode, zoneID); len(black) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductIDBlack = black
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ProductUIDBlack = b.zoneBlackProductUID(ctx, zoneID)
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).IndustryBlack = b.zoneBlackIndustry(ctx, zoneID)

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SupportTargetType = b.zoneSupportTargetType(ctx, zoneID)
	return nil
}

func (b *BlackLogic) zoneProductAreaBlack(ctx context.Context, cityCode, zoneID int64) map[int64]struct{} {
	var cityBlack map[int64]struct{}
	var provinceBlack map[int64]struct{}
	var zoneBlack map[int64]struct{}

	if cityCode > 0 {
		if areas, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
			ItemID:   cityCode,
			ItemType: plutusModel.RiskControlAreaID,
		}); err == nil && areas != nil {
			cityBlack, _ = areas.(map[int64]struct{})
		}
		if (cityCode)%text.N1W != 0 {
			if areas, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
				ItemID:   (cityCode) / text.N1W * text.N1W,
				ItemType: plutusModel.RiskControlAreaID,
			}); err == nil && areas != nil {
				provinceBlack, _ = areas.(map[int64]struct{})
			}
		}
	}
	if products, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
		ItemID:   zoneID,
		ItemType: plutusModel.RiskControlProductID,
	}); err == nil && products != nil {
		zoneBlack, _ = products.(map[int64]struct{})
	}
	length := len(cityBlack) + len(provinceBlack) + len(zoneBlack)
	if length == 0 {
		return nil
	}
	ret := make(map[int64]struct{}, length)
	for k, v := range cityBlack {
		ret[k] = v
	}
	for k, v := range provinceBlack {
		ret[k] = v
	}
	for k, v := range zoneBlack {
		ret[k] = v
	}
	return ret
}

func (b *BlackLogic) zoneBlackProductUID(ctx context.Context, zoneID int64) map[int64]struct{} {
	if productUIDs, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
		ItemID:   zoneID,
		ItemType: plutusModel.RiskControlZoneProductUID,
	}); err == nil && productUIDs != nil {
		return productUIDs.(map[int64]struct{})
	}
	return nil
}

func (b *BlackLogic) zoneBlackIndustry(ctx context.Context, zoneID int64) map[int64]struct{} {
	if industry, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
		ItemID:   zoneID,
		ItemType: plutusModel.RiskControlZoneIndustry,
	}); err == nil && industry != nil {
		return industry.(map[int64]struct{})
	}
	return nil
}

func (b *BlackLogic) zoneSupportTargetType(ctx context.Context, zoneID int64) map[string]struct{} {
	if zoneSupportTargetType, err := b.RiskKV.Get(ctx, riskcontroldb.Key{
		ItemID:   zoneID,
		ItemType: plutusModel.RiskControlZoneTarget,
	}); err == nil && zoneSupportTargetType != nil {
		return zoneSupportTargetType.(map[string]struct{})
	}
	return nil
}
