package usertag

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type UserTagLogic struct {
	*model.FrameUserLogic

	UserTagFeatureKV db.KV[int64, *tag_core.ObjectProfile] `inject:"userTagKV"`
}

func New(name string, config map[string]string, kv db.KV[int64, *tag_core.ObjectProfile]) *UserTagLogic {
	res := &UserTagLogic{
		FrameUserLogic:   model.NewFrameUserLogic(name, config),
		UserTagFeatureKV: kv,
	}
	res.UserFunc = res.getUserFeature
	return res
}

func (r *UserTagLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getUserFeature
	return r, nil
}

func (r *UserTagLogic) getUserFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := user.MemberId()

	profile, err := r.UserTagFeatureKV.Get(ctx, memberID)
	if err != nil {
		log.Info(ctx, "UserTagLogic kv get failed")
		return err
	}

	if zplusUser.ZplusUser3(user).Features == nil {
		zplusUser.ZplusUser3(user).Features = &zplusUser.FeatureSet{}
	}
	zplusUser.ZplusUser3(user).Features.UserTagProfile = profile
	return nil
}
