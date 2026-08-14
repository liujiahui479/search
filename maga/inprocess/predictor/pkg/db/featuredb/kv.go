package featuredb

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/zai-proto/ai/common"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	ai "git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"
	"github.com/chenyanchen/db"
	"golang.org/x/exp/rand"
)

type itemFeatureKV struct {
	rdb redis.Client
	rpc ai.UnifiedEmbeddingServiceClient
}

type KeyEmb struct {
	F1 string
	F2 string
}

var _ db.BatchKV[KeyEmb, []float32] = &itemFeatureKV{}

func (c *itemFeatureKV) Get(ctx context.Context, keyComList []KeyEmb) (map[KeyEmb][]float32, error) {
	keyList := make([]string, 0, len(keyComList))
	textList := make([]string, 0, len(keyComList))
	redis_kv := make(map[string]string, len(keyComList))
	for _, ele := range keyComList {
		keyList = append(keyList, ele.F1)
		textList = append(textList, ele.F2)
	}
	statsd.Count("plutus-predictor.do-text-emb.req-items.count", int64(len(keyList)))

	values, err := c.rdb.MGet(ctx, keyList...).Result()
	if err != nil {
		return nil, err
	}
	result := make(map[KeyEmb][]float32, len(values))

	emptyIdxList := make([]int, 0, len(keyList))
	textReqList := make([]*ai.UnifiedEmbeddingRequest, 0, len(keyList))
	textResList := make([]*ai.UnifiedEmbeddingResponse, 0, len(keyList))
	randomNum := rand.Intn(100)

	for index, v := range values {
		switch data := v.(type) {
		case string:
			emb_arr := util.StringToFloat32Arr(data)
			if len(emb_arr) == 512 {
				result[keyComList[index]] = emb_arr
			} else {

				if len(emptyIdxList) > 10 {
					continue
				}
				emptyIdxList = append(emptyIdxList, index)
				req := ai.UnifiedEmbeddingRequest{}
				req.DocType = content.DocType_Text
				req.EmbeddingType = common.EmbeddingType_TextClip512d
				req.Text = textList[index]
				textReqList = append(textReqList, &req)
				continue
			}
		default:

			if len(emptyIdxList) > 10 {
				continue
			}
			emptyIdxList = append(emptyIdxList, index)
			req := ai.UnifiedEmbeddingRequest{}
			req.DocType = content.DocType_Text
			req.EmbeddingType = common.EmbeddingType_TextClip512d
			req.Text = textList[index]
			textReqList = append(textReqList, &req)
		}
	}

	statsd.Count("plutus-predictor.do-text-emb.redis-items.count", int64(len(result)))

	if len(emptyIdxList) == 0 {
		return result, nil
	}

	reqBatch := ai.BatchUnifiedEmbeddingRequest{}
	reqBatch.EmbeddingRequest = textReqList
	responseBatch := &ai.BatchUnifiedEmbeddingResponse{}
	err2 := error(nil)
	if randomNum < 20 {
		responseBatch, err2 = c.rpc.BatchEmbedding(context.Background(), &reqBatch)
		if err2 != nil {
			log.Errorf(ctx, "getCreativeText Batch EmbClip512 error %s", err2)
		} else {
			textResList = responseBatch.EmbeddingResponse
			log.Infof(ctx, "getCreativeText Batch EmbClip512 success %d", len(textResList))
		}
	}

	for index, res := range textResList {
		item_idx := emptyIdxList[index]
		redis_key := keyList[item_idx]
		emb := res.Embedding

		if len(emb) == 0 || emb == nil {

			continue
		}
		redis_kv[redis_key] = util.Float32ArrToString(emb)

		result[keyComList[item_idx]] = emb
	}
	c.rdb.MSet(ctx, redis_kv)
	return result, nil
}

func (c *itemFeatureKV) Set(ctx context.Context, kvs map[KeyEmb][]float32) error {
	return nil
}

func (c *itemFeatureKV) Del(ctx context.Context, keys []KeyEmb) error {
	return nil
}

func NewItemFeatureKV(rdb redis.Client, rpc ai.UnifiedEmbeddingServiceClient) *itemFeatureKV {
	return &itemFeatureKV{
		rdb: rdb,
		rpc: rpc,
	}
}
