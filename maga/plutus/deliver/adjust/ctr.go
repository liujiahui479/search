package adjust

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/go/box/statsd"
)

// @TYPE: mapping
type AdjustCTR struct {
	*model.FrameMappingLogic
}

func (aj *AdjustCTR) InitLogic(name string, config map[string]string) (any, error) {
	aj.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	aj.MappingFunc = aj.mapping
	return aj, nil
}

func (aj *AdjustCTR) mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		impCount := aj.calculateIMP(requestCtx, item)
		plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.IMPCount = impCount
		if impCount > 1 {
			statsd.Count(fmt.Sprintf("%s.deliver.imp_add.%d.count", zae.Service(), item.GetBizItem().UserID), impCount-1)
		}
	}
	return nil
}

func (aj *AdjustCTR) calculateIMP(requestCtx *model.FrameRequestContext, item *model.FrameItem) int {
	targetCTR := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.UserDeliverConf.TargetCTR
	if targetCTR == 0 {
		return 1
	}

	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	data := pandoraCtx.Deliver.Data[item.GetBizItem().UserID]
	if data == nil || data.User == nil {
		return 1
	}
	creativeCTR := aj.getCreativeTargetCTR(requestCtx, targetCTR, item)
	currentCTR := int(data.User.Click / data.User.View * ctrBase)

	plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.TargetCTR = creativeCTR
	plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.CurrenCTR = currentCTR

	impTrack := len(plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.S2SImpTracks) > 0
	noClick := plutusItem.PlutusItem(item.GetBizItem().Pandora).Deliver.NoClick

	if currentCTR < creativeCTR {
		if impTrack || noClick {
			return 0
		}
		return 1
	}

	if impTrack || noClick {
		return 1
	}

	n := ctrBase / creativeCTR
	if n == 0 || n == 1 {
		return minIMP
	}

	imp := min(minIMP+rand.Intn(n), maxIMP)
	return imp
}

const (
	ctrRange = 300
	ctrBase  = 10000
	minIMP   = 2
	maxIMP   = 5
)

func (aj *AdjustCTR) getCreativeTargetCTR(requestCtx *model.FrameRequestContext, userCfg int, item *model.FrameItem) int {
	t := requestCtx.GetBizContext().Timestamp
	midnight := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local).Unix()
	userMin := userCfg*100 - ctrRange
	userCTR := userMin + rand.New(rand.NewSource(midnight+item.GetBizItem().UserID)).Intn(ctrRange+ctrRange)
	creativeMin := userCTR - ctrRange
	if creativeMin < 0 {
		creativeMin = 0
	}
	return creativeMin + rand.New(rand.NewSource(midnight+item.GetBizItem().CreativeID)).Intn(ctrRange+ctrRange)
}
