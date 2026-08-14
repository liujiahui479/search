package usertagfeature

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type UserTagFeatureLogic struct {
	*model.FrameUserLogic

	userTagFeatureKV db.KV[int64, *tag_core.ObjectProfile]
}

func NewUserTagFeatureLogic(name string, config map[string]string, kv db.KV[int64, *tag_core.ObjectProfile]) *UserTagFeatureLogic {
	res := &UserTagFeatureLogic{
		FrameUserLogic:   model.NewFrameUserLogic(name, config),
		userTagFeatureKV: kv,
	}
	res.UserFunc = res.getUserFeature
	return res
}

func (r *UserTagFeatureLogic) getUserFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := user.MemberId()
	profile, err := r.userTagFeatureKV.Get(ctx, memberID)
	if err != nil {
		log.Error(ctx, "UserTagFeatureLogic kv get failed")
		return err
	}

	user.DataMap().SetMap(ctx, plutusModel.TagFeature, profile)
	return nil
}
