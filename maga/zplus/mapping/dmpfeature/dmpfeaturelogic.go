package dmpfeature

import (
	"context"

	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-dmp_user_thrift/dmp_user_thrift"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type DmpFeatureLogic struct {
	*model.FrameUserLogic

	DmpKV db.KV[int64, *dmp_user_thrift.UserProfile] `inject:"dmpKV"`
}

func NewDmpFeatureLogic(name string, config map[string]string, kv db.KV[int64, *dmp_user_thrift.UserProfile]) *DmpFeatureLogic {
	res := &DmpFeatureLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		DmpKV:          kv,
	}
	res.UserFunc = res.getDmpFeature
	return res
}

func (r *DmpFeatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getDmpFeature
	return r, nil
}

func (r *DmpFeatureLogic) getDmpFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}

	dmpFeature, err := r.DmpKV.Get(ctx, user.MemberId())
	if err != nil {
		log.Info(ctx, "DmpFeatureLogic get feature failed")
		return err
	}

	crowds := make(map[string]bool, len(dmpFeature.GetCrowds()))
	for _, c := range dmpFeature.GetCrowds() {
		crowds[c] = true
	}
	if user.GetBizUser().LiveArea == "" {
		user.GetBizUser().LiveArea = dmpFeature.GetCityCode()
	}
	if user.GetBizUser().Gender == 0 {
		user.GetBizUser().Gender = modelUser.Gender(dmpFeature.GetGender())
	}
	if user.GetBizUser().Age == 0 {
		user.GetBizUser().Age = int64(dmpFeature.GetAge())
	}

	user.GetBizUser().Crowds = crowds

	return nil
}
