package adidinfo

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"github.com/chenyanchen/db"
)

type FillChannelPosAdidCostLogic struct {
	*mapping.Logger

	AdidInfoKV db.KV[string, map[string]string] `inject:"adidInfoKV2"`
}

func (f *FillChannelPosAdidCostLogic) InitLogic(name string, cfg map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, cfg)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillChannelPosAdidCostLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType != plutusContext.ChannelTypeProbe {
		return items, nil
	}

	redisCtx := context.Background()

	slices.PaginateWithoutRet(items, text.N100, func(m []*model.FrameItem) {
		for _, item := range m {
			adID := plutusModel.GetAdID(ctx, item)
			if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() != creativedb.TargetTypeQuickApp {
				continue
			}
			co, ok := f.getCOCost(redisCtx, adID, requestCtx)

			if !ok || co < 0 {
				continue
			}
			plutusItem.PlutusItem(item.GetBizItem().Pandora).ChannelPosAdidCost = co
		}
	})
	return items, nil
}

func (f *FillChannelPosAdidCostLogic) getCOCost(ctx context.Context, adID int64, requestCtx *model.FrameRequestContext) (float32, bool) {
	channel := requestCtx.GetBizContext().ChannelID
	posId := requestCtx.GetBizContext().ThirdZoneID
	date := time.Now().Format("20060102")

	redisKey := fmt.Sprintf("ad-effect:quick-app-ad-channel:%s:%d:%d:%s", date, adID, channel, posId)
	cost, ok := getCOCostByRedisKey(ctx, f.AdidInfoKV, redisKey)

	return cost, ok
}
