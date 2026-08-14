package contentproddb

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	content_thrift "git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/rpc/contentprod"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type ContentProdRPCKV struct {
	ContentProdClient *contentprod.RPCClient `inject:"contentProdRPCClient"`
	Cache             cache.Cache            `inject:"cache"`
}

func NewContentProdRPCKV(client *contentprod.RPCClient) *ContentProdRPCKV {
	return &ContentProdRPCKV{ContentProdClient: client}
}

func (r *ContentProdRPCKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewBatchCache(r.Cache, r)
	}
	return r, nil
}

func (r *ContentProdRPCKV) Get(ctx context.Context, keys []model.FrameUniqueID) (map[model.FrameUniqueID]*content_thrift.ContentWrapper, error) {
	if len(keys) == 0 {
		return make(map[model.FrameUniqueID]*content_thrift.ContentWrapper), nil
	}

	res := make(map[model.FrameUniqueID]*content_thrift.ContentWrapper, len(keys))
	grouped := groupKeysByDocType(keys)
	for docType, groupKeys := range grouped {
		ids := make([]int64, 0, len(groupKeys))
		for _, key := range groupKeys {
			ids = append(ids, key.Id)
		}

		resp := r.ContentProdClient.PaginateGetContentWithField(ctx, docType, ids, 0, contentprod.DefaultPageSize)
		for _, key := range groupKeys {
			if wrapper, ok := resp[key.Id]; ok && wrapper != nil {
				res[key] = wrapper
				continue
			}
			statsd.Increment(contentProdEmptyCount)
			res[key] = &content_thrift.ContentWrapper{}
		}
	}
	return res, nil
}

func (r *ContentProdRPCKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]*content_thrift.ContentWrapper) error {
	return nil
}

func (r *ContentProdRPCKV) Del(ctx context.Context, keys []model.FrameUniqueID) error {
	return nil
}

func groupKeysByDocType(keys []model.FrameUniqueID) map[model.FrameDocType][]model.FrameUniqueID {
	grouped := make(map[model.FrameDocType][]model.FrameUniqueID)
	for _, key := range keys {
		docType, ok := frameDocType(key.DocType)
		if !ok {
			continue
		}
		grouped[docType] = append(grouped[docType], key)
	}
	return grouped
}

func frameDocType(docType content.DocType_Type) (model.FrameDocType, bool) {
	switch docType {
	case content.DocType_Answer:
		return model.FrameDocTypeAnswer, true
	case content.DocType_Article:
		return model.FrameDocTypeArticle, true
	case content.DocType_Question:
		return model.FrameDocTypeQuestion, true
	case content.DocType_ZVideo:
		return model.FrameDocTypeZVideo, true
	case content.DocType_Pin:
		return model.FrameDocTypePin, true
	default:
		return model.FrameDocTypeUnknown, false
	}
}

const contentProdEmptyCount = "zplus_engine.content.prod.kv.empty.count"
