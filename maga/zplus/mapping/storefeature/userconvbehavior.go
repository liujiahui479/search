package storefeature

import (
	"context"
	"strconv"
	"strings"
	"time"

	baseredis "git.in.zhihu.com/go/base/redis"
	userpb "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

const defaultUserConvTimeoutMs = 10

// @TYPE: feature_builder
type UserConvBehavior struct {
	FeatureName string `config:"featureName"`
	Days        int    `config:"days"`
	TimeoutMs   int    `config:"timeoutMs"`

	Redis baseredis.Client `inject:"zfeatureCacheRedis"`
}

func (u *UserConvBehavior) Load(_ context.Context, _ string, _ map[string]string) error {
	if u.TimeoutMs <= 0 {
		u.TimeoutMs = defaultUserConvTimeoutMs
	}
	return nil
}

func (u *UserConvBehavior) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if u.Redis == nil || u.FeatureName == "" || u.Days <= 0 {
		return nil
	}
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return nil
	}
	if bizUser.Features.UserInfo.ZplusUser == nil {
		bizUser.Features.UserInfo.ZplusUser = &userpb.ZplusUser{}
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(u.TimeoutMs)*time.Millisecond)
	defer cancel()

	redisKey := u.FeatureName + "_" + strconv.FormatInt(user.MemberId(), 10)
	raw, err := u.Redis.Get(timeoutCtx, redisKey).Result()
	if err != nil || raw == "" {
		return nil
	}

	parts := strings.Split(raw, "#")
	if len(parts) != 2 {
		return nil
	}
	cids := strings.Split(parts[0], ",")
	dates := strings.Split(parts[1], ",")
	if len(cids) != len(dates) {
		return nil
	}

	dateNdayAgo := time.Now().AddDate(0, 0, -u.Days).Format("2006-01-02 15:04:05")
	behaviors := make([]*userpb.UserConvBehavior, 0, len(cids))
	for i := 0; i < len(cids); i++ {
		cid, err := strconv.ParseInt(cids[i], 10, 64)
		if err != nil || dates[i] <= dateNdayAgo {
			continue
		}
		behaviors = append(behaviors, &userpb.UserConvBehavior{
			BehaviorTime: dates[i],
			DocId:        cid,
		})
	}

	u.assignBehavior(bizUser.Features.UserInfo.ZplusUser, behaviors)
	return nil
}

func (u *UserConvBehavior) assignBehavior(dst *userpb.ZplusUser, behaviors []*userpb.UserConvBehavior) {
	if dst == nil {
		return
	}
	tag := u.FeatureName + strconv.Itoa(u.Days)

	set := func(target **userpb.UserConvBehaviors) {
		if *target == nil {
			*target = &userpb.UserConvBehaviors{}
		}
		(*target).BehaviorTag = tag
		(*target).UserConvBehavior = behaviors
	}

	switch u.Days {
	case 30:
		switch u.FeatureName {
		case "zplus_order_user":
			set(&dst.UserZplusOrderBehaviors_30D)
		case "zplus_clue_user":
			set(&dst.UserZplusClueBehaviors_30D)
		case "edu_clc_user":
			set(&dst.UserEduContentBehaviors_30D)
		case "edu_pluginclc_user":
			set(&dst.UserEduPluginBehaviors_30D)
		case "edu_order_user":
			set(&dst.UserEduOrderBehaviors_30D)
		}
	case 60:
		switch u.FeatureName {
		case "zplus_order_user":
			set(&dst.UserZplusOrderBehaviors_60D)
		case "zplus_clue_user":
			set(&dst.UserZplusClueBehaviors_60D)
		case "edu_clc_user":
			set(&dst.UserEduContentBehaviors_60D)
		case "edu_pluginclc_user":
			set(&dst.UserEduPluginBehaviors_60D)
		case "edu_order_user":
			set(&dst.UserEduOrderBehaviors_60D)
		}
	case 90:
		switch u.FeatureName {
		case "zplus_order_user":
			set(&dst.UserZplusOrderBehaviors_90D)
		case "zplus_clue_user":
			set(&dst.UserZplusClueBehaviors_90D)
		case "edu_clc_user":
			set(&dst.UserEduContentBehaviors_90D)
		case "edu_pluginclc_user":
			set(&dst.UserEduPluginBehaviors_90D)
		case "edu_order_user":
			set(&dst.UserEduOrderBehaviors_90D)
		}
	case 180:
		switch u.FeatureName {
		case "zplus_order_user":
			set(&dst.UserZplusOrderBehaviors)
		case "zplus_clue_user":
			set(&dst.UserZplusClueBehaviors)
		case "edu_clc_user":
			set(&dst.UserEduContentBehaviors)
		case "edu_pluginclc_user":
			set(&dst.UserEduPluginBehaviors)
		case "edu_order_user":
			set(&dst.UserEduOrderBehaviors)
		}
	}
}
