package launchshakedb

import (
	"context"
	"testing"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type testVersionKV struct {
	threshold string
}

func (t testVersionKV) Get(context.Context, model.LaunchShakeVersionKey) (string, error) {
	return t.threshold, nil
}

func (t testVersionKV) Set(context.Context, model.LaunchShakeVersionKey, string) error {
	return nil
}

func (t testVersionKV) Del(context.Context, model.LaunchShakeVersionKey) error {
	return nil
}

type testPersonalKV struct {
	value model.LaunchShake
	err   error
}

func (t testPersonalKV) Get(context.Context, model.LaunchShakeKey) (model.LaunchShake, error) {
	if t.err != nil {
		return model.LaunchShake{}, t.err
	}
	return t.value, nil
}

func (t testPersonalKV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (t testPersonalKV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

type recordPersonalKV struct {
	keys []model.LaunchShakeKey
}

func (r *recordPersonalKV) Get(_ context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	r.keys = append(r.keys, key)
	return model.LaunchShake{}, db.ErrNotFound
}

func (r *recordPersonalKV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (r *recordPersonalKV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

func mustNewKV(t *testing.T, versionKV db.KV[model.LaunchShakeVersionKey, string], personalKV db.KV[model.LaunchShakeKey, model.LaunchShake]) *KV {
	t.Helper()
	kv, err := New(versionKV, personalKV)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return kv
}

func TestKVVersionClassRanges(t *testing.T) {
	cases := []struct {
		name       string
		platform   int64
		appVersion string
		versionX   string
		want       model.LaunchShakeVersionClass
	}{
		{
			name:       "android single before 10.77.0",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "10.76.9",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassSingle,
		},
		{
			name:       "android double same from 10.77.0",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "10.77.0",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoubleSame,
		},
		{
			name:       "ios single before 10.101.0",
			platform:   model.LaunchShakePlatformIOS,
			appVersion: "10.100.9",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassSingle,
		},
		{
			name:       "ios double same from 10.101.0",
			platform:   model.LaunchShakePlatformIOS,
			appVersion: "10.101.0",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoubleSame,
		},
		{
			name:       "harmony single before 10.102.0",
			platform:   model.LaunchShakePlatformHarmony,
			appVersion: "10.101.9",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassSingle,
		},
		{
			name:       "harmony double same from 10.102.0",
			platform:   model.LaunchShakePlatformHarmony,
			appVersion: "10.102.0",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoubleSame,
		},
		{
			name:       "double pair starts at 11.1.0",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "11.1.0",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoublePairOld,
		},
		{
			name:       "version x belongs to old",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "11.2.0",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoublePairOld,
		},
		{
			name:       "semantic equivalent version x belongs to old",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "11.2.0",
			versionX:   "11.2",
			want:       model.LaunchShakeVersionClassDoublePairOld,
		},
		{
			name:       "after version x belongs to latest",
			platform:   model.LaunchShakePlatformAndroid,
			appVersion: "11.2.1",
			versionX:   "11.2.0",
			want:       model.LaunchShakeVersionClassDoublePairLatest,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			personal := &recordPersonalKV{}
			kv := mustNewKV(t, testVersionKV{threshold: tc.versionX}, personal)
			_, _ = kv.Get(context.Background(), model.LaunchShakeKey{
				Platform:    tc.platform,
				CityCode:    310000,
				AppVersion:  tc.appVersion,
				ShakeLevel:  3,
				UsePersonal: true,
			})
			if len(personal.keys) != 1 {
				t.Fatalf("personal Get called %d times, want 1", len(personal.keys))
			}
			if got := personal.keys[0].VersionClass; got != tc.want {
				t.Fatalf("VersionClass = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestKVTableFallback(t *testing.T) {
	kv := mustNewKV(t, testVersionKV{threshold: "10.100.0"}, testPersonalKV{err: db.ErrNotFound})
	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:   model.LaunchShakePlatformAndroid,
		CityCode:   120000,
		AppVersion: "11.2.0",
		ShakeLevel: 5,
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
	if got.ShakeLimit != nil {
		t.Fatalf("ShakeLimit = %#v, want nil", got.ShakeLimit)
	}
}

func TestDefaultConfigsDoNotSetTypeAndUseFixedAcceleration(t *testing.T) {
	tables, err := mustLoadDefaultTables()
	if err != nil {
		t.Fatalf("mustLoadDefaultTables() error = %v", err)
	}
	for tableName, table := range map[string]RuleTable{
		"single":     tables.single,
		"doubleSame": tables.doubleSame,
		"doublePair": tables.doublePair,
	} {
		for _, rule := range table.rules {
			if rule.Shake.Type != nil {
				t.Fatalf("%s %s Type = %#v, want nil", tableName, rule.Source, rule.Shake.Type)
			}
			if rule.Shake.Acceleration == nil || *rule.Shake.Acceleration != 1.53 {
				t.Fatalf("%s %s Acceleration = %#v, want 1.53", tableName, rule.Source, rule.Shake.Acceleration)
			}
			if rule.Shake.SlopePitch == nil || *rule.Shake.SlopePitch != 2000 {
				t.Fatalf("%s %s SlopePitch = %#v, want 2000", tableName, rule.Source, rule.Shake.SlopePitch)
			}
		}
	}
}

func TestDefaultConfigsMatchTableSpec(t *testing.T) {
	tables, err := mustLoadDefaultTables()
	if err != nil {
		t.Fatalf("mustLoadDefaultTables() error = %v", err)
	}

	cases := []struct {
		name       string
		table      RuleTable
		key        model.LaunchShakeKey
		slopeRoll  float64
		rollPair   *float64
		shakeLimit *int32
	}{
		{
			name:  "single low non beijing",
			table: tables.single,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   1,
				VersionClass: model.LaunchShakeVersionClassSingle,
			},
			slopeRoll:  60,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "single low beijing",
			table: tables.single,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformIOS,
				CityCode:     model.LaunchShakeBeijingCityCode,
				ShakeLevel:   1,
				VersionClass: model.LaunchShakeVersionClassSingle,
			},
			slopeRoll:  70,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "single low plus non beijing",
			table: tables.single,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   2,
				VersionClass: model.LaunchShakeVersionClassSingle,
			},
			slopeRoll:  60,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "single medium beijing",
			table: tables.single,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformIOS,
				CityCode:     model.LaunchShakeBeijingCityCode,
				ShakeLevel:   3,
				VersionClass: model.LaunchShakeVersionClassSingle,
			},
			slopeRoll:  70,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "double same low",
			table: tables.doubleSame,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   1,
				VersionClass: model.LaunchShakeVersionClassDoubleSame,
			},
			slopeRoll: 40,
		},
		{
			name:  "double pair low plus latest",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   2,
				VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
			},
			slopeRoll: 35,
			rollPair:  float64Ptr(35),
		},
		{
			name:  "double pair low plus old",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformIOS,
				CityCode:     310000,
				ShakeLevel:   2,
				VersionClass: model.LaunchShakeVersionClassDoublePairOld,
			},
			slopeRoll: 35,
			rollPair:  float64Ptr(35),
		},
		{
			name:  "double pair high latest ios non beijing",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformIOS,
				CityCode:     310000,
				ShakeLevel:   4,
				VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
			},
			slopeRoll: 35,
			rollPair:  float64Ptr(5),
		},
		{
			name:  "double pair highest android beijing",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     model.LaunchShakeBeijingCityCode,
				ShakeLevel:   5,
				VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
			},
			slopeRoll: 35,
			rollPair:  float64Ptr(5),
		},
		{
			name:  "double pair highest old non beijing",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   5,
				VersionClass: model.LaunchShakeVersionClassDoublePairOld,
			},
			slopeRoll:  35,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "double same medium non beijing",
			table: tables.doubleSame,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   3,
				VersionClass: model.LaunchShakeVersionClassDoubleSame,
			},
			slopeRoll: 35,
		},
		{
			name:  "double same highest beijing",
			table: tables.doubleSame,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformIOS,
				CityCode:     model.LaunchShakeBeijingCityCode,
				ShakeLevel:   5,
				VersionClass: model.LaunchShakeVersionClassDoubleSame,
			},
			slopeRoll: 35,
		},
		{
			name:  "double same highest non beijing",
			table: tables.doubleSame,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformAndroid,
				CityCode:     310000,
				ShakeLevel:   5,
				VersionClass: model.LaunchShakeVersionClassDoubleSame,
			},
			slopeRoll:  35,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "single harmony highest non beijing",
			table: tables.single,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformHarmony,
				CityCode:     310000,
				ShakeLevel:   5,
				VersionClass: model.LaunchShakeVersionClassSingle,
			},
			slopeRoll:  35,
			shakeLimit: int32Ptr(1),
		},
		{
			name:  "double same harmony low",
			table: tables.doubleSame,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformHarmony,
				CityCode:     310000,
				ShakeLevel:   1,
				VersionClass: model.LaunchShakeVersionClassDoubleSame,
			},
			slopeRoll: 40,
		},
		{
			name:  "double pair harmony medium",
			table: tables.doublePair,
			key: model.LaunchShakeKey{
				Platform:     model.LaunchShakePlatformHarmony,
				CityCode:     310000,
				ShakeLevel:   3,
				VersionClass: model.LaunchShakeVersionClassDoublePairOld,
			},
			slopeRoll: 35,
			rollPair:  float64Ptr(35),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.table.Match(tc.key)
			if err != nil {
				t.Fatalf("Match() error = %v", err)
			}
			if got.SlopeRoll == nil || *got.SlopeRoll != tc.slopeRoll {
				t.Fatalf("SlopeRoll = %#v, want %v", got.SlopeRoll, tc.slopeRoll)
			}
			if tc.rollPair == nil {
				if got.SlopeRollPair != nil {
					t.Fatalf("SlopeRollPair = %#v, want nil", got.SlopeRollPair)
				}
			} else if got.SlopeRollPair == nil || *got.SlopeRollPair != *tc.rollPair {
				t.Fatalf("SlopeRollPair = %#v, want %v", got.SlopeRollPair, *tc.rollPair)
			}
			if tc.shakeLimit == nil {
				if got.ShakeLimit != nil {
					t.Fatalf("ShakeLimit = %#v, want nil", got.ShakeLimit)
				}
			} else if got.ShakeLimit == nil || *got.ShakeLimit != *tc.shakeLimit {
				t.Fatalf("ShakeLimit = %#v, want %v", got.ShakeLimit, *tc.shakeLimit)
			}
		})
	}
}

