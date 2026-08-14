package userembtransdb

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/db"
)

type UserEmbTransKV struct {
	Rdb redis.Client `inject:"redis"`
}

func (u *UserEmbTransKV) InitKV(config map[string]string) (any, error) {
	return u, nil
}

func (u *UserEmbTransKV) Get(ctx context.Context, memberID int64) (*serving.PBVector, error) {
	cacheKey := strconv.FormatInt(memberID, 10)
	resp, err := u.Rdb.Get(ctx, cacheKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, db.ErrNotFound
		}
		return nil, err
	}
	valueListStr := strings.Split(resp, ",")
	valueList := make([]float64, 0, dim)
	for _, value := range valueListStr {
		floatValue, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, err
		}
		valueList = append(valueList, floatValue)
	}
	if len(valueList) != dim {
		return nil, errors.New("dim error")
	}

	return &serving.PBVector{
		Type:  serving.DataType_DT_FLOAT,
		Value: valueList,
	}, nil
}

func (u *UserEmbTransKV) Set(ctx context.Context, k int64, v *serving.PBVector) error {
	return nil
}

func (u *UserEmbTransKV) Del(ctx context.Context, k int64) error {
	return nil
}

func New(rdb redis.Client) *UserEmbTransKV {
	return &UserEmbTransKV{Rdb: rdb}
}

const dim = 420
