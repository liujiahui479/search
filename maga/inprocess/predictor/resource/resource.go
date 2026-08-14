package resource

import (
	"fmt"

	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/one-rpc-go/thrift-topic-go/topic_go_thrift/follow"
	"git.in.zhihu.com/thrift-go/qa_go_thrift"
	"git.in.zhihu.com/thrift-go/video_board_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/abdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	api "git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/logdb"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
)

func errorUnknownDriver(driver string) error {
	return fmt.Errorf("unknown driver: %s", driver)
}

func errorResourceNotFound(resource string) error {
	return fmt.Errorf("resource not found: %s", resource)
}

func errorCreateResource(resource string, err error) error {
	return fmt.Errorf("create resource %s: %w", resource, err)
}

type resource struct {
	options *option.Options

	redis           map[string]redis.Client
	featureService  map[string]serving.FeatureServiceClient
	tagService      map[string]tag_core.TagServiceClient
	predictService  map[string]serving.PredictServiceClient
	userCoreService map[string]user_core.UserServiceClient
	followService   map[string]follow.FollowService
	videoService    map[string]video_board_thrift.VideoBoardService
	qaService       map[string]qa_go_thrift.QaService

	userFeatureKV         map[string]db.KV[int64, *feature.UserInfo]
	contentFeatureBatchKV map[string]db.BatchKV[model.FrameUniqueID, *feature.ContentInfo]
	contentTagBatchKV     map[string]db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]
	userTagKV             map[string]db.KV[int64, *tag_core.ObjectProfile]
	abKV                  map[string]db.KV[abdb.Key, map[string]string]
	logKV                 map[string]db.KV[logdb.Key, *feature.FeatureSet]
	videoKV               map[string]db.BatchKV[int64, *video_board_thrift.Video]

	zagDriver map[string]zagDriver

	predictor api.PredictorServer
}

func New(opt *option.Options) (*resource, error) {
	r := &resource{
		options:               opt,
		redis:                 make(map[string]redis.Client),
		featureService:        make(map[string]serving.FeatureServiceClient),
		tagService:            make(map[string]tag_core.TagServiceClient),
		predictService:        make(map[string]serving.PredictServiceClient),
		qaService:             make(map[string]qa_go_thrift.QaService),
		userCoreService:       make(map[string]user_core.UserServiceClient),
		followService:         make(map[string]follow.FollowService),
		videoService:          make(map[string]video_board_thrift.VideoBoardService),
		userFeatureKV:         make(map[string]db.KV[int64, *feature.UserInfo]),
		contentFeatureBatchKV: make(map[string]db.BatchKV[model.FrameUniqueID, *feature.ContentInfo]),
		logKV:                 make(map[string]db.KV[logdb.Key, *feature.FeatureSet]),
		contentTagBatchKV:     make(map[string]db.BatchKV[model.FrameUniqueID, *tag_core.ObjectProfile]),
		userTagKV:             make(map[string]db.KV[int64, *tag_core.ObjectProfile]),
		abKV:                  make(map[string]db.KV[abdb.Key, map[string]string]),
		videoKV:               make(map[string]db.BatchKV[int64, *video_board_thrift.Video]),
		zagDriver:             make(map[string]zagDriver),
	}

	r.registerZagLogics()

	predictor, err := r.newPredictor(opt.Predictor)
	if err != nil {
		return nil, errorCreateResource(opt.Predictor.Name, err)
	}

	r.predictor = predictor

	return r, nil
}

func (r *resource) GetPredictor() api.PredictorServer          { return r.predictor }
func (r *resource) SetPredictor(predictor api.PredictorServer) { r.predictor = predictor }
