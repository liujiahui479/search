package userfeature

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type UserFeatureLogic struct {
	*model.FrameUserLogic

	userZfeatureKV db.KV[int64, *feature.UserInfo]
}

func NewUserFeatureLogic(name string, config map[string]string, kv db.KV[int64, *feature.UserInfo]) *UserFeatureLogic {
	res := &UserFeatureLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		userZfeatureKV: kv,
	}
	res.UserFunc = res.getZfeature
	return res
}

func (r *UserFeatureLogic) getZfeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := user.MemberId()
	featureInfo, err := r.userZfeatureKV.Get(ctx, memberID)
	if err != nil {
		log.Error(ctx, "UserFeatureLogic get feature failed")
		return err
	}
	user.DataMap().SetMap(ctx, plutusModel.Feature, featureInfo)
	return nil
}
