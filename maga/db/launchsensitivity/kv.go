package launchsensitivity

import (
	"context"
	"database/sql"
	"encoding/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"math/rand"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	cityGroupAll        = "all"
	cityGroupBeijing    = "beijing"
	cityGroupNonBeijing = "non_beijing"
	versionGroupAll     = "all"
	versionGroupOld     = "old"
	versionGroupLatest  = "latest"
	directionSingle     = "single"
	directionDouble     = "double"
)

type Policy struct {
	ID            int64
	AdID          int64
	StartTime     time.Time
	EndTime       time.Time
	StrategyValue string
	Rules         []Rule
}

type ruleFile struct {
	Rules []Rule `json:"rules"`
}

type Rule struct {
	Level        int64             `json:"level"`
	Platforms    []string          `json:"platforms"`
	CityGroup    string            `json:"city_group"`
	VersionGroup string            `json:"version_group"`
	Direction    string            `json:"direction"`
	Ratio        *int32            `json:"ratio"`
	Shake        model.LaunchShake `json:"shake"`
	Source       string            `json:"source"`
}

type KV struct {
	DB   *sql.DB `inject:"db"`
	data atomic.Pointer[[]Policy]
}

func (k *KV) InitKV(_ map[string]string) (any, error) {
	if err := k.load(); err != nil {
		return nil, err
	}
	go k.asyncLoad()
	return k, nil
}

func (k *KV) Get(ctx context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	if key.GloryAdID == 0 {
		return model.LaunchShake{}, db.ErrNotFound
	}
	if key.VersionClass == model.LaunchShakeVersionClassDoublePairLatest {
		return model.LaunchShake{}, db.ErrNotFound
	}

	now := time.Now()
	for _, p := range k.getAll() {
		if p.AdID != key.GloryAdID {
			continue
		}
		if now.Before(p.StartTime) || now.After(p.EndTime) {
			continue
		}
		if shake, ok := matchRules(p.Rules, key); ok {
			return shake, nil
		}
	}
	return model.LaunchShake{}, db.ErrNotFound
}

func (k *KV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (k *KV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

func (k *KV) getAll() []Policy {
	p := k.data.Load()
	if p == nil {
		return nil
	}
	return *p
}

func (k *KV) asyncLoad() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		if err := k.load(); err != nil {
			log.Errorf(context.Background(), "[launchsensitivity] sync error: %v", err)
		}
	}
}

func (k *KV) load() error {
	cutoff := time.Now().Add(-time.Minute)
	query := `SELECT id, ad_id, start_time, end_time, strategy_value
		FROM launch_sensitivity_config
		WHERE is_disabled = 0 AND end_time > ?`

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := k.DB.QueryContext(ctx, query, cutoff)
	if err != nil {
		return err
	}
	defer rows.Close()

	list := make([]Policy, 0)
	for rows.Next() {
		var p Policy
		var strategyValue sql.NullString
		if scanErr := rows.Scan(&p.ID, &p.AdID, &p.StartTime, &p.EndTime, &strategyValue); scanErr != nil {
			log.Warnf(context.Background(), "[launchsensitivity] scan row error: %v", scanErr)
			continue
		}
		if !strategyValue.Valid || strings.TrimSpace(strategyValue.String) == "" {
			log.Warnf(context.Background(), "[launchsensitivity] empty strategy_value id=%d ad_id=%d", p.ID, p.AdID)
			continue
		}
		p.StrategyValue = strategyValue.String
		rules, parseErr := parseRules([]byte(strategyValue.String))
		if parseErr != nil {
			log.Warnf(context.Background(), "[launchsensitivity] parse strategy_value id=%d ad_id=%d error: %v", p.ID, p.AdID, parseErr)
			continue
		}
		p.Rules = rules
		list = append(list, p)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].ID < list[j].ID
	})
	listPtr := new([]Policy)
	*listPtr = list
	k.data.Store(listPtr)
	return nil
}

func parseRules(data []byte) ([]Rule, error) {
	var f ruleFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	for i := range f.Rules {
		normalizeRule(&f.Rules[i])
	}
	return f.Rules, nil
}

func normalizeRule(rule *Rule) {
	rule.Shake.Acceleration = typeconv.ToPointer(1.53)
	if strings.EqualFold(strings.TrimSpace(rule.Direction), directionSingle) {
		if rule.Shake.ShakeLimit == nil {
			rule.Shake.ShakeLimit = typeconv.ToPointer[int32](1)
		}
	}
}

func matchRules(rules []Rule, key model.LaunchShakeKey) (model.LaunchShake, bool) {
	for _, r := range rules {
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
		if r.Direction == directionDouble && key.VersionClass == model.LaunchShakeVersionClassSingle {
			continue
		}
		ratio := int32(100)
		if r.Ratio != nil {
			ratio = *r.Ratio
		}
		if ratio < 100 && rand.Intn(100) >= int(ratio) {
			continue
		}
		return r.Shake, true
	}
	return model.LaunchShake{}, false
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
	want := platformName(platform)
	for _, p := range platforms {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "all" || p == want || (want == "harmony" && p == "harmonyos") {
			return true
		}
	}
	return false
}

func platformName(platform int64) string {
	switch platform {
	case model.LaunchShakePlatformIOS:
		return "ios"
	case model.LaunchShakePlatformHarmony:
		return "harmony"
	default:
		return "android"
	}
}

func matchCityGroup(group string, cityCode int64) bool {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "", cityGroupAll:
		return true
	case cityGroupBeijing:
		return cityCode == model.LaunchShakeBeijingCityCode
	case cityGroupNonBeijing:
		return cityCode != model.LaunchShakeBeijingCityCode
	default:
		return false
	}
}

func matchVersionGroup(group string, class model.LaunchShakeVersionClass) bool {
	switch strings.ToLower(strings.TrimSpace(group)) {
	case "", versionGroupAll:
		return true
	case versionGroupOld:
		return class != model.LaunchShakeVersionClassDoublePairLatest
	case versionGroupLatest:
		return class == model.LaunchShakeVersionClassDoublePairLatest
	default:
		return false
	}
}
