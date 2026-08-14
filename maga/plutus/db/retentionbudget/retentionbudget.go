package retentionbudget

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type RetentionBudget struct {
	RDB      redis.Client       `inject:"redis"`
	XGConfig *xgconfig.XGConfig `inject:"xg_config"`

	data map[int64]int64
}

func (rb *RetentionBudget) InitKV(config map[string]string) (any, error) {
	rb.load(context.Background())
	go rb.asyncLoad()
	return rb, nil
}

func (rb *RetentionBudget) Get(productUUID int64) int64 {
	return rb.data[productUUID]
}

func (rb *RetentionBudget) asyncLoad() {
	for {
		time.Sleep(10 * time.Minute)
		ctx := context.Background()
		if err := rb.load(ctx); err != nil {
			log.Errorf(ctx, "async load retention budget error: %v", err)
		}
	}
}

func (rb *RetentionBudget) load(ctx context.Context) error {
	dRetentionConfig := rb.XGConfig.DRetentionConfig()
	data := make(map[int64]int64, len(dRetentionConfig))
	now := time.Now()
	for productUUID, cfg := range dRetentionConfig {
		var date string
		switch cfg.N {
		case 1:
			date = now.AddDate(0, 0, -1).Format("20060102")
		case 3:
			date = now.AddDate(0, 0, -2).Format("20060102")
		case 7:
			date = now.AddDate(0, 0, -6).Format("20060102")
		}
		if date == "" {
			log.Errorf(ctx, "get retention budget error: N=%d ", cfg.N)
			continue
		}

		val, err := rb.RDB.HGet(ctx, fmt.Sprintf("ad-effect:product-retain:%s:%d", date, productUUID), "budget").Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue
			}
			log.Errorf(ctx, "get retention budget error: %s", err.Error())
			continue
		}
		bd, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			log.Errorf(ctx, "parse retention budget error: %s", err.Error())
			continue
		}
		data[productUUID] = bd
	}
	rb.data = data
	return nil
}
