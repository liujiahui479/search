package creative

import (
	"context"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
)

type FillCreativeLogic struct {
	*mapping.Logger

	CreativeKV *creativedb.RedisKV `inject:"creativeKV"`
}

func (f *FillCreativeLogic) InitLogic(name string, config map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, config)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillCreativeLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	now := time.Now()
	zoneID := requestCtx.GetBizContext().ZoneID
	defer func() {
		statsd.Timing(fmt.Sprintf("plutus-adserver-tower.fillcreative.zone.%d.convert.time", zoneID), time.Since(now))
	}()
	pageSize := config.GetInt("FILL_CREATIVE_PAGE_SIZE", text.N100)
	ctx = context.Background()
	allItems := append(items, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Deliver.ItemsRecall...)
	getCreativeFunc := f.CreativeKV.Get
	if requestCtx.GetBizContext().Preview != nil {
		getCreativeFunc = f.CreativeKV.Preview
	}
	slices.PaginateWithoutRet(allItems, pageSize, func(m []*model.FrameItem) {
		for _, item := range m {
			creative, _ := getCreativeFunc(ctx, item.GetBizItem().CreativeID)
			if creative == nil {
				continue
			}
			plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo = creative
		}
	})
	return items, nil
}
