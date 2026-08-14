package adxctradjdb

import (
	"context"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

var testCSTLoc = time.FixedZone("UTC+8", 8*60*60)

func cstTime(dateTime string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", dateTime, testCSTLoc)
	if err != nil {
		panic(err)
	}
	return t
}

func newRule(startDate, endDate, startTime, endTime string) *AdxCtrAdjustRule {
	return &AdxCtrAdjustRule{
		EffectiveStartDate: startDate,
		EffectiveEndDate:   endDate,
		EffectiveStartTime: startTime,
		EffectiveEndTime:   endTime,
	}
}

func TestMatchDateTime_NormalTimeRange(t *testing.T) {
	r := newRule("2026-04-24", "2026-04-30", "09:00", "18:00")

	cases := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"date-in time-in", cstTime("2026-04-25 12:00"), true},
		{"date-in time-start-boundary", cstTime("2026-04-25 09:00"), true},
		{"date-in time-end-boundary", cstTime("2026-04-25 18:00"), true},
		{"date-in time-before", cstTime("2026-04-25 08:59"), false},
		{"date-in time-after", cstTime("2026-04-25 18:01"), false},
		{"date-start-boundary", cstTime("2026-04-24 12:00"), true},
		{"date-end-boundary", cstTime("2026-04-30 12:00"), true},
		{"date-before", cstTime("2026-04-23 12:00"), false},
		{"date-after", cstTime("2026-05-01 12:00"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchDateTime(r, tc.now); got != tc.want {
				t.Errorf("matchDateTime = %v, want %v (now=%v)", got, tc.want, tc.now)
			}
		})
	}
}

func TestMatchDateTime_CrossMidnight(t *testing.T) {
	r := newRule("2026-04-24", "2026-04-30", "19:00", "06:00")

	cases := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"first-night 19:00", cstTime("2026-04-24 19:00"), true},
		{"first-night 23:30", cstTime("2026-04-24 23:30"), true},
		{"next-dawn 00:30", cstTime("2026-04-25 00:30"), true},
		{"next-dawn 06:00", cstTime("2026-04-25 06:00"), true},
		{"last-night 22:00 (Apr30)", cstTime("2026-04-30 22:00"), true},
		{"last-night carry-over 01:00 (May1)", cstTime("2026-05-01 01:00"), true},
		{"last-night carry-over 06:00 (May1)", cstTime("2026-05-01 06:00"), true},
		{"daytime gap 08:00 (Apr24)", cstTime("2026-04-24 08:00"), false},
		{"daytime gap 12:00 (Apr24)", cstTime("2026-04-24 12:00"), false},
		{"daytime gap 06:01 (Apr25)", cstTime("2026-04-25 06:01"), false},
		{"daytime gap 18:59 (Apr25)", cstTime("2026-04-25 18:59"), false},
		{"dawn before first night (Apr24 02:00)", cstTime("2026-04-24 02:00"), false},
		{"before-range night (Apr23 22:00)", cstTime("2026-04-23 22:00"), false},
		{"after-range 06:01 (May1)", cstTime("2026-05-01 06:01"), false},
		{"after-range 12:00 (May1)", cstTime("2026-05-01 12:00"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchDateTime(r, tc.now); got != tc.want {
				t.Errorf("matchDateTime = %v, want %v (now=%v)", got, tc.want, tc.now)
			}
		})
	}
}

func TestMatchDateTime_NoTimeRange(t *testing.T) {
	r := newRule("2026-04-24", "2026-04-30", "", "")

	cases := []struct {
		name string
		now  time.Time
		want bool
	}{
		{"date-in any time", cstTime("2026-04-25 03:00"), true},
		{"date-before", cstTime("2026-04-23 23:59"), false},
		{"date-after", cstTime("2026-05-01 00:00"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matchDateTime(r, tc.now); got != tc.want {
				t.Errorf("matchDateTime = %v, want %v (now=%v)", got, tc.want, tc.now)
			}
		})
	}
}

func TestMatchDateTime_NoConstraints(t *testing.T) {
	r := newRule("", "", "", "")
	if !matchDateTime(r, cstTime("2026-04-25 03:00")) {
		t.Error("no-constraint rule should always match")
	}
}

func TestMatchDateTime_TimezoneUTC(t *testing.T) {
	r := newRule("2026-04-25", "2026-04-25", "09:00", "18:00")

	if !matchDateTime(r, time.Date(2026, 4, 25, 4, 0, 0, 0, time.UTC)) {
		t.Error("UTC 04:00 (CST 12:00) should match 09:00-18:00")
	}
	if !matchDateTime(r, time.Date(2026, 4, 25, 1, 0, 0, 0, time.UTC)) {
		t.Error("UTC 01:00 (CST 09:00) should match 09:00-18:00")
	}
	if matchDateTime(r, time.Date(2026, 4, 25, 0, 59, 0, 0, time.UTC)) {
		t.Error("UTC 00:59 (CST 08:59) should not match 09:00-18:00")
	}
	if matchDateTime(r, time.Date(2026, 4, 25, 11, 0, 0, 0, time.UTC)) {
		t.Error("UTC 11:00 (CST 19:00) should not match 09:00-18:00")
	}
}

