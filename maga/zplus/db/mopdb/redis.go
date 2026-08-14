package mopdb

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type MultiObjectiveKV struct {
	Redis     redis.Client `inject:"redis"`
	CacheConf cache.Cache  `inject:"cache"`
}

type GlobalRelevanceScore struct {
	Quantile []float64
	Avg      float64
}

func (s *MultiObjectiveKV) InitKV(config map[string]string) (any, error) {
	if s.CacheConf.Capacity <= 0 {
		return nil, fmt.Errorf("mopdb redis cache capacity id %d", s.CacheConf.Capacity)
	}
	return cache.NewCache(s.CacheConf, s)
}

func NewMultiObjectiveKV(redis redis.Client) *MultiObjectiveKV {
	return &MultiObjectiveKV{Redis: redis}
}

func (s *MultiObjectiveKV) getQuantile(ctx context.Context, val string) ([]float64, error) {
	arrRes := strings.Split(val, ",")
	quantile := make([]float64, 0, 20)
	for _, str := range arrRes {
		if r, err := strconv.ParseFloat(str, 64); err == nil {
			quantile = append(quantile, r)
		}
	}

	if len(quantile) != 20 {
		log.Errorf(ctx, "[MultiObjectiveKV] quantile length is not 20. %v", quantile)
		return nil, fmt.Errorf("quantile length is not 20. %v", quantile)
	}

	return quantile, nil
}

func (s *MultiObjectiveKV) Get(ctx context.Context, key string) (GlobalRelevanceScore, error) {
	var grs GlobalRelevanceScore
	q, errQ := s.Redis.HGet(ctx, key, "quantile").Result()
	if errQ != nil {
		log.Errorf(ctx, "[MultiObjectiveKV] get quantile err: %+v", errQ)
		return grs, errQ
	}

	v, errV := s.Redis.HGet(ctx, key, "avg").Float64()
	if errV != nil {
		log.Errorf(ctx, "[MultiObjectiveKV] get avg err: %+v", errV)
		return grs, errV
	}

	grs.Avg = v
	if quantile, err := s.getQuantile(ctx, q); err == nil {
		grs.Quantile = quantile
	}

	return grs, nil
}

func (s *MultiObjectiveKV) Set(ctx context.Context, k string, v GlobalRelevanceScore) error {
	return nil
}

func (s *MultiObjectiveKV) Del(ctx context.Context, k string) error {
	return nil
}
