package userprofile

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/alicebob/miniredis"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

func newTestRedis(t *testing.T, mr *miniredis.Miniredis) redis.Client {
	t.Helper()
	u, err := url.Parse(fmt.Sprintf("redis://%s", mr.Addr()))
	assert.Nil(t, err)
	pool, err := redis.DiscoveryWithOptions("ad-babel-test4", &redis.Options{
		MasterAddr:   u,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	})
	assert.Nil(t, err)
	return redis.NewRWClient(pool)
}

func buildTestCtx(oneID int64) (*model.FrameRequestContext, *plutusContext.Context, *model.FrameUser) {
	pandora := &plutusContext.Context{}
	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(&modelContext.Context{Pandora: pandora})
	user := model.NewFrameUserData()
	user.SetBizUser(&modelUser.User{
		Pandora: &plutusUser.User{OneID: oneID},
	})
	return requestCtx, pandora, user
}

func TestProcessUserCache(t *testing.T) {
	mr, _ := miniredis.Run()
	defer mr.Close()

	cacheClient := newTestRedis(t, mr)

	logic := &ZmUserProfileLogic{
		Redis:      cacheClient,
		RedisCache: cacheClient,
	}
	ctx := context.Background()

	t.Run("age_highest_priority_overwrites", func(t *testing.T) {
		const oneID int64 = 300
		key := fmt.Sprintf(redisKeyFmt, oneID)
		mr.HSet(key, "age", "25")

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}, Age: 18})
		p := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, p)
		assert.Equal(t, int64(25), user.GetBizUser().Age)
		assert.Equal(t, "25", p.OppoAgeBucket)
	})

	t.Run("age_zero_no_overwrite", func(t *testing.T) {
		const oneID int64 = 301
		key := fmt.Sprintf(redisKeyFmt, oneID)
		mr.HSet(key, "age", "0")

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}, Age: 22})
		p := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, p)
		assert.Equal(t, int64(22), user.GetBizUser().Age)
		assert.Equal(t, "", p.OppoAgeBucket)
	})

	t.Run("oppo_gender_male", func(t *testing.T) {
		const oneID int64 = 302
		key := fmt.Sprintf(redisKeyFmt, oneID)
		mr.HSet(key, "oppo_gender", "1")

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}})
		p := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, p)
		assert.Equal(t, modelUser.Gender(modelUser.GenderMale), user.GetBizUser().Gender)
		assert.Equal(t, "1", p.OppoGender)
	})

	t.Run("oppo_gender_default_no_overwrite", func(t *testing.T) {
		const oneID int64 = 303
		key := fmt.Sprintf(redisKeyFmt, oneID)
		mr.HSet(key, "oppo_gender", "2")

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}, Gender: modelUser.GenderFemale})
		p := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, p)

		assert.Equal(t, modelUser.Gender(modelUser.GenderFemale), user.GetBizUser().Gender)
		assert.Equal(t, "2", p.OppoGender)
	})

	t.Run("industry_tags", func(t *testing.T) {
		const oneID int64 = 304
		key := fmt.Sprintf(redisKeyFmt, oneID)
		mr.HSet(key, "first_industry", "1207,1209,1217")
		mr.HSet(key, "second_industry", "120703,121704,120909")

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}})
		pandora := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, pandora)
		assert.Equal(t, []string{"1207", "1209", "1217"}, pandora.FirstIndustryTags)
		assert.Equal(t, []string{"120703", "121704", "120909"}, pandora.SecondIndustryTags)
	})

	t.Run("all_fields_missing", func(t *testing.T) {
		const oneID int64 = 9999
		key := fmt.Sprintf(redisKeyFmt, oneID)

		user := model.NewFrameUserData()
		user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{}, Age: 30})
		pandora := &plutusContext.Context{}
		logic.processUserCache(ctx, key, user, pandora)
		assert.Equal(t, int64(30), user.GetBizUser().Age)
		assert.Nil(t, pandora.FirstIndustryTags)
		assert.Nil(t, pandora.SecondIndustryTags)
	})

	t.Run("processuser_oneid_zero_skip", func(t *testing.T) {
		requestCtx, pandora, user := buildTestCtx(0)
		assert.Nil(t, logic.ProcessUser(ctx, requestCtx, user))
		assert.Nil(t, pandora.FirstIndustryTags)
	})
}
