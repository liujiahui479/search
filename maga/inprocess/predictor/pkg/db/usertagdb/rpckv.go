package usertagdb

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

type userTagFeatureKV struct {
	service tag_core.TagServiceClient

	sceneCode    string
	appGroupCode string
}

func (r *userTagFeatureKV) Get(ctx context.Context, k int64) (*tag_core.ObjectProfile, error) {

	batchGetUserRequest := r.buildRequest(k)

	objectProfiles, err := r.service.BatchGetTag(ctx, batchGetUserRequest)
	if err != nil {
		log.Info(ctx, "UserTagFeatureLogic rpc call failed")
		return nil, err
	}

	if len(objectProfiles.GetProfile()) == 0 {
		statsd.Increment(tagFeatureEmptyCount)
		return &tag_core.ObjectProfile{}, nil
	}

	return objectProfiles.GetProfile()[0], nil
}

func (r *userTagFeatureKV) buildRequest(memberID int64) *tag_core.BatchGetTagRequest {
	objParams := make([]*tag_core.ObjParams, 0, 1)
	objType := tag_core.ObjType_User
	objParams = append(objParams, &tag_core.ObjParams{ObjID: strconv.FormatInt(memberID, 10), ObjType: objType})
	return &tag_core.BatchGetTagRequest{
		ObjParams:    objParams,
		SceneCode:    r.sceneCode,
		AppGroupCode: r.appGroupCode,
	}
}

func (r *userTagFeatureKV) Set(ctx context.Context, k int64, v *tag_core.ObjectProfile) error {
	return nil
}

func (r *userTagFeatureKV) Del(ctx context.Context, k int64) error {
	return nil
}

func New(service tag_core.TagServiceClient, sceneCode string, appGroupCode string) *userTagFeatureKV {
	return &userTagFeatureKV{
		service:      service,
		sceneCode:    sceneCode,
		appGroupCode: appGroupCode,
	}
}

const (
	tagFeatureEmptyCount = "plutus.db.usertagfeaturekv.feature.empty.count"
)
