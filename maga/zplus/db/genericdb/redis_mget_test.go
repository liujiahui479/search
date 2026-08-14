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

func Test_redisMGet_Get(t *testing.T) {
	type args[K comparable] struct {
		ctx  context.Context
		keys []K
	}
	type testCase[K comparable, V any] struct {
		name    string
		s       redisMGet[K, V]
		args    args[K]
		want    map[K]V
		wantErr assert.ErrorAssertionFunc
	}

	ctrl := gomock.NewController(t)

	cmdable := mocks.NewMockCmdable(ctrl)
	cmdable.EXPECT().
		MGet(gomock.Any(), gomock.Any()).
		Return(redis.NewSliceResult([]any{"1", "2"}, nil)).
		AnyTimes()

	tests := []testCase[string, int64]{
		{
			name: "all hits",
			s: redisMGet[string, int64]{
				rdb:        cmdable,
				keyGenFunc: func(s string) string { return s },
				parseFunc:  ParseAsInt64,
			},
			args: args[string]{
				ctx:  context.Background(),
				keys: []string{"key1", "key2"},
			},
			want: map[string]int64{
				"key1": 1,
				"key2": 2,
			},
			wantErr: assert.NoError,
		}, {
			name: "partial hits",
			s: redisMGet[string, int64]{
				rdb:        cmdable,
				keyGenFunc: func(s string) string { return s },
				parseFunc:  ParseAsInt64,
			},
			args: args[string]{
				ctx:  context.Background(),
				keys: []string{"key1", "key2", "key3"},
			},
			want: map[string]int64{
				"key1": 1,
				"key2": 2,
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.s.Get(tt.args.ctx, tt.args.keys)
			if !tt.wantErr(t, err, fmt.Sprintf("Get(%v, %v)", tt.args.ctx, tt.args.keys)) {
				return
			}
			assert.Equalf(t, tt.want, got, "Get(%v, %v)", tt.args.ctx, tt.args.keys)
		})
	}
}

func Test_redisMGet_Set(t *testing.T) {
	type args[K comparable, V any] struct {
		ctx context.Context
		kvs map[K]V
	}
	type testCase[K comparable, V any] struct {
		name    string
		s       redisMGet[K, V]
		args    args[K, V]
		wantErr assert.ErrorAssertionFunc
	}

	ctrl := gomock.NewController(t)

	cmdable := mocks.NewMockCmdable(ctrl)
	cmdable.EXPECT().
		MSet(gomock.Any(), gomock.Any()).
		Return(redis.NewStatusResult("OK", nil)).
		AnyTimes()

	tests := []testCase[string, int64]{
		{
			name: "",
			s: redisMGet[string, int64]{
				rdb:        cmdable,
				keyGenFunc: func(s string) string { return s },
				parseFunc:  ParseAsInt64,
			},
			args: args[string, int64]{
				ctx: context.Background(),
				kvs: map[string]int64{
					"key1": 1,
					"key2": 2,
				},
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, tt.s.Set(tt.args.ctx, tt.args.kvs), fmt.Sprintf("Set(%v, %v)", tt.args.ctx, tt.args.kvs))
		})
	}
}

func Test_redisMGet_Del(t *testing.T) {
	type args[K comparable] struct {
		ctx  context.Context
		keys []K
	}
	type testCase[K comparable, V any] struct {
		name    string
		s       redisMGet[K, V]
		args    args[K]
		wantErr assert.ErrorAssertionFunc
	}

	ctrl := gomock.NewController(t)

	cmdable := mocks.NewMockCmdable(ctrl)
	cmdable.EXPECT().
		Del(gomock.Any(), gomock.Any()).
		Return(redis.NewIntResult(2, nil)).
		AnyTimes()

	tests := []testCase[string, int64]{
		{
			name: "",
			s: redisMGet[string, int64]{
				rdb:        cmdable,
				keyGenFunc: func(s string) string { return s },
				parseFunc:  ParseAsInt64,
			},
			args: args[string]{
				ctx:  context.Background(),
				keys: []string{"key1", "key2"},
			},
			wantErr: assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, tt.s.Del(tt.args.ctx, tt.args.keys), fmt.Sprintf("Del(%v, %v)", tt.args.ctx, tt.args.keys))
		})
	}
}
