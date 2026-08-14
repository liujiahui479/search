package userembtrans

import (
	"context"
	"errors"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type UserEmbTransLogic struct {
	*model.FrameUserLogic

	UserEmbKV db.KV[int64, *serving.PBVector] `inject:"userEmbTransKV"`
}

func (r *UserEmbTransLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getUserEmb
	return r, nil
}

func NewUserEmbTransLogic(name string, config map[string]string, kv db.KV[int64, *serving.PBVector]) *UserEmbTransLogic {
	res := &UserEmbTransLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		UserEmbKV:      kv,
	}
	res.UserFunc = res.getUserEmb
	return res
}

func (r *UserEmbTransLogic) getUserEmb(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	userEmb, err := r.UserEmbKV.Get(ctx, user.MemberId())
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			return nil
		}
		log.Errorf(ctx, "get user embedding: %v", err)
		return nil
	}

	zplusUser.ZplusUser3(user).Features.SearchEmbedding = userEmb
	return nil
}
