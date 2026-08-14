package rightslideconfig

import (
	"context"
	"errors"
	"testing"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type testVersionKV struct {
	threshold string
	err       error
}

func (t testVersionKV) Get(context.Context, model.LaunchShakeVersionKey) (string, error) {
	return t.threshold, t.err
}

func (t testVersionKV) Set(context.Context, model.LaunchShakeVersionKey, string) error {
	return nil
}

func (t testVersionKV) Del(context.Context, model.LaunchShakeVersionKey) error {
	return nil
}

func testConfig() *Config {
	return &Config{
		Rate:             80,
		PlatformZoneRate: map[int64]map[int64]int{2: {100: 60}},
		ZoneIDs:          []int64{100},
		OldParams: map[string]ClientParams{
			platformIOS:     {Type: 3, Tips: "ios-old"},
			platformAndroid: {Type: 3, Tips: "android-old"},
		},
		NewParams: map[string]ClientParams{
			platformIOS:     {Type: 3, Tips: "ios-new"},
			platformAndroid: {Type: 3, Tips: "android-new"},
		},
	}
}

func TestKVGetSelectsParamsByVersionAndKeepsGlobalPolicy(t *testing.T) {
	tests := []struct {
		name       string
		platform   int64
		appVersion string
		threshold  string
		versionErr error
		wantGroup  VersionGroup
		wantTips   string
	}{
		{name: "android before threshold", platform: model.LaunchShakePlatformAndroid, appVersion: "11.1.9", threshold: "11.2.0", wantGroup: VersionGroupOld, wantTips: "android-old"},
		{name: "android at threshold", platform: model.LaunchShakePlatformAndroid, appVersion: "11.2.0", threshold: "11.2.0", wantGroup: VersionGroupOld, wantTips: "android-old"},
		{name: "android equivalent threshold", platform: model.LaunchShakePlatformAndroid, appVersion: "11.2.0", threshold: "11.2", wantGroup: VersionGroupOld, wantTips: "android-old"},
		{name: "android after threshold", platform: model.LaunchShakePlatformAndroid, appVersion: "11.2.1", threshold: "11.2.0", wantGroup: VersionGroupNew, wantTips: "android-new"},
		{name: "ios after threshold", platform: model.LaunchShakePlatformIOS, appVersion: "11.2.1", threshold: "11.2.0", wantGroup: VersionGroupNew, wantTips: "ios-new"},
		{name: "version kv error", platform: model.LaunchShakePlatformAndroid, appVersion: "11.2.1", threshold: "11.2.0", versionErr: errors.New("version unavailable"), wantGroup: VersionGroupOld, wantTips: "android-old"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kv := &KV{VersionKV: testVersionKV{threshold: tt.threshold, err: tt.versionErr}, config: testConfig()}
			got, err := kv.Get(context.Background(), Key{Platform: tt.platform, AppVersion: tt.appVersion})
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if got.VersionGroup != tt.wantGroup || got.Params.Tips != tt.wantTips {
				t.Fatalf("Get() group/tips = %s/%s, want %s/%s", got.VersionGroup, got.Params.Tips, tt.wantGroup, tt.wantTips)
			}
			if got.Rate != 80 || got.PlatformZoneRate[2][100] != 60 || len(got.ZoneIDs) != 1 || got.ZoneIDs[0] != 100 {
				t.Fatalf("global policy changed: %+v", got)
			}
		})
	}
}

func TestKVGetFallsBackToOldWhenNewParamsMissing(t *testing.T) {
	cfg := testConfig()
	delete(cfg.NewParams, platformAndroid)
	kv := &KV{VersionKV: testVersionKV{threshold: "11.2.0"}, config: cfg}

	got, err := kv.Get(context.Background(), Key{Platform: model.LaunchShakePlatformAndroid, AppVersion: "11.2.1"})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.VersionGroup != VersionGroupOld || got.Params.Tips != "android-old" {
		t.Fatalf("Get() = %+v, want old params", got)
	}
}

func TestKVGetReturnsNotFoundWhenPlatformMissing(t *testing.T) {
	kv := &KV{VersionKV: testVersionKV{threshold: "11.2.0"}, config: testConfig()}

	_, err := kv.Get(context.Background(), Key{Platform: model.LaunchShakePlatformHarmony, AppVersion: "11.2.1"})
	if !errors.Is(err, db.ErrNotFound) {
		t.Fatalf("Get() error = %v, want %v", err, db.ErrNotFound)
	}
}

func TestPlatformConfigKey(t *testing.T) {
	tests := []struct {
		platform int64
		want     string
	}{
		{platform: model.LaunchShakePlatformIOS, want: "iOS"},
		{platform: model.LaunchShakePlatformAndroid, want: "Android"},
		{platform: model.LaunchShakePlatformHarmony, want: ""},
	}

	for _, tt := range tests {
		if got := platformConfigKey(tt.platform); got != tt.want {
			t.Fatalf("platformConfigKey(%d) = %q, want %q", tt.platform, got, tt.want)
		}
	}
}
