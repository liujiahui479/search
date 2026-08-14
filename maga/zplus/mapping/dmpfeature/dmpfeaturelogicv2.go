package dmpfeature

import (
	"context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"golang.org/x/sync/errgroup"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/rpc/dmpprod"
	"git.in.zhihu.com/ad-engine/tower/maga/rpc/tagcore"
	"git.in.zhihu.com/ad-engine/tower/maga/util/tagconv"
)

const (
	timeout = 100 * time.Millisecond
)

type LogicV2 struct {
	*model.FrameUserLogic

	DmpProdClient *dmpprod.RPCClient `inject:"dmpProdClient"`
	TagCoreClient *tagcore.RPCClient `inject:"tagCoreRPCClient"`
}

func NewLogicV2(
	name string,
	config map[string]string,
	dmpProdClient *dmpprod.RPCClient,
	tagCoreClient *tagcore.RPCClient,
) *LogicV2 {
	res := &LogicV2{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		DmpProdClient:  dmpProdClient,
		TagCoreClient:  tagCoreClient,
	}
	res.UserFunc = res.getDmpFeature
	return res
}

func (r *LogicV2) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getDmpFeature
	return r, nil
}

func (r *LogicV2) getDmpFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	if user.MemberId() == 0 {
		return nil
	}
	var eg errgroup.Group

	eg.Go(func() error {
		user.GetBizUser().Crowds = r.getCrowds(ctx, user.MemberId())
		return nil
	})

	eg.Go(func() error {
		profile := r.getUserInfo(ctx, user.MemberId())
		if user.GetBizUser().LiveArea == "" && profile.LiveCity > 0 {
			user.GetBizUser().LiveArea = strconv.FormatInt(profile.LiveCity, 10)
		}
		if user.GetBizUser().Gender == 0 {
			user.GetBizUser().Gender = modelUser.Gender(profile.Gender)
		}
		if user.GetBizUser().Age == 0 {
			user.GetBizUser().Age = profile.Age
		}
		return nil
	})

	_ = eg.Wait()
	return nil
}

func (r *LogicV2) getCrowds(ctx context.Context, memberID int64) map[string]bool {
	crowds := make(map[string]bool)
	crowdResp, err := r.DmpProdClient.GetDmpCrowdsWithTimeout(ctx, memberID, timeout)
	if err != nil {
		log.Errorf(ctx, "[GetDmpFeature] get user: %d from dmp prod err: %+v", memberID, err)
		return map[string]bool{}
	}

	for _, crowdID := range crowdResp {
		crowds[crowdID] = true
	}
	return crowds
}

func (r *LogicV2) getUserInfo(ctx context.Context, memberID int64) *tagconv.TagUserProfile {
	profile, err := r.TagCoreClient.GetTagWithTimeout(ctx, memberID, timeout)
	if err != nil {
		log.Errorf(ctx, "[GetDmpFeatureErr] user: %d get profile err: %+v", memberID, err)
		return &tagconv.TagUserProfile{
			Age:      tagconv.AgeUnknown,
			Gender:   tagconv.GenderUnknown,
			LiveCity: tagconv.LiveCityOverseas,
		}
	}

	return profile
}
