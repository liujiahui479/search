package calibrationdb

import (
	"context"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/go/base/redis"
)

type redisKVErr struct {
	rdb redis.Client
}
type PcocCal struct {
	BoundaryArr [][]float64
	ParamArr    [][]float64
}

func (c *redisKVErr) Get(ctx context.Context, key string) (PcocCal, error) {
	value, err := c.rdb.Get(ctx, key).Result()
	res := PcocCal{}
	if err != nil {
		return res, err
	}

	val_arr := strings.Split(value, "#")

	boundary_arr := make([][]float64, 0, len(val_arr))
	param_arr := make([][]float64, 0, len(val_arr))
	for _, ele_str := range val_arr {

		ele_arr := util.StringToFloat64Arr(ele_str)
		if len(ele_arr) == 4 {
			boundary_arr = append(boundary_arr, ele_arr[0:2])
			param_arr = append(param_arr, ele_arr[2:])
		} else {
			continue
		}
	}
	res = PcocCal{
		BoundaryArr: boundary_arr,
		ParamArr:    param_arr,
	}
	return res, nil
}

func (c *redisKVErr) Set(ctx context.Context, k string, v PcocCal) error {
	return nil
}

func (c *redisKVErr) Del(ctx context.Context, key string) error {
	return nil
}

func NewCaliKV(rdb redis.Client) *redisKVErr {
	return &redisKVErr{
		rdb: rdb,
	}
}
