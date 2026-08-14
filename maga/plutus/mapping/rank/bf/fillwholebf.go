package bf

import (
	"context"
	"fmt"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/commondb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

type FillWholeBfLogic struct {
	*mapping.Logger

	CommonMgetRedisKv db.BatchKV[string, string] `inject:"commonMgetRedisKv"`
}

func (f *FillWholeBfLogic) InitLogic(name string, cfg map[string]string) (any, error) {
	f.Logger = mapping.NewLogger(name, cfg)
	f.LogFunc = f.fill
	return f, nil
}

func (f *FillWholeBfLogic) fill(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	date := requestCtx.GetBizContext().Timestamp.Format("20060102")
	bfTypes := []string{WholeBFZone, InternalBFZone, ExternalBFZone}
	keyItemMap := make(map[string][]*model.FrameItem, len(items))
	keyBfTypeMap := make(map[string]string, len(items)*len(bfTypes))
	redisKeys := make([]string, 0, len(items)*len(bfTypes))

	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.BudgetFactor.WholeCmstBf = 1.0
		pandoraItem.BudgetFactor.InnerCmstBf = 1.0
		pandoraItem.BudgetFactor.OuterCmstBf = 1.0
		for _, bfType := range bfTypes {
			key := fmt.Sprintf(redisKeyFormat, bfType, date, item.GetBizItem().AdID)
			if _, ok := keyItemMap[key]; !ok {
				redisKeys = append(redisKeys, key)
				keyBfTypeMap[key] = bfType
			}
			keyItemMap[key] = append(keyItemMap[key], item)
		}
	}

	if len(redisKeys) == 0 {
		return items, nil
	}

	result, err := f.CommonMgetRedisKv.Get(ctx, redisKeys)
	if err != nil {
		log.Errorf(ctx, "FillWholeBfLogic mget error: %v", err)
		return items, nil
	}

	for key, itemList := range keyItemMap {
		wholeBf := float32(1.0)
		if val, ok := result[key]; ok && !commondb.IsNegativeCacheValue(val) {
			wholeBf = cast.ToFloat32(val)
		}
		bfType := keyBfTypeMap[key]
		for _, item := range itemList {
			pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
			switch bfType {
			case WholeBFZone:
				pandoraItem.BudgetFactor.WholeCmstBf = wholeBf
			case InternalBFZone:
				pandoraItem.BudgetFactor.InnerCmstBf = wholeBf
			case ExternalBFZone:
				pandoraItem.BudgetFactor.OuterCmstBf = wholeBf
			}
		}
	}

	return items, nil
}
