package relationscoredb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb/paginator"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/thrift-go/search_rel_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

const (
	queryMaxLen       = 30
	statsdTimingRPCV5 = "zplus-engine.timing.bertv2.rpc"
	statsdRPCV5Call   = "zplus-engine.bertv2.rpc.call.%s.count"
)

type RPCKVV5 struct {
	Service  search_rel_thrift.RelService `inject:"queryRelationService"`
	PageSize int                          `inject:"pageSize"`
}

func (r *RPCKVV5) InitKV(config map[string]string) (any, error) {
	return paginator.New[Key, *item.Relation](r, r.PageSize), nil
}

func NewrpcKVV5(service search_rel_thrift.RelService) *RPCKVV5 {
	return &RPCKVV5{
		Service: service,
	}
}

func (r *RPCKVV5) Get(ctx context.Context, titleIDs []Key) (map[Key]*item.Relation, error) {
	timeNow := time.Now()
	defer func() {
		statsd.Timing(statsdTimingRPCV5, time.Since(timeNow))
	}()
	if len(titleIDs) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	statsd.Increment(fmt.Sprintf(statsdRPCV5Call, "request"))
	request, err := r.buildRequest(ctx, titleIDs)
	if err != nil {
		return nil, err
	}

	resp, err := r.Service.Score(ctx, request)
	if err != nil {
		return nil, err
	}
	if len(resp.Rels) != len(titleIDs) {
		return nil, errors.New("response length not equal to request length")
	}
	statsd.Increment(fmt.Sprintf(statsdRPCV5Call, "success"))

	result := make(map[Key]*item.Relation, len(resp.Rels))
	for idx, score := range resp.Rels {
		result[titleIDs[idx]] = &item.Relation{
			RelationScore: score,
			RelPredicted:  true,
		}
	}

	return result, nil
}

func (r *RPCKVV5) buildRequest(ctx context.Context, titleIDs []Key) (*search_rel_thrift.RelRequest, error) {
	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("invalid relationscoredb context")
	}
	query := reqCtx.Query
	if len([]rune(query)) > queryMaxLen {
		query = string([]rune(query)[:queryMaxLen])
	}
	request := &search_rel_thrift.RelRequest{}
	request.Model = search_rel_thrift.Model_BERT_DISTIL_V3
	request.QueryRaw = &query
	request.QueryWords = nil

	titleRawList := make([]string, 0, len(titleIDs))
	for _, id := range titleIDs {
		titleRawList = append(titleRawList, id.Title)
	}
	request.DocsRaw = titleRawList
	return request, nil
}

func (r *RPCKVV5) Set(ctx context.Context, kvs map[Key]*item.Relation) error {
	return nil
}

func (r *RPCKVV5) Del(ctx context.Context, keys []Key) error {
	return nil
}
