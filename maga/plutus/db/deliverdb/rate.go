package deliverdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"

	"git.in.zhihu.com/go/base/redis"
)

type Rate struct {
	Five311 float64
	Five208 float64
	Five209 float64

	Close5311 int
	Close5208 int
	Close5209 int
}

type RateDB struct {
	Redis redis.Client     `inject:"redis"`
	Ray   *tokendb.MysqlKV `inject:"deliverUserKV"`

	data map[int64]*Rate
}

func (rd *RateDB) InitKV(config map[string]string) (any, error) {
	if e := rd.updateOnce(); e != nil {
		return nil, e
	}
	rd.update()
	return rd, nil
}

func (rd *RateDB) Get(id int64) *Rate {
	return rd.data[id]
}

func (rd *RateDB) update() {
	go func() {
		for {
			time.Sleep(time.Minute * 5)
			if e := rd.updateOnce(); e != nil {
				log.Errorf(context.Background(), "ratedb: updateonce %s", e.Error())
			}
		}
	}()
}

func (rd *RateDB) updateOnce() error {
	udcs := rd.Ray.GetView5311()
	data := make(map[int64]*Rate, len(udcs))
	for _, udc := range udcs {
		rate := rd.getRateFromRedis(udc.ID)
		if rate != nil {
			data[udc.ID] = rate
		}
	}
	if len(data) > 0 {
		rd.data = data
	}
	return nil
}

func (rd *RateDB) getRateFromRedis(id int64) *Rate {
	ctx := context.Background()
	key := fmt.Sprintf("user_deliver:%d", id)
	vals, e := rd.Redis.HMGet(ctx, key, "rate", "5208_rate", "5209_rate", "close_5311", "close_5208", "close_5209").Result()
	if e != nil && !errors.Is(e, redis.Nil) {
		log.Errorf(ctx, "ratedb: hmget[%s]%s", key, e.Error())
		return nil
	}
	if len(vals) != 6 {
		log.Errorf(ctx, "ratedb: hmget %s return %d", key, len(vals))
		return nil
	}

	return &Rate{
		Five311:   cast.ToFloat64(vals[0]),
		Five208:   cast.ToFloat64(vals[1]),
		Five209:   cast.ToFloat64(vals[2]),
		Close5311: cast.ToInt(vals[3]),
		Close5208: cast.ToInt(vals[4]),
		Close5209: cast.ToInt(vals[5]),
	}
}
