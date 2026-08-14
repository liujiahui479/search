package usercorefeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type UserCoreFeature struct {
	*model.FrameUserLogic
	service user_core.UserServiceClient
}

func NewUserCoreFeature(name string, config map[string]string, service user_core.UserServiceClient) *UserCoreFeature {
	l := &UserCoreFeature{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		service:        service,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *UserCoreFeature) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberIDInt64(ctx, user)
	request := &user_core.BatchGetUserRequest{}
	request.Ids = append(request.Ids, memberID)
	request.WithFields = append(request.WithFields, user_core.BatchGetUserRequest_WithField_app_extension_zhihu_last_action_info)
	request.WithFields = append(request.WithFields, user_core.BatchGetUserRequest_WithField_user_status_field)
	response, err := r.service.BatchGetUser(ctx, request)
	if err == nil {
		if len(response.Users) == 1 {
			user.DataMap().SetMap(ctx, util.UserCoreFeature, response.Users[0])
		}
	}
	return nil
}
