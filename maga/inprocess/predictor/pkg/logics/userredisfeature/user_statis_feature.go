package userredisfeature

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"github.com/gogo/protobuf/proto"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
)

type UserStatisFeature struct {
	*model.FrameUserLogic
	redisClient redis.Client
	actionType  string
}

func NewUserStatisFeature(name string, config map[string]string, redisClient redis.Client, actionType string) *UserStatisFeature {
	l := &UserStatisFeature{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		redisClient:    redisClient,
		actionType:     actionType,
	}
	l.UserFunc = l.getFeature
	return l
}

func (r *UserStatisFeature) getFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	memberID := util.GetMemberID(ctx, user)
	if memberID == nil {
		return nil
	}
	switch r.actionType {
	case "us_":
		memberIDKey := "us_" + strconv.FormatInt(*memberID, 10)
		res, err := r.redisClient.Get(ctx, memberIDKey).Bytes()
		if err == nil {
			userStatisticFeatures := ad.UserStatisticFeatures{}
			err = proto.Unmarshal(res, &userStatisticFeatures)
			if err == nil {
				util.SetUserStatisticFeatures(ctx, user, &userStatisticFeatures)
			}
		}
	case "user-w:":
		memberIDKey := "user-w:" + strconv.FormatInt(*memberID, 10)
		res, err := r.redisClient.Get(ctx, memberIDKey).Bytes()
		if err == nil {
			videoActionMeta := &ad.VideoActionMeta{}
			err = proto.Unmarshal(res, videoActionMeta)
			if err == nil {
				user.DataMap().SetMap(ctx, util.UserVideoActions, videoActionMeta)
			}
		}
	case "tm:":
		memberIDKey := "tm:" + strconv.FormatInt(*memberID, 10)
		res, err := r.redisClient.Get(ctx, memberIDKey).Bytes()
		if err == nil {
			memberInfo := ad.MemberInfo{}
			err = proto.Unmarshal(res, &memberInfo)
			if err == nil {
				user.DataMap().SetMap(ctx, util.UserCoreTerm, memberInfo)
			}
		}
	case "day_user_stat":
		dayString := time.Now().Format("20060102")
		key := fmt.Sprintf("ad-all:user-action:%s:%d", dayString, util.GetMemberIDInt64(ctx, user))
		result, err := r.redisClient.HMGet(ctx, key, "views", "clicks").Result()
		ok2 := false
		if err == nil {
			if len(result) == 2 {
				dayUserStat := &ad.UserStatisticMetricEntry{}
				views1, ok := result[0].(string)
				if ok {
					view2, err := strconv.ParseInt(views1, 10, 64)
					if err == nil {
						dayUserStat.View = &view2
					}
				}

				click1, ok := result[1].(string)
				if ok {
					click2, err := strconv.ParseInt(click1, 10, 64)
					if err == nil {
						dayUserStat.Click = &click2
					}
				}
				user.DataMap().SetMap(ctx, util.DayUserStat, dayUserStat)
				ok2 = true
			}
		}
		if !ok2 {
			view := int64(0)
			click := int64(0)
			dayUserStat := &ad.UserStatisticMetricEntry{
				View:  &view,
				Click: &click,
			}
			user.DataMap().SetMap(ctx, util.DayUserStat, dayUserStat)
		}
	case "user_profile_feature":
		key := fmt.Sprintf("ubase:%d", util.GetMemberIDInt64(ctx, user))
		res, err := r.redisClient.Get(ctx, key).Bytes()
		ok := false
		if err == nil {
			userProfileFeature := &ad.UserProfileFeature{}
			err = proto.Unmarshal(res, userProfileFeature)
			if err == nil {
				user.DataMap().SetMap(ctx, util.UserProfileFeature, userProfileFeature)
				ok = true
			}
		}
		if !ok {
			genderPt := "-1"
			avgLevel := int32(-1)
			job := ""
			iStudent := int32(-1)
			userProfileFeature := &ad.UserProfileFeature{
				GenderPt:  &genderPt,
				AgeLevel:  &avgLevel,
				Job:       &job,
				IsStudent: &iStudent,
			}
			user.DataMap().SetMap(ctx, util.UserProfileFeature, userProfileFeature)
		}
	case "userImpDeg":
		key := fmt.Sprintf("userImpDeg:%d", util.GetMemberIDInt64(ctx, user))
		res := r.redisClient.Get(ctx, key).String()
		userImportantDegree, err := strconv.ParseInt(res, 10, 64)
		if err == nil {
			user.DataMap().SetInt32(ctx, util.UserImportantDegree, int32(userImportantDegree))
		} else {
			user.DataMap().SetInt32(ctx, util.UserImportantDegree, int32(1))
		}
	case "upas-conv":
		key := fmt.Sprintf("upas-conv:%d", util.GetMemberIDInt64(ctx, user))

		res, err := r.redisClient.Get(ctx, key).Bytes()
		if err == nil {
			userLastConvs := &ad.UserLastConvs{}
			err := proto.Unmarshal(res, userLastConvs)
			if err == nil {
				user.DataMap().SetMap(ctx, util.UserLastConvs, userLastConvs)
			}
		}
	case "upas-click":
		key := fmt.Sprintf("upas-click:%d", util.GetMemberIDInt64(ctx, user))

		res, err := r.redisClient.Get(ctx, key).Bytes()
		if err == nil {
			userLastConvs := &ad.UserLastClicksProduct{}
			err := proto.Unmarshal(res, userLastConvs)
			if err == nil {
				user.DataMap().SetMap(ctx, util.UserLastClicksProduct, userLastConvs)
			}
		}
	}
	return nil
}
