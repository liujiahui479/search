package launchshakedb

import (
	"encoding/json"
	"strings"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	tableVersionGroupAll     = "all"
	tableVersionGroupOld     = "old"
	tableVersionGroupLatest  = "latest"
	tableCityGroupAll        = "all"
	tableCityGroupBeijing    = "beijing"
	tableCityGroupNonBeijing = "non_beijing"
)

type ruleFile struct {
	Rules []Rule `json:"rules"`
}

type Rule struct {
	Level        int64             `json:"level"`
	Platforms    []string          `json:"platforms"`
	CityGroup    string            `json:"city_group"`
	VersionGroup string            `json:"version_group"`
	Shake        model.LaunchShake `json:"shake"`
	Source       string            `json:"source"`
}

type RuleTable struct {
	rules []Rule
}

func ParseRuleTable(data []byte) (RuleTable, error) {
	var f ruleFile
	if err := json.Unmarshal(data, &f); err != nil {
		return RuleTable{}, err
	}
	return RuleTable{rules: f.Rules}, nil
}

func (t RuleTable) Match(key model.LaunchShakeKey) (model.LaunchShake, error) {
	for _, r := range t.rules {
		if !matchLevel(r.Level, key.ShakeLevel) {
			continue
		}
		if !matchPlatform(r.Platforms, key.Platform) {
			continue
		}
		if !matchCityGroup(r.CityGroup, key.CityCode) {
			continue
		}
		if !matchVersionGroup(r.VersionGroup, key.VersionClass) {
			continue
		}
		return r.Shake, nil
	}
	return model.LaunchShake{}, db.ErrNotFound
}

func matchLevel(ruleLevel, keyLevel int64) bool {
	if ruleLevel == 0 {
		return true
	}
	if ruleLevel == 5 {
		return keyLevel >= 5
	}
	return ruleLevel == keyLevel
}

func matchPlatform(platforms []string, platform int64) bool {
	if len(platforms) == 0 {
		return true
	}
	want := "android"
	switch platform {
	case model.LaunchShakePlatformIOS:
		want = "ios"
	case model.LaunchShakePlatformHarmony:
		want = "harmony"
	}
	for _, p := range platforms {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "all" || p == want || (want == "harmony" && p == "harmonyos") {
			return true
		}
	}
	return false
}

func matchCityGroup(group string, cityCode int64) bool {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "", tableCityGroupAll:
		return true
	case tableCityGroupBeijing:
		return cityCode == model.LaunchShakeBeijingCityCode
	case tableCityGroupNonBeijing:
		return cityCode != model.LaunchShakeBeijingCityCode
	default:
		return false
	}
}

func matchVersionGroup(group string, class model.LaunchShakeVersionClass) bool {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "", tableVersionGroupAll:
		return true
	case tableVersionGroupOld:
		return class != model.LaunchShakeVersionClassDoublePairLatest
	case tableVersionGroupLatest:
		return class == model.LaunchShakeVersionClassDoublePairLatest
	default:
		return false
	}
}