func TestKVPersonalOverridesAllVersionClasses(t *testing.T) {
	roll := 99.0
	kv := mustNewKV(t,
		testVersionKV{threshold: "10.100.0"},
		testPersonalKV{value: model.LaunchShake{SlopeRoll: &roll}},
	)
	for _, appVersion := range []string{"10.77.0", "10.90.0", "10.99.0", "10.101.0"} {
		got, err := kv.Get(context.Background(), model.LaunchShakeKey{
			Platform:    model.LaunchShakePlatformAndroid,
			CityCode:    120000,
			AppVersion:  appVersion,
			ShakeLevel:  5,
			UsePersonal: true,
		})
		if err != nil {
			t.Fatalf("Get(%s) error = %v", appVersion, err)
		}
		if got.SlopeRoll == nil || *got.SlopeRoll != 99 {
			t.Fatalf("Get(%s) SlopeRoll = %#v, want 99", appVersion, got.SlopeRoll)
		}
		if got.SlopePitch != nil {
			t.Fatalf("Get(%s) SlopePitch = %#v, want nil from personal value", appVersion, got.SlopePitch)
		}
	}
}

func TestKVSkipsPersonalWhenUsePersonalFalse(t *testing.T) {
	roll := 99.0
	kv := mustNewKV(t,
		testVersionKV{threshold: "10.100.0"},
		testPersonalKV{value: model.LaunchShake{SlopeRoll: &roll}},
	)
	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:   model.LaunchShakePlatformAndroid,
		CityCode:   120000,
		AppVersion: "10.101.0",
		ShakeLevel: 5,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.SlopeRoll == nil || *got.SlopeRoll == 99 {
		t.Fatalf("SlopeRoll = %#v, want table value instead of personal value", got.SlopeRoll)
	}
}

func float64Ptr(v float64) *float64 {
	return &v
}

func int32Ptr(v int32) *int32 {
	return &v
}

func TestKVPersonalFallbackUsesTable(t *testing.T) {
	kv := mustNewKV(t,
		testVersionKV{threshold: "11.2.0"},
		testPersonalKV{err: db.ErrNotFound},
	)
	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:   model.LaunchShakePlatformAndroid,
		CityCode:   120000,
		AppVersion: "11.1.0",
		ShakeLevel: 5,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.SlopeRoll == nil || *got.SlopeRoll != 35 {
		t.Fatalf("SlopeRoll = %#v, want table value 35", got.SlopeRoll)
	}
	if got.SlopeRollPair != nil {
		t.Fatalf("SlopeRollPair = %#v, want nil", got.SlopeRollPair)
	}
	if got.ShakeLimit == nil || *got.ShakeLimit != 1 {
		t.Fatalf("ShakeLimit = %#v, want table value 1", got.ShakeLimit)
	}
}
