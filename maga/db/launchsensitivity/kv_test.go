package launchsensitivity

import (
	"context"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func newKVWithPolicies(policies []Policy) *KV {
	kv := &KV{}
	list := append([]Policy(nil), policies...)
	for i := range list {
		list[i].Rules = append([]Rule(nil), list[i].Rules...)
		for j := range list[i].Rules {
			normalizeRule(&list[i].Rules[j])
		}
	}
	listPtr := new([]Policy)
	*listPtr = list
	kv.data.Store(listPtr)
	return kv
}

func ptr[T any](v T) *T {
	return &v
}

func activePolicy(adID int64, rules []Rule) Policy {
	return Policy{
		ID:        1,
		AdID:      adID,
		StartTime: time.Now().Add(-time.Hour),
		EndTime:   time.Now().Add(time.Hour),
		Rules:     rules,
	}
}

func TestGetMatchesJSONRuleAndAngleMapping(t *testing.T) {
	rules, err := parseRules([]byte(`{
		"rules": [{
			"platforms": ["android"],
			"city_group": "beijing",
			"version_group": "old",
			"direction": "double",
			"ratio": 100,
			"shake": {
				"slope_roll": 30,
				"slope_roll_pair": 8,
				"slope_pitch": 40,
				"slope_pitch_pair": 6
			}
		}]
	}`))
	if err != nil {
		t.Fatalf("parseRules() error = %v", err)
	}
	kv := newKVWithPolicies([]Policy{activePolicy(1001, rules)})

	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:     model.LaunchShakePlatformAndroid,
		CityCode:     model.LaunchShakeBeijingCityCode,
		GloryAdID:    1001,
		VersionClass: model.LaunchShakeVersionClassDoublePairOld,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.SlopeRoll == nil || *got.SlopeRoll != 30 {
		t.Fatalf("SlopeRoll = %#v, want 30", got.SlopeRoll)
	}
	if got.SlopeRollPair == nil || *got.SlopeRollPair != 8 {
		t.Fatalf("SlopeRollPair = %#v, want 8", got.SlopeRollPair)
	}
	if got.SlopePitch == nil || *got.SlopePitch != 40 {
		t.Fatalf("SlopePitch = %#v, want 40", got.SlopePitch)
	}
	if got.SlopePitchPair == nil || *got.SlopePitchPair != 6 {
		t.Fatalf("SlopePitchPair = %#v, want 6", got.SlopePitchPair)
	}
}

func TestGetSkipsLatestVersionClass(t *testing.T) {
	roll := 18.0
	kv := newKVWithPolicies([]Policy{activePolicy(1001, []Rule{{
		Platforms:    []string{"android"},
		VersionGroup: versionGroupLatest,
		Ratio:        ptr(int32(100)),
		Shake:        model.LaunchShake{SlopeRoll: &roll},
	}})})

	_, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:     model.LaunchShakePlatformAndroid,
		CityCode:     310000,
		GloryAdID:    1001,
		VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
	})
	if err == nil {
		t.Fatal("Get() error = nil, want not found for latest version class")
	}
}

func TestGetSupportsAllPlatformsAndVersionGroups(t *testing.T) {
	ratio := int32(100)
	roll := 18.0
	kv := newKVWithPolicies([]Policy{activePolicy(1001, []Rule{{
		Platforms:    []string{"ios", "harmonyos"},
		CityGroup:    cityGroupNonBeijing,
		VersionGroup: versionGroupOld,
		Ratio:        &ratio,
		Shake:        model.LaunchShake{SlopeRoll: &roll},
	}})})

	for _, platform := range []int64{model.LaunchShakePlatformIOS, model.LaunchShakePlatformHarmony} {
		got, err := kv.Get(context.Background(), model.LaunchShakeKey{
			Platform:     platform,
			CityCode:     310000,
			GloryAdID:    1001,
			VersionClass: model.LaunchShakeVersionClassDoubleSame,
		})
		if err != nil {
			t.Fatalf("Get(platform=%d) error = %v", platform, err)
		}
		if got.SlopeRoll == nil || *got.SlopeRoll != 18 {
			t.Fatalf("Get(platform=%d) SlopeRoll = %#v, want 18", platform, got.SlopeRoll)
		}
	}
}

func TestGetUsesProvidedVersionClassOnly(t *testing.T) {
	roll := 18.0
	kv := newKVWithPolicies([]Policy{activePolicy(1001, []Rule{{
		Platforms:    []string{"android"},
		VersionGroup: versionGroupLatest,
		Ratio:        ptr(int32(100)),
		Shake:        model.LaunchShake{SlopeRoll: &roll},
	}})})

	_, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:   model.LaunchShakePlatformAndroid,
		CityCode:   310000,
		AppVersion: "10.999.0",
		GloryAdID:  1001,
	})
	if err == nil {
		t.Fatal("Get() error = nil, want not found when VersionClass is not provided")
	}
}

func TestGetSingleDirectionAddsShakeLimit(t *testing.T) {
	kv := newKVWithPolicies([]Policy{activePolicy(1001, []Rule{{
		Platforms: []string{"android"},
		Direction: directionSingle,
		Shake: model.LaunchShake{
			SlopeRoll:     ptr(35.0),
			SlopeRollPair: ptr(5.0),
		},
	}})})

	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:     model.LaunchShakePlatformAndroid,
		CityCode:     120000,
		GloryAdID:    1001,
		VersionClass: model.LaunchShakeVersionClassSingle,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.SlopeRoll == nil || *got.SlopeRoll != 35 {
		t.Fatalf("SlopeRoll = %#v, want 35", got.SlopeRoll)
	}
	if got.SlopeRollPair == nil || *got.SlopeRollPair != 5 {
		t.Fatalf("SlopeRollPair = %#v, want 5", got.SlopeRollPair)
	}
	if got.ShakeLimit == nil || *got.ShakeLimit != 1 {
		t.Fatalf("ShakeLimit = %#v, want 1", got.ShakeLimit)
	}
}

func TestGetSkipsExpiredAndZeroRatio(t *testing.T) {
	zero := int32(0)
	roll := 18.0
	kv := newKVWithPolicies([]Policy{
		{
			ID:        1,
			AdID:      1001,
			StartTime: time.Now().Add(-2 * time.Hour),
			EndTime:   time.Now().Add(-time.Hour),
			Rules:     []Rule{{Shake: model.LaunchShake{SlopeRoll: &roll}}},
		},
		activePolicy(1001, []Rule{{
			Ratio: &zero,
			Shake: model.LaunchShake{SlopeRoll: &roll},
		}}),
	})

	_, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:     model.LaunchShakePlatformAndroid,
		CityCode:     120000,
		GloryAdID:    1001,
		VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
	})
	if err == nil {
		t.Fatal("Get() error = nil, want not found")
	}
}
