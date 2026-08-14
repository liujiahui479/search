package genericdb

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"git.in.zhihu.com/ad-engine/tower/maga/mocks"
)

func Test_redisHashKV_Get(t *testing.T) {
	type args[K comparable] struct {
		ctx context.Context
		k   K
	}
	type testCase[K comparable, V any] struct {
		name    string
		s       redisHashKV[K, V]
		args    args[K]
		want    V
		wantErr assert.ErrorAssertionFunc
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cmdable := mocks.NewMockCmdable(ctrl)
	cmdable.EXPECT().
		HMGet(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(redis.NewSliceResult([]any{"2", "Candy", "27", "example@email.com"}, nil))

	tests := []testCase[int64, *User]{
		{
			name: "user case",
			s: redisHashKV[int64, *User]{
				redis:      cmdable,
				keyGenFunc: redisKey,
				marshal:    marshal,
				unmarshal:  unmarshal,
				fields:     fields,
			},
			args: args[int64]{
				ctx: context.Background(),
				k:   2,
			},
			want: &User{
				ID:    2,
				Name:  "Candy",
				Age:   27,
				Email: "example@email.com",
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.Get(tt.args.ctx, tt.args.k)
			if !tt.wantErr(t, err, fmt.Sprintf("Get(%v, %v)", tt.args.ctx, tt.args.k)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Get(%v, %v)", tt.args.ctx, tt.args.k)
		})
	}
}

func Test_redisHashKV_Set(t *testing.T) {
	type args[K comparable, V any] struct {
		ctx context.Context
		k   K
		v   V
	}
	type testCase[K comparable, V any] struct {
		name    string
		s       redisHashKV[K, V]
		args    args[K, V]
		wantErr assert.ErrorAssertionFunc
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	cmdable := mocks.NewMockCmdable(ctrl)
	cmdable.EXPECT().
		HSet(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(redis.NewIntResult(4, nil))

	tests := []testCase[int64, *User]{
		{
			name: "",
			s: redisHashKV[int64, *User]{
				redis:      cmdable,
				keyGenFunc: redisKey,
				marshal:    marshal,
				unmarshal:  unmarshal,
				fields:     fields,
			},
			args: args[int64, *User]{
				ctx: context.Background(),
				k:   2,
				v: &User{
					ID:    2,
					Name:  "Candy",
					Age:   27,
					Email: "example@email.com",
				},
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, tt.s.Set(tt.args.ctx, tt.args.k, tt.args.v), fmt.Sprintf("Set(%v, %v, %v)", tt.args.ctx, tt.args.k, tt.args.v))
		})
	}
}

type User struct {
	ID    int64
	Name  string
	Age   int
	Email string
}

var fields = []string{"id", "name", "age", "email"}

func redisKey(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

func marshal(v *User) ([]interface{}, error) {
	return []interface{}{v.ID, v.Name, v.Age, v.Email}, nil
}

func unmarshal(values []interface{}) (*User, error) {
	if len(values) != len(fields) {
		return nil, fmt.Errorf("values count not match")
	}
	id, err := strconv.ParseInt(values[0].(string), 10, 64)
	if err != nil {
		return nil, err
	}
	age, err := strconv.Atoi(values[2].(string))
	if err != nil {
		return nil, err
	}
	return &User{
		ID:    id,
		Name:  values[1].(string),
		Age:   age,
		Email: values[3].(string),
	}, nil
}