func TestGetIncludesShakeLimit(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:   RuleTypeCtrAdjust,
		ParamsJson: `{"tips":"滑动至详情页或第三方应用","slope":70,"slope_roll":35,"slope_pitch":2000,"shake_limit":1}`,
	}}}

	shake, err := kv.Get(context.Background(), model.LaunchShakeKey{
		VersionClass: model.LaunchShakeVersionClassDoublePairOld,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if shake.ShakeLimit == nil || *shake.ShakeLimit != 1 {
		t.Fatalf("ShakeLimit = %#v, want 1", shake.ShakeLimit)
	}
}

func TestGetIncludesDoubleSameVersionClass(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:   RuleTypeCtrAdjust,
		ParamsJson: `{"tips":"ctr","slope_roll":35,"shake_limit":1}`,
	}}}

	shake, err := kv.Get(context.Background(), model.LaunchShakeKey{
		VersionClass: model.LaunchShakeVersionClassDoubleSame,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if shake.Content == nil || *shake.Content != "ctr" {
		t.Fatalf("Content = %#v, want ctr", shake.Content)
	}
	if shake.ShakeLimit == nil || *shake.ShakeLimit != 1 {
		t.Fatalf("ShakeLimit = %#v, want 1", shake.ShakeLimit)
	}
}

func TestGetSkipsLatestVersionClass(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:   RuleTypeCtrAdjust,
		ParamsJson: `{"tips":"ctr"}`,
	}}}

	if _, err := kv.Get(context.Background(), model.LaunchShakeKey{
		VersionClass: model.LaunchShakeVersionClassDoublePairLatest,
	}); err == nil {
		t.Fatal("Get() error = nil, want not found for latest version class")
	}
}

func TestGetParsesPairFields(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:   RuleTypeCtrAdjust,
		ParamsJson: `{"tips":"ctr","slope_roll":35,"slope_roll_pair":5,"shake_limit":1}`,
	}}}

	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		VersionClass: model.LaunchShakeVersionClassDoublePairOld,
	})
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.Content == nil || *got.Content != "ctr" {
		t.Fatalf("Content = %#v, want ctr", got.Content)
	}
	if got.SlopeRollPair == nil || *got.SlopeRollPair != 5 {
		t.Fatalf("SlopeRollPair = %#v, want 5", got.SlopeRollPair)
	}
	if got.ShakeLimit == nil || *got.ShakeLimit != 1 {
		t.Fatalf("ShakeLimit = %#v, want 1", got.ShakeLimit)
	}
}

func TestMatchRuleTypeIsolation(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{
		{
			ID:            1,
			RuleType:      RuleTypeNewJump,
			MaxAppVersion: "10.0.0",
		},
		{
			ID:         2,
			RuleType:   RuleTypeCtrAdjust,
			ParamsJson: `{"tips":"ctr"}`,
		},
	}}
	ctx := MatchContext{
		Platform:   platformTypeAndroid,
		AppVersion: "9.9.0",
		Now:        cstTime("2026-04-25 12:00"),
	}

	got, err := kv.Get(context.Background(), model.LaunchShakeKey{
		Platform:     ctx.Platform,
		AppVersion:   ctx.AppVersion,
		VersionClass: model.LaunchShakeVersionClassDoublePairOld,
	})
	if err != nil {
		t.Fatalf("Get() should return CTR shake, error = %v", err)
	}
	if got.Content == nil || *got.Content != "ctr" {
		t.Fatalf("Get() should return CTR shake, got %#v", got)
	}
	if !kv.MatchNewJump(ctx) {
		t.Fatal("MatchNewJump() should match ruleType=2")
	}
}

func TestMatchNewJumpMaxAppVersion(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:      RuleTypeNewJump,
		MaxAppVersion: "10.0.0",
	}}}
	ctx := MatchContext{Platform: platformTypeAndroid, Now: cstTime("2026-04-25 12:00")}

	ctx.AppVersion = "10.0.1"
	if kv.MatchNewJump(ctx) {
		t.Fatal("version above max should not match")
	}
	ctx.AppVersion = "10.0.0"
	if !kv.MatchNewJump(ctx) {
		t.Fatal("version equal max should match")
	}
	ctx.AppVersion = ""
	if kv.MatchNewJump(ctx) {
		t.Fatal("empty app version should not match when maxAppVersion is configured")
	}
}

func TestMatchNewJumpLeagueChannelIds(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType:         RuleTypeNewJump,
		LeagueChannelIds: []int64{1008, 1370},
	}}}

	if !kv.MatchNewJump(MatchContext{ChannelID: 1008, Platform: platformTypeAndroid, Now: cstTime("2026-04-25 12:00")}) {
		t.Fatal("configured channel should match")
	}
	if kv.MatchNewJump(MatchContext{ChannelID: 1009, Platform: platformTypeAndroid, Now: cstTime("2026-04-25 12:00")}) {
		t.Fatal("unconfigured channel should not match")
	}
}

func TestMatchNewJumpAndroidOnly(t *testing.T) {
	kv := &MysqlKV{data: []*AdxCtrAdjustRule{{
		RuleType: RuleTypeNewJump,
	}}}

	if kv.MatchNewJump(MatchContext{Platform: 1, Now: cstTime("2026-04-25 12:00")}) {
		t.Fatal("non-android platform should not match new jump")
	}
	if !kv.MatchNewJump(MatchContext{Platform: platformTypeAndroid, Now: cstTime("2026-04-25 12:00")}) {
		t.Fatal("android platform should match new jump")
	}
}

func TestMatchRuleDerivesProvinceCode(t *testing.T) {
	rule := &AdxCtrAdjustRule{
		RuleType:          RuleTypeNewJump,
		RegionProvinceIds: []int64{110000},
	}

	if !matchRule(rule, MatchContext{CityCode: 110101}) {
		t.Fatal("city 110101 should match province 110000")
	}
	if matchRule(rule, MatchContext{CityCode: 310101}) {
		t.Fatal("city 310101 should not match province 110000")
	}
}

func TestMatchRuleIgnoresCustomerTypes(t *testing.T) {
	rule := &AdxCtrAdjustRule{
		RuleType:      RuleTypeNewJump,
		CustomerTypes: []int64{999},
	}

	if !matchRule(rule, MatchContext{}) {
		t.Fatal("customer type targeting should be ignored")
	}
}
