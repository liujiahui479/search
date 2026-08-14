package contenttagdb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
)

type TagFeatureRPCKV struct {
	Service      tag_core.TagServiceClient `inject:"service"`
	SceneCode    string                    `inject:"sceneCode"`
	AppGroupCode string                    `inject:"appGroupCode"`
	Cache        cache.Cache               `inject:"cache"`
}

func (r *TagFeatureRPCKV) Get(ctx context.Context, keys []model.FrameUniqueID) (map[model.FrameUniqueID]*tag_core.ObjectProfile, error) {
	if len(keys) == 0 {
		return make(map[model.FrameUniqueID]*tag_core.ObjectProfile), nil
	}

	req := r.buildRequest(keys)

	res, err := r.Service.BatchGetTag(ctx, req)
	if err != nil {
		return nil, err
	}
	resMap := make(map[model.FrameUniqueID]*tag_core.ObjectProfile, len(keys))

	for _, tagFeature := range res.GetProfile() {
		resMap[model.FrameUniqueID{Id: tagFeature.ObjIdentity.Id, DocType: convertContentType2DocType(tagFeature.ObjIdentity.ObjType)}] = tagFeature
	}

	for _, key := range keys {
		if _, ok := resMap[key]; !ok {
			statsd.Increment(tagFeatureEmptyCount)
			resMap[key] = &tag_core.ObjectProfile{}
		}
	}

	return resMap, nil
}

func (r *TagFeatureRPCKV) Set(ctx context.Context, kvs map[model.FrameUniqueID]*tag_core.ObjectProfile) error {
	return nil
}

func (r *TagFeatureRPCKV) Del(ctx context.Context, keys []model.FrameUniqueID) error {
	return nil
}

func (r *TagFeatureRPCKV) buildRequest(keys []model.FrameUniqueID) *tag_core.BatchGetTagRequest {
	objParams := make([]*tag_core.ObjParams, 0, len(keys))
	for _, itemKey := range keys {
		objParams = append(objParams, &tag_core.ObjParams{ObjID: strconv.FormatInt(itemKey.Id, 10), ObjType: convertContentType(itemKey.DocType)})
	}
	return &tag_core.BatchGetTagRequest{
		ObjParams:    objParams,
		SceneCode:    r.SceneCode,
		AppGroupCode: r.AppGroupCode,
	}
}

func (r *TagFeatureRPCKV) InitKV(config map[string]string) (any, error) {
	if r.Cache.Capacity > 0 {
		return cache.NewBatchCache(r.Cache, r)
	}
	return r, nil
}

func NewBatchRPC(service tag_core.TagServiceClient, sceneCode string, appGroupCode string) *TagFeatureRPCKV {
	return &TagFeatureRPCKV{
		Service:      service,
		SceneCode:    sceneCode,
		AppGroupCode: appGroupCode,
	}
}

func convertContentType(contentType content.DocType_Type) tag_core.ObjType_Type {
	switch contentType {
	case content.DocType_Answer:
		return tag_core.ObjType_Answer
	case content.DocType_Article:
		return tag_core.ObjType_Article
	case content.DocType_Question:
		return tag_core.ObjType_Question
	case content.DocType_ZVideo:
		return tag_core.ObjType_ZVideo
	case content.DocType_Ad:
		return tag_core.ObjType_AD
	default:
		return tag_core.ObjType_Unknown
	}
}

func convertContentType2DocType(tye tag_core.ObjType_Type) content.DocType_Type {
	switch tye {
	case tag_core.ObjType_Answer:
		return content.DocType_Answer
	case tag_core.ObjType_Article:
		return content.DocType_Article
	case tag_core.ObjType_Question:
		return content.DocType_Question
	case tag_core.ObjType_ZVideo:
		return content.DocType_ZVideo
	case tag_core.ObjType_AD:
		return content.DocType_Ad
	default:
		return content.DocType_Unknown
	}
}

const (
	tagFeatureEmptyCount = "plutus.db.itemtagfeaturekv.feature.empty.count"
)
