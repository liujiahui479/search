package userfrequency

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: user
type UserFrequency struct {
	*user.Logger

	UserTagKV db.KV[int64, *tag_core.ObjectProfile] `inject:"user_tag_kv"`
}

func (u *UserFrequency) InitLogic(name string, config map[string]string) (any, error) {
	u.Logger = user.NewLogger(name, config)
	u.LogFunc = u.UserFrequency
	return u, nil
}

func (u *UserFrequency) UserFrequency(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if !u.isFetch(requestCtx, user) {
		return nil
	}
	result, _ := u.UserTagKV.Get(ctx, user.MemberId())
	if result == nil || len(result.GetTags()) == 0 {
		return nil
	}
	val, ok := result.GetTags()["rfdcm_frequency"]
	if !ok || len(val.GetTagItems()) == 0 || len(val.GetTagItems()[0].GetTagValueInfos()) == 0 {
		return nil
	}
	user.GetBizUser().UserFrequency = val.GetTagItems()[0].GetTagValueInfos()[0].GetTagValue()
	return nil
}

func (u *UserFrequency) isFetch(requestCtx *model.FrameRequestContext, user *model.FrameUser) bool {
	if user.MemberId() == 0 {
		return false
	}
	switch adzone.AdZoneID(requestCtx.GetBizContext().ZoneID) {
	case adzone.AdZoneID_ADZONE_APP_FLOAT_CORNER:
		return true
	}
	return false
}
