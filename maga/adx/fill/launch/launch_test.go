package launch

import (
	"context"
	"errors"
	"testing"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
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

func TestShouldDropLaunchAdByClientVersion(t *testing.T) {
	logic := &FillLaunch{}
	param := &launchParam{
		zoneID:        int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH),
		clientVersion: typeconv.ToPointer("10.94.0"),
	}

	tests := []struct {
		name string
		adV2 *ad_v2.AdV2
		want bool
	}{
		{
			name: "ball multiway animation",
			adV2: &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
				{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("ball_multiway")}},
			}},
			want: true,
		},
		{
			name: "other animation",
			adV2: &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
				{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("swipe_up")}},
			}},
			want: false,
		},
		{
			name: "shake allowed",
			adV2: &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
				{Asset: &ad_v2.Asset{DynamicEffect: typeconv.ToPointer(int32(dynamicEffectShake))}},
			}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logic.shouldDropLaunchAdByClientVersion(tt.adV2, param); got != tt.want {
				t.Fatalf("shouldDropLaunchAdByClientVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetLaunchShakeFallbackOnKVError(t *testing.T) {
	logic := &FillLaunch{
		LaunchShakeKV: errLaunchShakeKV{err: errors.New("kv failed")},
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 5,
				IOS:     4,
				Harmony: 3,
			},
		},
	}

	got, ok := logic.getLaunchShake(&ad_v2.Asset{}, nil, &launchParam{
		platform:      model.LaunchShakePlatformAndroid,
		cityCode:      310000,
		clientVersion: typeconv.ToPointer("10.100.0"),
	}, 0)
	if !ok {
		t.Fatal("getLaunchShake() ok = false, want true")
	}
	if got.GetSlope() != 2000 {
		t.Fatalf("Slope = %v, want 2000", got.GetSlope())
	}
	if got.GetSlopePitch() != 2000 {
		t.Fatalf("SlopePitch = %v, want 2000", got.GetSlopePitch())
	}
	if got.GetSlopeRoll() != 35 {
		t.Fatalf("SlopeRoll = %v, want 35", got.GetSlopeRoll())
	}
	if got.GetAcceleration() != 1.53 {
		t.Fatalf("Acceleration = %v, want 1.53", got.GetAcceleration())
	}
}

func TestGetLaunchShakeProgrammaticUsesApolloLevel(t *testing.T) {
	kv := &recordLaunchShakeKV{}
	logic := &FillLaunch{
		LaunchShakeKV: kv,
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 3,
				IOS:     2,
				Harmony: 1,
			},
			UseAdxPersonal: true,
		},
	}
	_, ok := logic.getLaunchShake(&ad_v2.Asset{
		CreativeAssetReverse: &ad_v2.FlipInfo{
			Android: &ad_v2.Angle{Level: typeconv.ToPointer[int64](1)},
		},
	}, nil, &launchParam{
		platform:      model.LaunchShakePlatformAndroid,
		cityCode:      310000,
		clientVersion: typeconv.ToPointer("10.100.0"),
	}, 0)
	if !ok {
		t.Fatal("getLaunchShake() ok = false, want true")
	}
	if kv.key.ShakeLevel != 3 {
		t.Fatalf("ShakeLevel = %d, want 3", kv.key.ShakeLevel)
	}
	if !kv.key.UsePersonal {
		t.Fatal("UsePersonal = false, want true")
	}
	if kv.key.IsShake {
		t.Fatal("IsShake = true, want false")
	}
}

func TestGetLaunchShakeMarksShakeKey(t *testing.T) {
	kv := &recordLaunchShakeKV{}
	logic := &FillLaunch{
		LaunchShakeKV: kv,
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 3,
			},
		},
	}
	_, ok := logic.getLaunchShake(&ad_v2.Asset{
		DynamicEffect: typeconv.ToPointer(int32(dynamicEffectShake)),
	}, nil, &launchParam{
		platform:      model.LaunchShakePlatformAndroid,
		cityCode:      310000,
		clientVersion: typeconv.ToPointer("10.100.0"),
	}, 0)
	if !ok {
		t.Fatal("getLaunchShake() ok = false, want true")
	}
	if !kv.key.IsShake {
		t.Fatal("IsShake = false, want true")
	}
}

func TestGetLaunchShakeBrandCapsApolloMaxLevel(t *testing.T) {
	kv := &recordLaunchShakeKV{}
	logic := &FillLaunch{
		BrandLaunchShakeKV: kv,
		LaunchShakeMaxLevel: &model.LaunchShakeApolloConfig{
			MaxLevel: model.LaunchShakeApolloMaxLevel{
				Android: 4,
				IOS:     3,
				Harmony: 2,
			},
			UseRayPersonal: true,
		},
	}
	_, ok := logic.getLaunchShake(&ad_v2.Asset{
		CreativeAssetReverse: &ad_v2.FlipInfo{
			Android: &ad_v2.Angle{Level: typeconv.ToPointer[int64](5)},
		},
	}, &adxItem.Item{SaleType: adxorder.SaleTypePDB}, &launchParam{
		platform:      model.LaunchShakePlatformAndroid,
		cityCode:      310000,
		clientVersion: typeconv.ToPointer("10.100.0"),
	}, 0)
	if !ok {
		t.Fatal("getLaunchShake() ok = false, want true")
	}
	if kv.key.ShakeLevel != 4 {
		t.Fatalf("ShakeLevel = %d, want 4", kv.key.ShakeLevel)
	}
	if !kv.key.UsePersonal {
		t.Fatal("UsePersonal = false, want true")
	}
}

func TestShouldDropLaunchAdByClientVersion_LowVersionAllowed(t *testing.T) {
	logic := &FillLaunch{}
	param := &launchParam{
		zoneID:        int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH),
		clientVersion: typeconv.ToPointer("10.93.9"),
	}
	adV2 := &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
		{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("ball_multiway")}},
	}}

	if logic.shouldDropLaunchAdByClientVersion(adV2, param) {
		t.Fatal("low version should not be filtered")
	}
}

func TestRewriteSwipeAllByClientVersion(t *testing.T) {
	tests := []struct {
		name          string
		clientVersion string
		input         []string
		want          []string
	}{
		{
			name:          "rewrite swipe all below 8320",
			clientVersion: "8.31.9",
			input:         []string{swipeAll, swipeUp},
			want:          []string{swipeUp, swipeUp},
		},
		{
			name:          "keep swipe all at 8320 and above",
			clientVersion: "8.32.0",
			input:         []string{swipeAll, swipeUp},
			want:          []string{swipeAll, swipeUp},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asset := &ad_v2.Asset{ClickButtonStyles: append([]string(nil), tt.input...)}
			param := &launchParam{clientVersion: typeconv.ToPointer(tt.clientVersion)}

			rewriteSwipeAllByClientVersion(asset, param)

			if len(asset.ClickButtonStyles) != len(tt.want) {
				t.Fatalf("len(clickButtonStyles) = %d, want %d", len(asset.ClickButtonStyles), len(tt.want))
			}
			for i := range tt.want {
				if asset.ClickButtonStyles[i] != tt.want[i] {
					t.Fatalf("clickButtonStyles[%d] = %s, want %s", i, asset.ClickButtonStyles[i], tt.want[i])
				}
			}
		})
	}
}
