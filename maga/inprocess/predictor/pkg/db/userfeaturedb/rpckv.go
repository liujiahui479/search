package userfeaturedb

import (
	"context"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/user"
)

type zoneContextKey struct{}

func WithZoneID(ctx context.Context, zoneID int32) context.Context {
	return context.WithValue(ctx, zoneContextKey{}, zoneID)
}

func zoneIDFromContext(ctx context.Context) (int32, bool) {
	v, ok := ctx.Value(zoneContextKey{}).(int32)
	return v, ok
}

type UserFeatureRPCKV struct {
	client         serving.FeatureServiceClient
	sceneCode      string
	zoneTimeouts   map[int32]time.Duration
	defaultTimeout time.Duration
}

func New(client serving.FeatureServiceClient, sceneCode string, zoneTimeouts map[int32]time.Duration, defaultTimeout time.Duration) *UserFeatureRPCKV {
	return &UserFeatureRPCKV{
		client:         client,
		sceneCode:      sceneCode,
		zoneTimeouts:   zoneTimeouts,
		defaultTimeout: defaultTimeout,
	}
}

func (r *UserFeatureRPCKV) Get(ctx context.Context, k int64) (*feature.UserInfo, error) {

	timeout := r.defaultTimeout
	if zoneID, ok := zoneIDFromContext(ctx); ok {
		if t, ok := r.zoneTimeouts[zoneID]; ok {
			timeout = t
		}
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	req := r.buildRequest(k)
	resp, err := r.client.BatchGetFeatureInfo(ctx, req)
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

func (r *UserFeatureRPCKV) Set(_ context.Context, _ int64, _ *feature.UserInfo) error {
	return nil
}

func (r *UserFeatureRPCKV) Del(_ context.Context, _ int64) error {
	return nil
}

func (r *UserFeatureRPCKV) buildRequest(memberID int64) *serving.BatchGetFeatureInfoRequest {
	return &serving.BatchGetFeatureInfoRequest{
		Ids: []*content.DocIdentity{
			{Id: memberID, DocType: content.DocType_Member},
		},
		SceneCode: r.sceneCode,
	}
}

func tidyUserAction(action *feature.UserAction) {
	if action == nil {
		return
	}
	action.FollowMemberIds = make([]int64, 0)
	action.FollowQuestionIds = make([]int64, 0)
	action.FollowMidsWithTime = make(map[int64]int64)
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

const featureEmptyCount = "plutus.db.userfeaturekv.feature.empty.count"
