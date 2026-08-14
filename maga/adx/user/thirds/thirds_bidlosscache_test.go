package thirds

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxthirddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/bidlosscachedb"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	modelThird "git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

func TestAppendBidLossCacheRecaller_SkipPrefetch(t *testing.T) {
	expMinutes := map[string]int64{"exp1": 30}
	thirds := &Thirds{
		AdxThird:      &adxthirddb.AdxThird{CacheKV: &bidlosscachedb.RedisKV{}},
		blcExpMinutes: &expMinutes,
	}

	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(&modelContext.Context{
		Prefetch: true,
		Pandora:  &adxContext.Context{},
	})
	requestCtx.GetCommonContext().PutAbMap(bidLossCacheAbMapKey, "exp1")

	adxCtx := &adxContext.Context{}
	thirds.appendBidLossCacheRecaller(requestCtx, model.NewFrameUserData(), adxCtx)
	assert.Empty(t, adxCtx.ThirdRecallers)
}

func TestAppendBidLossCacheRecaller_AppendsWhenNotPrefetch(t *testing.T) {
	expMinutes := map[string]int64{"exp1": 30}
	thirds := &Thirds{
		AdxThird:      &adxthirddb.AdxThird{CacheKV: &bidlosscachedb.RedisKV{}},
		blcExpMinutes: &expMinutes,
	}

	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(&modelContext.Context{
		Prefetch: false,
		Pandora:  &adxContext.Context{},
	})
	requestCtx.GetCommonContext().PutAbMap(bidLossCacheAbMapKey, "exp1")

	adxCtx := &adxContext.Context{}
	thirds.appendBidLossCacheRecaller(requestCtx, model.NewFrameUserData(), adxCtx)
	assert.Len(t, adxCtx.ThirdRecallers, 1)
	assert.NotNil(t, adxCtx.ThirdRecallers[0].Recaller)
	assert.Equal(t, &modelThird.ThirdInfo{}, adxCtx.ThirdRecallers[0].ThirdInfo)
}
