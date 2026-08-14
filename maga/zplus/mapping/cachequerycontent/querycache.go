package cachequerycontent

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type CacheQueryContentLogic struct {
	*mapping.Paginator
	Rdb         redis.Client  `inject:"QueryCacheRedis"`
	CacheNumber int           `inject:"CacheNum"`
	CacheExpire time.Duration `inject:"CacheExpire"`

	cacheWhiteList []zplusItem.RecallType
}

func NewQueryCache(name string, config map[string]string, rdb redis.Client, CacheNumber int, CacheExpire time.Duration) *CacheQueryContentLogic {
	res := &CacheQueryContentLogic{
		Paginator:   mapping.NewPaginator(name, config),
		Rdb:         rdb,
		CacheNumber: CacheNumber,
		CacheExpire: CacheExpire,
	}
	res.cacheWhiteList = []zplusItem.RecallType{
		zplusItem.RecalltypePhrase, zplusItem.RecalltypeEmb, zplusItem.RecalltypeTerm,
		zplusItem.RecalltypeRelevanceemb, zplusItem.RecalltypeSim, zplusItem.RecalltypeQuery2item,
	}
	res.Func = res.queryCache
	return res
}

func (r *CacheQueryContentLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.queryCache
	r.cacheWhiteList = []zplusItem.RecallType{
		zplusItem.RecalltypePhrase, zplusItem.RecalltypeEmb, zplusItem.RecalltypeTerm,
		zplusItem.RecalltypeRelevanceemb, zplusItem.RecalltypeSim, zplusItem.RecalltypeQuery2item,
	}
	return r, nil
}

//nolint:contextcheck
func (r *CacheQueryContentLogic) queryCache(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	newCtx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	cacheNumber := r.CacheNumber
	if len(items) < cacheNumber {
		cacheNumber = len(items)
	}

	ids := make([]string, 0, len(items))
	set := make(map[model.FrameUniqueID]struct{}, len(items))
	for idx, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil {
			continue
		}

		if _, ok := set[bizItem.DocID]; ok {
			continue
		}

		if r.needCache(bizItem) {
			ids = append(ids, fmt.Sprintf("%s#%s", strconv.FormatInt(bizItem.DocID.Id, 10), convertDocType(bizItem.DocID.DocType)))
		}

		if idx >= cacheNumber {
			break
		}
	}
	contentListStr := strings.Join(ids, ",")

	redisKey := fmt.Sprintf(cacheQueryKey, zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query)
	_, err := r.Rdb.Set(newCtx, redisKey, contentListStr, r.CacheExpire).Result()
	if err != nil {
		log.Errorf(newCtx, "[setValueToCache] conn send  key: %s err: %+v", redisKey, err)
		statsd.Increment(fmt.Sprintf(statsCacheQueryCnt, "error"))
		return items, err
	}
	return items, nil
}

func (r *CacheQueryContentLogic) needCache(item *item.Item) bool {

	for _, recallType := range item.GetRecall().Types {
		if slices.Contains(r.cacheWhiteList, recallType) {
			return true
		}
	}
	return false
}

const (
	cacheQueryKey      = "query:%s"
	statsCacheQueryCnt = "zplus_engine.redis.cache_query.%s.count"
)
