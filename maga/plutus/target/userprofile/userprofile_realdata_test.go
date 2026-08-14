//go:build realdata

package userprofile

import (
	"context"
	"fmt"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"

	"git.in.zhihu.com/go/base/redis"
)

func TestUserProfileRealData(t *testing.T) {
	ctx := context.Background()

	genderPool, err := redis.DiscoveryDependent("tardis-antenna", "zm-gender")
	if err != nil {
		t.Skipf("无法连接 zm-gender Redis: %v\n"+
			"请确认已设置 ZAE_RES_RWREDIS_TARDIS_ANTENNA__ZM_GENDER_PRIMARY_0_ADDR 环境变量", err)
	}

	cachePool, err := redis.DiscoveryDependent("tardis-antenna", "zm-user-cache")
	if err != nil {
		t.Skipf("无法连接 zm-user-cache Redis: %v\n"+
			"请确认已设置 ZAE_RES_RWREDIS_TARDIS_ANTENNA__ZM_USER_CACHE_PRIMARY_0_ADDR 环境变量", err)
	}

	logic := &ZmUserProfileLogic{
		Redis:      genderPool.Master(),
		RedisCache: cachePool.Master(),
	}

	testOneIDs := []int64{
		721390587051249664,
	}

	for _, oneID := range testOneIDs {
		t.Run(fmt.Sprintf("oneID=%d", oneID), func(t *testing.T) {
			requestCtx, pandora, user := newTestRequestCtx(oneID)

			if err := logic.ProcessUser(ctx, requestCtx, user); err != nil {
				t.Errorf("ProcessUser returned unexpected error: %v", err)
				return
			}

			if len(pandora.GameTags) == 0 {
				t.Logf("GameTags empty")
			} else {
				t.Logf("GameTags OK: %d tags %v", len(pandora.GameTags), pandora.GameTags)
			}
			t.Logf("PackageTags: %d tags", len(pandora.PackageTags))
			t.Logf("Package7dTags: %d tags", len(pandora.Package7dTags))
			t.Logf("PackageRatio: %d", len(pandora.PackageRatio))
			switch user.GetBizUser().Gender {
			case modelUser.GenderFemale, modelUser.GenderMale, modelUser.GenderDefault:
				t.Logf("Gender OK: %d", user.GetBizUser().Gender)
			default:
				t.Errorf("Gender unexpected: %d（期望 0/1/2）", user.GetBizUser().Gender)
			}

			t.Logf("Age: %d", user.GetBizUser().Age)
			t.Logf("OppoAgeBucket: %q", pandora.OppoAgeBucket)
			t.Logf("OppoGender: %q", pandora.OppoGender)
			t.Logf("FirstIndustryTags: %v (count=%d)", pandora.FirstIndustryTags, len(pandora.FirstIndustryTags))
			t.Logf("SecondIndustryTags: %v (count=%d)", pandora.SecondIndustryTags, len(pandora.SecondIndustryTags))

			if pandora.OppoAgeBucket == "" {
				t.Errorf("OppoAgeBucket 为空，预期来自 zm-user-cache 的 age 字段")
			}
			if len(pandora.FirstIndustryTags) == 0 {
				t.Errorf("FirstIndustryTags 为空，预期来自 zm-user-cache 的 first_industry 字段")
			}
			if len(pandora.SecondIndustryTags) == 0 {
				t.Errorf("SecondIndustryTags 为空，预期来自 zm-user-cache 的 second_industry 字段")
			}
		})
	}
}

func newTestRequestCtx(oneID int64) (*model.FrameRequestContext, *plutusContext.Context, *model.FrameUser) {
	pandora := &plutusContext.Context{}
	bizCtx := &modelContext.Context{Pandora: pandora}
	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(bizCtx)

	user := model.NewFrameUserData()
	user.SetBizUser(&modelUser.User{
		Pandora: &plutusUser.User{OneID: oneID},
	})
	return requestCtx, pandora, user
}
