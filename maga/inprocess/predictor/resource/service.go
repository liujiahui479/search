package resource

import (
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"git.in.zhihu.com/one-rpc-go/thrift-topic-go/topic_go_thrift/follow"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/thrift-go/qa_go_thrift"
	"git.in.zhihu.com/thrift-go/video_board_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/followtopic"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/qa"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/tagfeature"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/usercore"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/video"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/breaker/zfeature"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content_grpc"
)

const (
	serviceDriverGRPC   = "grpc"
	serviceDriverThrift = "thrift"
)

func (r *resource) newFeatureService(res option.Resource[option.Service]) (serving.FeatureServiceClient, error) {
	opt := res.Options

	switch res.Driver {
	case serviceDriverGRPC:
		conn, err := option.NewGRPCClient(opt.RPC)
		if err != nil {
			return nil, err
		}
		return zfeature.NewBreaker(serving.NewFeatureServiceClient(conn)), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newAITagService(res option.Resource[option.Service]) (content_grpc.TagServiceClient, error) {
	opt := res.Options

	switch res.Driver {
	case serviceDriverGRPC:
		conn, err := option.NewGRPCClient(opt.RPC)
		if err != nil {
			return nil, err
		}
		return content_grpc.NewTagServiceClient(conn), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newTagService(res option.Resource[option.Service]) (tag_core.TagServiceClient, error) {
	opt := res.Options
	switch res.Driver {
	case serviceDriverGRPC:
		conn, err := option.NewGRPCClient(opt.RPC)
		if err != nil {
			return nil, errorCreateResource(res.Name, err)
		}
		service := tag_core.NewTagServiceClient(conn)
		return tagfeature.NewBreaker(service), nil

	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newPredictService(res option.Resource[option.Service]) (serving.PredictServiceClient, error) {
	opt := res.Options

	switch res.Driver {
	case serviceDriverGRPC:
		conn, err := option.NewGRPCClient(opt.RPC)
		if err != nil {
			return nil, err
		}
		return serving.NewPredictServiceClient(conn), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newUserCoreService(res option.Resource[option.Service]) (user_core.UserServiceClient, error) {
	opt := res.Options
	switch res.Driver {
	case serviceDriverGRPC:
		conn, err := option.NewGRPCClient(opt.RPC)
		if err != nil {
			return nil, err
		}
		return usercore.NewBreaker(user_core.NewUserServiceClient(conn)), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newFollowService(res option.Resource[option.Service]) (follow.FollowService, error) {
	opt := res.Options
	switch res.Driver {
	case serviceDriverThrift:
		return followtopic.NewBreaker(follow.NewFollowServiceClient(option.NewThriftClient(opt.RPC))), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

func (r *resource) newVideoService(res option.Resource[option.Service]) (video_board_thrift.VideoBoardService, error) {
	opt := res.Options
	switch res.Driver {
	case serviceDriverThrift:
		return video.NewBreaker(video_board_thrift.NewVideoBoardServiceClient(option.NewThriftClient(opt.RPC))), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}

//nolint:unused
func (r *resource) newQaService(res option.Resource[option.Service]) (qa_go_thrift.QaService, error) {
	opt := res.Options
	switch res.Driver {
	case serviceDriverThrift:
		return qa.NewBreaker(qa_go_thrift.NewQaServiceClient(option.NewThriftClient(opt.RPC))), nil
	default:
		return nil, errorUnknownDriver(res.Driver)
	}
}
