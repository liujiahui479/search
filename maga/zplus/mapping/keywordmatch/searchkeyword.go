package keywordmatch

import (
	"context"

	"git.in.zhihu.com/thrift-go/content_deliver_index_thrift/ad_keyword_match"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type KeywordMatcher struct {
	*mapping.Paginator

	Service ad_keyword_match.AdKeywordMatchService `inject:"keywordMatchService"`
}

func NewKeywordMatcher(name string, config map[string]string, keywordMatchService ad_keyword_match.AdKeywordMatchService) *KeywordMatcher {
	logic := &KeywordMatcher{
		Paginator: mapping.NewPaginator(name, config),
		Service:   keywordMatchService,
	}

	logic.Func = logic.bizMapping

	return logic
}

func (l *KeywordMatcher) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.bizMapping

	return l, nil
}

func (l *KeywordMatcher) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	creativeIDs := make([]int64, 0, len(items))

	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.Creative.IsBuySearchKeyword == 0 {
			continue
		}
		creativeIDs = append(creativeIDs, item.GetBizItem().CreativeID)
	}

	query := zplusContext.ZplusContext3(requestCtx).Features.QueryInfo
	segments := make([]string, 0, len(query.Segments)+1)
	segments = append(segments, query.Segments...)
	segments = append(segments, query.Query)

	req := &ad_keyword_match.GetSearchKeywordHighestPriceByCreativeIDsRequest{
		CreativeIDs: creativeIDs,
		Query:       &query.Query,
		Segment:     segments,
	}
	resp, err := l.Service.GetSearchKeywordHighestPriceByCreativeIDs(ctx, req)
	if err != nil {
		return items, err
	}

	results := resp.GetItems()
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if result, ok := results[item.GetBizItem().CreativeID]; ok {
			bizItem.GetBusiness().SearchMatchKeyword = result
		}
	}

	return items, nil
}
