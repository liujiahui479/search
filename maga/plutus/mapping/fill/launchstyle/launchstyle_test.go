package launchstyle

import (
	"context"
	"errors"
	"testing"

	"git.apache.org/thrift.git/lib/go/thrift"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/stretchr/testify/assert"
)

type errLaunchShakeKV struct {
	err error
}

func (e errLaunchShakeKV) Get(context.Context, model.LaunchShakeKey) (model.LaunchShake, error) {
	return model.LaunchShake{}, e.err
}

func (e errLaunchShakeKV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (e errLaunchShakeKV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

type recordLaunchShakeKV struct {
	key model.LaunchShakeKey
}

func (r *recordLaunchShakeKV) Get(_ context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	r.key = key
	roll := 35.0
	return model.LaunchShake{SlopeRoll: &roll}, nil
}

func (r *recordLaunchShakeKV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (r *recordLaunchShakeKV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

func TestFillLaunchStyleLogic_getStyleType(t *testing.T) {
	logic := &FillLaunchStyleLogic{}

	tests := []struct {
		name     string
		asset    *ad_v2.Asset
		expected string
	}{
		{
			name: "shake style",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{StyleShake},
			},
			expected: StyleShake,
		},
		{
			name: "flip style",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{StyleFlip},
			},
			expected: StyleFlip,
		},
		{
			name: "swipe_all style",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{StyleSwipeAll},
			},
			expected: StyleSwipeAll,
		},
		{
			name: "none style",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{StyleNone},
			},
			expected: StyleNone,
		},
		{
			name: "empty styles",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{},
			},
			expected: StyleNone,
		},
		{
			name:     "nil styles",
			asset:    &ad_v2.Asset{},
			expected: StyleNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := logic.getStyleType(tt.asset)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFillLaunchStyleLogic_getLaunchShakeParamsFallbackOnKVError(t *testing.T) {
	logic := &FillLaunchStyleLogic{
		LaunchShakeKV: errLaunchShakeKV{err: errors.New("kv failed")},
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 5,
				IOS:     4,
				Harmony: 3,
			},
		},
	}

	got, ok := logic.getLaunchShakeParams(context.Background(), &ad_v2.Asset{}, model.LaunchShakePlatformAndroid, 310000, "10.100.0", 1, 1, 0, "", 0)
	assert.True(t, ok)
	assert.Equal(t, 2000.0, got.GetSlope())
	assert.Equal(t, 2000.0, got.GetSlopePitch())
	assert.Equal(t, 35.0, got.GetSlopeRoll())
	assert.Equal(t, 1.53, got.GetAcceleration())
}

func TestFillLaunchStyleLogic_getLaunchShakeParamsUsesApolloLevel(t *testing.T) {
	kv := &recordLaunchShakeKV{}
	logic := &FillLaunchStyleLogic{
		LaunchShakeKV: kv,
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 4,
				IOS:     3,
				Harmony: 2,
			},
			UseAdxPersonal: true,
		},
	}
	_, ok := logic.getLaunchShakeParams(context.Background(), &ad_v2.Asset{
		CreativeAssetReverse: &ad_v2.FlipInfo{
			Android: &ad_v2.Angle{Level: thrift.Int64Ptr(1)},
		},
	}, model.LaunchShakePlatformAndroid, 310000, "10.100.0", 1, 1, 0, "", 0)
	assert.True(t, ok)
	assert.Equal(t, int64(4), kv.key.ShakeLevel)
	assert.True(t, kv.key.UsePersonal)
	assert.False(t, kv.key.IsShake)
}

func TestFillLaunchStyleLogic_getLaunchShakeParamsMarksShakeKey(t *testing.T) {
	kv := &recordLaunchShakeKV{}
	logic := &FillLaunchStyleLogic{
		LaunchShakeKV: kv,
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 4,
			},
		},
	}
	_, ok := logic.getLaunchShakeParams(context.Background(), &ad_v2.Asset{
		ClickButtonStyles: []string{StyleShake},
	}, model.LaunchShakePlatformAndroid, 310000, "10.100.0", 1, 1, 0, "", 0)
	assert.True(t, ok)
	assert.True(t, kv.key.IsShake)
}

func TestFillLaunchStyleLogic_getDynamicEffectFallbackToAssetField(t *testing.T) {
	logic := &FillLaunchStyleLogic{}

	tests := []struct {
		name  string
		asset *ad_v2.Asset
		want  int32
	}{
		{
			name: "style takes precedence",
			asset: &ad_v2.Asset{
				ClickButtonStyles: []string{StyleFlip},
				DynamicEffect:     thrift.Int32Ptr(DynamicEffectSwipe),
			},
			want: DynamicEffectFlip,
		},
		{
			name: "fallback to direct flip click dynamic effect",
			asset: &ad_v2.Asset{
				DynamicEffect: thrift.Int32Ptr(DynamicEffectFlipClick),
			},
			want: DynamicEffectFlipClick,
		},
		{
			name: "fallback to direct swipe dynamic effect",
			asset: &ad_v2.Asset{
				DynamicEffect: thrift.Int32Ptr(DynamicEffectSwipe),
			},
			want: DynamicEffectSwipe,
		},
		{
			name:  "nil asset",
			asset: nil,
			want:  DynamicEffectNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, logic.getDynamicEffect(tt.asset))
		})
	}
}

func TestFillLaunchStyleLogic_getShakeParams(t *testing.T) {
	logic := &FillLaunchStyleLogic{}

	tests := []struct {
		name              string
		styleType         string
		expectedDynEffect int32
	}{
		{
			name:              "shake style",
			styleType:         StyleShake,
			expectedDynEffect: int32(DynamicEffectShake),
		},
		{
			name:              "flip style",
			styleType:         StyleFlip,
			expectedDynEffect: int32(DynamicEffectFlip),
		},
		{
			name:              "click flip style",
			styleType:         StyleClickFlip,
			expectedDynEffect: int32(DynamicEffectFlipClick),
		},
		{
			name:              "none style",
			styleType:         StyleNone,
			expectedDynEffect: int32(0),
		},
		{
			name:              "swipe_all style defaults to none",
			styleType:         StyleSwipeAll,
			expectedDynEffect: int32(0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dynamicEffect := logic.getShakeParams(tt.styleType)
			assert.Equal(t, tt.expectedDynEffect, dynamicEffect)
		})
	}
}
