package followtopicfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/thrift-topic-go/topic_go_thrift/follow"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type FollowTopicFeature struct {
	*model.FrameUserLogic
	service follow.FollowService
}

func NewFollowTopicFeature(name string, config map[string]string, service follow.FollowService) *FollowTopicFeature {
	l := &FollowTopicFeature{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		service:        service,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *FollowTopicFeature) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberIDInt64(ctx, user)
	request := &follow.GetFollowedTopicIdsParam{
		MemberID: memberID,
		Limit:    -1,
	}
	followTopicIDs, err := r.service.GetFollowedTopicIds(ctx, request)
	followTopicIDs2 := make([]int32, 0, len(followTopicIDs))
	for _, v := range followTopicIDs {
		followTopicIDs2 = append(followTopicIDs2, int32(v))
	}
	if err == nil {
		user.DataMap().SetMap(ctx, util.FollowTopicIDs, followTopicIDs2)
	}
	return nil
}
