package userfeature

import (
	"context"
	"math"
	"sort"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	cmn "git.in.zhihu.com/pb-go/feature-schema-proto/feature/common"
	common2 "git.in.zhihu.com/pb-go/zai-proto/ai/common"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type UserFeatureLogic struct {
	*model.FrameUserLogic

	UserFeatureKV db.KV[int64, *feature.UserInfo] `inject:"userFeatureKV"`

	LongTopicIds int
	RealTopicIds int
	ZplusThresh  float64
}

const (
	defaultLongTopicIDs = 70
	defaultRealTopicIDs = 70
	defaultZplusThresh  = 0.09

	userFollowKey    = "user_follow"
	longTermKey      = "long_term"
	realTimeKey      = "real_time"
	realTimeZplusKey = "real_time_zplus"
)

func NewUserFeatureLogic(name string, config map[string]string, kv db.KV[int64, *feature.UserInfo]) *UserFeatureLogic {
	res := &UserFeatureLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		UserFeatureKV:  kv,
	}
	res.applyConfig(config)
	res.UserFunc = res.getFeature
	return res
}

func (r *UserFeatureLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.applyConfig(config)
	r.UserFunc = r.getFeature
	return r, nil
}

func (r *UserFeatureLogic) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	featureInfo, err := r.UserFeatureKV.Get(ctx, user.MemberId())
	if err != nil {
		log.Info(ctx, "UserFeatureLogic get feature failed")
		return err
	}
	if zplusUser.ZplusUser3(user).Features == nil {
		zplusUser.ZplusUser3(user).Features = &zplusUser.FeatureSet{}
	}
	bizUser := zplusUser.ZplusUser3(user)
	bizUser.Features.UserInfo = featureInfo

	r.ensureUserProfile(bizUser)

	topicIDs := r.getTagTopicIDs(featureInfo)
	bizUser.UserInterest.UserFollowTopicIds = topicIDs[userFollowKey]
	bizUser.UserInterest.LongTermTopicIds = topicIDs[longTermKey]
	bizUser.UserInterest.RealTimeTopicIds = topicIDs[realTimeKey]
	bizUser.UserInterest.RealZplusTopicIds = topicIDs[realTimeZplusKey]
	bizUser.UserInterest.ColdTopicScores = r.coldStartUserTag(featureInfo)
	bizUser.UserInterest.UserIndustryRealTimeInterest = r.getUserInterest("realTime", featureInfo)
	bizUser.UserInterest.UserIndustryLongInterest = r.getUserInterest("long", featureInfo)

	return nil
}

func (r *UserFeatureLogic) ensureUserProfile(user *zplusUser.User) {
	if user.UserInterest == nil {
		user.UserInterest = &zplusUser.Interest{}
	}
	if user.Feedback == nil {
		user.Feedback = &zplusUser.UserFeedback{}
	}
}

func (r *UserFeatureLogic) applyConfig(config map[string]string) {
	r.LongTopicIds = r.parseIntConfig(config, "longTopicIds", defaultLongTopicIDs)
	r.RealTopicIds = r.parseIntConfig(config, "realTopicIds", defaultRealTopicIDs)
	r.ZplusThresh = r.parseFloatConfig(config, "zplusThresh", defaultZplusThresh)
}

