package zmdmp

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/alicebob/miniredis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"git.in.zhihu.com/go/base/redis"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

func newTestRedis(t *testing.T, mr *miniredis.Miniredis) redis.Client {
	t.Helper()
	u, err := url.Parse(fmt.Sprintf("redis://%s", mr.Addr()))
	require.NoError(t, err)
	pool, err := redis.DiscoveryWithOptions("effect-dmp-test", &redis.Options{
		MasterAddr:   u,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
	})
	require.NoError(t, err)
	return redis.NewRWClient(pool)
}

func newTestUser(oneID int64) *model.FrameUser {
	user := model.NewFrameUserData()
	user.SetBizUser(&modelUser.User{Pandora: &plutusUser.User{OneID: oneID}})
	return user
}

func TestParseCrowdIDs(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    map[int64]struct{}
		wantErr bool
	}{
		{name: "empty", value: "", want: nil},
		{name: "normal", value: "1,3,5", want: map[int64]struct{}{1: {}, 3: {}, 5: {}}},
		{name: "trim and deduplicate", value: " 1, 3,1 ", want: map[int64]struct{}{1: {}, 3: {}}},
		{name: "invalid", value: "1,x", wantErr: true},
		{name: "non-positive", value: "0", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCrowdIDs(tt.value)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLogicProcessUser(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()
	logic := &ZmDmp{Redis: newTestRedis(t, mr)}

	t.Run("crowd exists", func(t *testing.T) {
		const oneID int64 = 100
		mr.HSet(fmt.Sprintf(redisKeyFormat, oneID), redisFieldCrowd, "1,3,5")
		user := newTestUser(oneID)

		assert.NoError(t, logic.ProcessUser(context.Background(), nil, user))
		pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
		assert.Equal(t, map[int64]struct{}{1: {}, 3: {}, 5: {}}, pandora.ZmDMPCrowdIDs)
	})

	t.Run("missing field has empty crowd", func(t *testing.T) {
		user := newTestUser(101)

		assert.NoError(t, logic.ProcessUser(context.Background(), nil, user))
		pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
		assert.Empty(t, pandora.ZmDMPCrowdIDs)
	})

	t.Run("zero one id has empty crowd", func(t *testing.T) {
		user := newTestUser(0)

		assert.NoError(t, logic.ProcessUser(context.Background(), nil, user))
		pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
		assert.Empty(t, pandora.ZmDMPCrowdIDs)
	})

	t.Run("invalid crowd has empty crowd", func(t *testing.T) {
		const oneID int64 = 102
		mr.HSet(fmt.Sprintf(redisKeyFormat, oneID), redisFieldCrowd, "1,bad")
		user := newTestUser(oneID)

		assert.NoError(t, logic.ProcessUser(context.Background(), nil, user))
		pandora := plutusUser.PlutusUser(user.GetBizUser().Pandora)
		assert.Empty(t, pandora.ZmDMPCrowdIDs)
	})
}
