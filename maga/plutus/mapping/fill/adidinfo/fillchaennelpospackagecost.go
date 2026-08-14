package adidinfo

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/adidinfodb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
)

// @TYPE: mapping
type FillCPPPAdidCostLogic struct {
	*mapping.Logger

	AdidInfoKV db.KV[string, map[string]string] `inject:"adidInfoKV3"`
}

func (f *FillCPPPAdidCostLogic) InitLogic(name string, cfg map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, cfg)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillCPPPAdidCostLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	channelType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType

	statsd.Increment(fmt.Sprintf("plutus-adserver-tower.fill_cppp_adid_cost.channel_type.%d", channelType))
	if channelType != plutusContext.ChannelTypeProbe {
		return items, nil
	}

	redisCtx := context.Background()

	slices.PaginateWithoutRet(items, text.N100, func(m []*model.FrameItem) {
		for _, item := range m {
			adID := plutusModel.GetAdID(ctx, item)
			if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() != creativedb.TargetTypeQuickApp {
				continue
			}
			co, ok := f.getCOCost(redisCtx, adID, channelType, requestCtx)

			if !ok || co < 0 {
				continue
			}
			plutusItem.PlutusItem(item.GetBizItem().Pandora).ChannelPosPackageAdidCost = co
		}
	})
	return items, nil
}

func (f *FillCPPPAdidCostLogic) getCOCost(ctx context.Context, adID int64, channelType int, requestCtx *model.FrameRequestContext) (float32, bool) {

	channel := requestCtx.GetBizContext().ChannelID

	posId := requestCtx.GetBizContext().ThirdZoneID

	date := time.Now().Format("20060102")

	redisKey := fmt.Sprintf("ad-effect:quick-app-ad-channel:%s:%d:%d:%s:%d", date, adID, channel, posId, channelType)

	cost, ok := getCOCostByRedisKey(ctx, f.AdidInfoKV, redisKey)

	return cost, ok
}

func getCOCostByRedisKey(ctx context.Context, kv db.KV[string, map[string]string], redisKey string) (float32, bool) {
	m, err := kv.Get(ctx, redisKey)
	if err != nil || len(m) == 0 {
		return 0, false
	}

	vStr, ok := m[adidinfodb.FieldCO]
	if !ok || vStr == "" {
		return 0, false
	}

	v, parseErr := strconv.ParseFloat(vStr, 32)
	if parseErr != nil {
		return 0, false
	}
	return float32(v), true
}