func (r *UserFeatureLogic) parseIntConfig(config map[string]string, key string, defaultValue int) int {
	if value, ok := config[key]; ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func (r *UserFeatureLogic) parseFloatConfig(config map[string]string, key string, defaultValue float64) float64 {
	if value, ok := config[key]; ok {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func (r *UserFeatureLogic) getTagTopicIDs(featureInfo *feature.UserInfo) map[string][]int64 {
	userFollowTopicsSet := featureInfo.GetAction().GetFollowTopics()
	longTermInterestsTopicsIDsSet := r.getTopicIDs("Long", featureInfo, r.LongTopicIds, 0)
	realTimeInterestsTopicsIDsSet := r.getTopicIDs("Real", featureInfo, r.RealTopicIds, 0)
	realTimeZplusTopicIDsSet := r.getTopicIDs("ZplusReal", featureInfo, defaultRealTopicIDs, r.ZplusThresh)

	usedMap := make(map[int64]struct{})
	resultMap := make(map[string][]int64, 4)

	r.fillTopicIDGroup(resultMap, usedMap, userFollowKey, userFollowTopicsSet)
	r.fillTopicIDGroup(resultMap, usedMap, longTermKey, longTermInterestsTopicsIDsSet)
	r.fillTopicIDGroup(resultMap, usedMap, realTimeKey, realTimeInterestsTopicsIDsSet)
	r.fillTopicIDGroup(resultMap, usedMap, realTimeZplusKey, realTimeZplusTopicIDsSet)
	return resultMap
}

func (r *UserFeatureLogic) fillTopicIDGroup(resultMap map[string][]int64, usedMap map[int64]struct{}, name string, idSet []int32) {
	temp := make([]int64, 0, len(idSet))
	for _, id := range idSet {
		value := int64(id)
		if _, ok := usedMap[value]; ok {
			continue
		}
		usedMap[value] = struct{}{}
		temp = append(temp, value)
	}
	resultMap[name] = temp
}

func (r *UserFeatureLogic) getTopicIDs(flag string, featureInfo *feature.UserInfo, cnt int, thresh float64) []int32 {
	var tagItemsAll []*common2.TagItem
	switch flag {
	case "Long":
		tagItemsAll = featureInfo.GetAi().GetInterest().GetText().GetLongTerm().GetAiTopicV2().GetItem()
	case "Real":
		tagItemsAll = featureInfo.GetAi().GetInterest().GetText().GetRealtime().GetAiTopicV2().GetItem()
	case "ZplusReal":
		tagItemsAll = featureInfo.GetAi().GetInterest().GetZPlus().GetRealtime().GetAiTopicV2().GetItem()
	}

	sort.SliceStable(tagItemsAll, func(i, j int) bool {
		return tagItemsAll[i].GetScore() > tagItemsAll[j].GetScore()
	})

	result := make([]int32, 0, r.minInt(len(tagItemsAll), cnt))
	for i := 0; i < len(tagItemsAll) && i < cnt; i++ {
		if thresh > 0 && tagItemsAll[i].GetScore() < thresh {
			break
		}
		result = append(result, int32(tagItemsAll[i].GetId()))
	}
	return result
}

func (r *UserFeatureLogic) getUserInterest(flag string, featureInfo *feature.UserInfo) map[int64]float64 {
	res := make(map[int64]float64, 30)
	var interestAll []*cmn.TagCoreMeta
	switch flag {
	case "realTime":
		interestAll = featureInfo.GetTagCoreInfo().GetZplusZpIndustryRealtime().GetMetas()
	case "long":
		interestAll = featureInfo.GetTagCoreInfo().GetZplusZpIndustryLongTerm().GetMetas()
	}

	for _, meta := range interestAll {
		score := meta.GetScore()
		if value, ok := res[meta.GetId()]; ok {
			res[meta.GetId()] = math.Max(score, value)
			continue
		}
		res[meta.GetId()] = score
	}
	return res
}

func (r *UserFeatureLogic) coldStartUserTag(featureInfo *feature.UserInfo) map[int64]float64 {
	res := make(map[int64]float64)
	for _, meta := range featureInfo.GetAi().GetInterest().GetText().GetLongTerm().GetAiTopicV2().GetItem() {
		res[int64(meta.GetId())] = meta.GetScore()
	}
	for _, meta := range featureInfo.GetAi().GetInterest().GetText().GetRealtime().GetAiTopicV2().GetItem() {
		key := int64(meta.GetId())
		score := meta.GetScore() * 15.0
		if value, ok := res[key]; ok {
			res[key] = math.Max(score, value)
			continue
		}
		res[key] = score
	}
	for _, meta := range featureInfo.GetAi().GetInterest().GetZPlus().GetRealtime().GetAiTopicV2().GetItem() {
		key := int64(meta.GetId())
		score := meta.GetScore()
		if value, ok := res[key]; ok {
			res[key] = math.Max(score, value)
			continue
		}
		res[key] = score
	}
	for _, id := range featureInfo.GetAction().GetFollowTopics() {
		key := int64(id)
		if value, ok := res[key]; ok {
			res[key] = math.Max(0.04, value)
			continue
		}
		res[key] = 0.04
	}
	return res
}

func (r *UserFeatureLogic) minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
