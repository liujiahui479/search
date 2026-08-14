package ottercache

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/maypok86/otter"
)

func NewOtterCache[K comparable, V any](opt option.Cache) *otter.CacheWithVariableTTL[K, V] {
	ctx := context.Background()
	builder, err := otter.NewBuilder[K, V](opt.Capacity)
	if err != nil {
		log.Fatalf(ctx, "new otter cache builder failed %v", err)
	}
	cache1, err := builder.WithVariableTTL().Build()
	if err != nil {
		log.Fatalf(ctx, "new otter cache builder failed %v", err)
	}
	return &cache1
}
