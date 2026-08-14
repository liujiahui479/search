package contentfeaturedb

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

type itemFeaturePRCKV struct {
	client serving.FeatureServiceClient

	sceneCode string
}

func (r *itemFeaturePRCKV) Get(ctx context.Context, keys []model.FrameUniqueID) (map[model.FrameUniqueID]*feature.ContentInfo, error) {
	if len(keys) == 0 {
		return make(map[model.FrameUniqueID]*feature.ContentInfo), nil
	}

	docIds := make([]*content.DocIdentity, 0)
	for _, k := range keys {
		docIds = append(docIds, &content.DocIdentity{
			Id:      k.Id,
			DocType: k.DocType,
		})
	}

	req := &serving.BatchGetFeatureInfoRequest{
		Ids:       docIds,
		SceneCode: r.sceneCode,
	}
	resp, err := r.client.BatchGetFeatureInfo(ctx, req)
	if err != nil {
		return nil, err
	}

	res := make(map[model.FrameUniqueID]*feature.ContentInfo)
	for _, info := range resp.GetFeatureInfos() {
		if info.ContentInfo == nil {
			statsd.Increment(featureEmptyCount)
		}
		res[model.FrameUniqueID{
			Id:      info.Id.Id,
			DocType: info.Id.DocType,
		}] = info.ContentInfo
	}

	return res, nil
}

func (r *itemFeaturePRCKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]*feature.ContentInfo) error {
	return nil
}

func (r *itemFeaturePRCKV) Del(ctx context.Context, keys []model.FrameUniqueID) error {
	return nil
}

func New(client serving.FeatureServiceClient, sceneCode string) *itemFeaturePRCKV {
	return &itemFeaturePRCKV{
		client:    client,
		sceneCode: sceneCode,
	}
}

const (
	featureEmptyCount = "plutus.db.itemfeaturekv.feature.empty.count"
)
