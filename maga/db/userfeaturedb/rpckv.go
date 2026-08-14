package userfeaturedb

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/user"
)

type UserFeatureRPCKV struct {
	Client    serving.FeatureServiceClient `inject:"featureService"`
	SceneCode string                       `inject:"sceneCode"`
}

func (r *UserFeatureRPCKV) InitKV(config map[string]string) (any, error) {
	return r, nil
}

func (r *UserFeatureRPCKV) Get(ctx context.Context, k int64) (*feature.UserInfo, error) {
	req := r.buildRequest(k)
	resp, err := r.Client.BatchGetFeatureInfo(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(resp.GetFeatureInfos()) == 0 {
		statsd.Increment(featureEmptyCount)
		return &feature.UserInfo{}, nil
	}

	userFeature := resp.GetFeatureInfos()[0].GetUserInfo()

	tidyUserAction(userFeature.GetAction())
	tidyUserProfile(userFeature.GetAi())
	tidyTagCoreInfo(userFeature.GetTagCoreInfo())

	return userFeature, nil
}

func tidyUserAction(action *feature.UserAction) {
	if action == nil {
		return
	}

	action.FollowMemberIds = make([]int64, 0)
	action.FollowQuestionIds = make([]int64, 0)
	action.FollowMidsWithTime = make(map[int64]int64, 0)
}

func tidyTagCoreInfo(info *common.TagCoreInfo) {
	if info == nil {
		return
	}

	info.TextInterestWordRealtime = nil
	info.TextInterestWordShortTerm = nil
	info.TextInterestWordLongTerm = nil
	info.TextThemeRealtime = nil
	info.TimelinessInterest = nil
	info.RfdcmFrequency = nil
	info.RfdcmRecency = nil
	info.AiMarriage = nil
	info.AiOccupation = nil
	info.OcationCity = nil
	info.LocationOverseas = nil
	info.TextBayesFirstLongTerm = nil
	info.TextBayesFirstShortTerm = nil
}

func tidyUserProfile(profile *user.UserProfile) {
	if profile == nil {
		return
	}

	profile.LastLoginInfo = nil
	profile.ActiveInfo = nil
	profile.UsualLoginInfo = nil
	profile.UnifiedChildStatus = nil
	profile.UnifiedUserOccupation = nil
	profile.UserAuthority = nil
	if stat := profile.GetStatHomeFeed(); stat != nil {
		stat.SourceTypeCtr = nil
		stat.ContentTypeCtr = nil
	}
}

func (r *UserFeatureRPCKV) Set(ctx context.Context, k int64, v *feature.UserInfo) error {
	return nil
}

func (r *UserFeatureRPCKV) Del(ctx context.Context, k int64) error {
	return nil
}

func (r *UserFeatureRPCKV) buildRequest(memberID int64) *serving.BatchGetFeatureInfoRequest {
	docIds := make([]*content.DocIdentity, 0, 1)
	docIds = append(docIds, &content.DocIdentity{
		Id:      memberID,
		DocType: content.DocType_Member,
	})
	req := &serving.BatchGetFeatureInfoRequest{
		Ids:       docIds,
		SceneCode: r.SceneCode,
	}
	return req
}

func New(client serving.FeatureServiceClient, sceneCode string) *UserFeatureRPCKV {
	return &UserFeatureRPCKV{
		Client:    client,
		SceneCode: sceneCode,
	}
}

const (
	featureEmptyCount = "plutus.db.userfeaturekv.feature.empty.count"
)
