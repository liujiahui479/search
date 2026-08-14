package resource

import (
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/abdb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/logdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/one-rpc-go/thrift-topic-go/topic_go_thrift/follow"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/thrift-go/qa_go_thrift"
	"git.in.zhihu.com/thrift-go/video_board_thrift"
	"github.com/chenyanchen/db"
	"slices"
)

func (r *resource) getAbKV(name string) (db.KV[abdb.Key, map[string]string], error) {
	resource, ok := r.abKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.AbKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newAbKV(r.options.AbKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.abKV[name] = resource
	return resource, nil
}

func (r *resource) getContentFeatureBatchKV(name string) (db.BatchKV[model.FrameUniqueID, *feature.ContentInfo], error) {
	resource, ok := r.contentFeatureBatchKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.ContentFeatureBatchKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newContentFeatureBatchKV(r.options.ContentFeatureBatchKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.contentFeatureBatchKV[name] = resource
	return resource, nil
}

func (r *resource) getContentTagBatchKV(name string) (db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile], error) {
	resource, ok := r.contentTagBatchKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.ContentTagBatchKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newContentTagBatchKV(r.options.ContentTagBatchKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.contentTagBatchKV[name] = resource
	return resource, nil
}

func (r *resource) getFeatureService(name string) (serving.FeatureServiceClient, error) {
	resource, ok := r.featureService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.FeatureService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newFeatureService(r.options.FeatureService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.featureService[name] = resource
	return resource, nil
}

func (r *resource) getFollowService(name string) (follow.FollowService, error) {
	resource, ok := r.followService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.FollowService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newFollowService(r.options.FollowService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.followService[name] = resource
	return resource, nil
}

func (r *resource) getLogKV(name string) (db.KV[logdb.Key, *feature.FeatureSet], error) {
	resource, ok := r.logKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.LogKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newLogKV(r.options.LogKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.logKV[name] = resource
	return resource, nil
}

func (r *resource) getPredictService(name string) (serving.PredictServiceClient, error) {
	resource, ok := r.predictService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.PredictService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newPredictService(r.options.PredictService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.predictService[name] = resource
	return resource, nil
}

func (r *resource) getQaService(name string) (qa_go_thrift.QaService, error) {
	resource, ok := r.qaService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.QaService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newQaService(r.options.QaService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.qaService[name] = resource
	return resource, nil
}

func (r *resource) getRedis(name string) (redis.Client, error) {
	resource, ok := r.redis[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.Redis, func(opt option.Resource[option.Redis]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newRedis(r.options.Redis[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.redis[name] = resource
	return resource, nil
}

func (r *resource) getTagService(name string) (tag_core.TagServiceClient, error) {
	resource, ok := r.tagService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.TagService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newTagService(r.options.TagService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.tagService[name] = resource
	return resource, nil
}

func (r *resource) getUserCoreService(name string) (user_core.UserServiceClient, error) {
	resource, ok := r.userCoreService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.UserCoreService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newUserCoreService(r.options.UserCoreService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.userCoreService[name] = resource
	return resource, nil
}

func (r *resource) getUserFeatureKV(name string) (db.KV[int64, *feature.UserInfo], error) {
	resource, ok := r.userFeatureKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.UserFeatureKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newUserFeatureKV(r.options.UserFeatureKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.userFeatureKV[name] = resource
	return resource, nil
}

func (r *resource) getUserTagKV(name string) (db.KV[int64, *tag_core.ObjectProfile], error) {
	resource, ok := r.userTagKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.UserTagKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newUserTagKV(r.options.UserTagKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.userTagKV[name] = resource
	return resource, nil
}

func (r *resource) getVideoKV(name string) (db.BatchKV[int64, *video_board_thrift.Video], error) {
	resource, ok := r.videoKV[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.VideoKV, func(opt option.Resource[option.KV]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newVideoKV(r.options.VideoKV[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.videoKV[name] = resource
	return resource, nil
}

func (r *resource) getVideoService(name string) (video_board_thrift.VideoBoardService, error) {
	resource, ok := r.videoService[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.VideoService, func(opt option.Resource[option.Service]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newVideoService(r.options.VideoService[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.videoService[name] = resource
	return resource, nil
}

func (r *resource) getZagDriver(name string) (zagDriver, error) {
	resource, ok := r.zagDriver[name]
	if ok {
		return resource, nil
	}
	index := slices.IndexFunc(r.options.ZagDriver, func(opt option.Resource[option.ZagDriver]) bool {
		return opt.Name == name
	})
	if index == -1 {
		return nil, errorResourceNotFound(name)
	}
	resource, err := r.newZagDriver(r.options.ZagDriver[index])
	if err != nil {
		return nil, errorCreateResource(name, err)
	}
	r.zagDriver[name] = resource
	return resource, nil
}
