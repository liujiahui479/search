package genericdb

import (
	"context"
	"fmt"
	"testing"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"git.in.zhihu.com/ad-engine/tower/maga/mocks"
)

type Student struct {
	ID    int64
	Name  string
	Score float64
}

func studentRedisKey(id int64) string {
	return fmt.Sprintf("student:%d", id)
}

func Test_redisStringKV_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	type args[K comparable] struct {
		ctx context.Context
		k   K
	}
	type fields[K comparable, V any] struct {
		redis           redis.Cmdable
		keyGenerateFunc keyGenerateFunc[K]
		parseFunc       parseFunc[V]
	}
	type testCase[K comparable, V any] struct {
		name    string
		fields  fields[K, V]
		args    args[K]
		want    V
		wantErr assert.ErrorAssertionFunc
	}
	tests := []testCase[int64, Student]{
		{
			name: "nil case",
			fields: fields[int64, Student]{
				redis: func() redis.Cmdable {
					cmdable := mocks.NewMockCmdable(ctrl)
					cmdable.EXPECT().
						Get(gomock.Any(), gomock.Any()).
						Return(redis.NewStringResult(``, redis.Nil))
					return cmdable
				}(),
				keyGenerateFunc: studentRedisKey,
				parseFunc:       ParseAsJSON[Student],
			},
			args: args[int64]{ctx: context.Background(), k: 1},
			want: Student{},
			wantErr: func(t assert.TestingT, err error, i ...interface{}) bool {
				return assert.ErrorIs(t, err, redis.Nil, i...)
			},
		}, {
			name: "normal case",
			fields: fields[int64, Student]{
				redis: func() redis.Cmdable {
					cmdable := mocks.NewMockCmdable(ctrl)
					cmdable.EXPECT().
						Get(gomock.Any(), gomock.Eq("student:1")).
						Return(redis.NewStringResult(`{"id":1,"name":"Joe","score":3.14}`, nil))
					return cmdable
				}(),
				keyGenerateFunc: studentRedisKey,
				parseFunc:       ParseAsJSON[Student],
			},
			args: args[int64]{ctx: context.Background(), k: 1},
			want: Student{
				ID:    1,
				Name:  "Joe",
				Score: 3.14,
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewRedisStringKV(tt.fields.redis, tt.fields.keyGenerateFunc, tt.fields.parseFunc)
			if !assert.NoError(t, err) {
				return
			}
			got, err := s.Get(tt.args.ctx, tt.args.k)
			if !tt.wantErr(t, err, fmt.Sprintf("Get(%v, %v)", tt.args.ctx, tt.args.k)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Get(%v, %v)", tt.args.ctx, tt.args.k)
		})
	}
}
