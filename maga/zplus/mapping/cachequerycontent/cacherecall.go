package cachequerycontent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type CacheRecallLogic struct {
	*mapping.Paginator
	Rdb         redis.Client  `inject:"redis"`
	CacheExp    time.Duration `inject:"CacheExpire"`
	CacheNumber int           `inject:"CacheNum"`
}

func NewCacheRecall(name string, config map[string]string, rdb redis.Client, cacheExp time.Duration, cacheNumber int) *CacheRecallLogic {
	res := &CacheRecallLogic{
		Paginator:   mapping.NewPaginator(name, config),
		Rdb:         rdb,
		CacheExp:    cacheExp,
		CacheNumber: cacheNumber,
	}
	res.Func = res.bizMapping
	return res
}

func (r *CacheRecallLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.bizMapping
	return r, nil
}

//nolint:contextcheck
func (r *CacheRecallLogic) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if r.CacheNumber <= 0 || len(items) == 0 {
		return items, nil
	}

	key := fmt.Sprintf(cacheKey, user.ClientId(), zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query)

	contentMap := make(map[string]struct{}, len(items))
	cacheNum := min(r.CacheNumber, len(items))
	for _, item := range items[:cacheNum] {
		bizItem := zplusItem.ZplusItem3(item)
		contentUnit := fmt.Sprintf("%d#%s", bizItem.DocID.Id, convertDocType(bizItem.DocID.DocType))
		contentMap[contentUnit] = struct{}{}
	}
	contentList := make([]string, 0, len(contentMap))
	for k := range contentMap {
		contentList = append(contentList, k)
	}
	contentListStr := strings.Join(contentList, ",")

	_, err := r.Rdb.Set(context.Background(), key, contentListStr, r.CacheExp).Result()
	if err != nil {
		return items, err
	}

	return items, nil
}

const (
	cacheKey = "prefix:cache_result,client_id:%s,query:%s"
)

func convertDocType(docType content.DocType_Type) string {
	switch docType {
	case content.DocType_Answer:
		return "answer"
	case content.DocType_Article:
		return "post"
	case content.DocType_ZVideo:
		return "zvideo"
	case content.DocType_Pin:
		return "pin"
	default:
		return "unknow"
	}
}
