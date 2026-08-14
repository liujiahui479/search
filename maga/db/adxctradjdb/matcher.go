package adxctradjdb

import (
	"context"
	"encoding/json"
	"math/rand"
	"slices"
	"strings"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	contentPositionTypeInSite = int64(1)
	contentPositionTypeLeague = int64(2)

	appPackageMain = int64(1)
	appPackageLite = int64(2)

	platformTypeAndroid = int64(2)
)

var brandSubGroups = map[string][]string{
	"xiaomi": {"redmi"},
	"oppo":   {"realme", "oneplus"},
	"vivo":   {"iqoo"},
}

type MatchContext struct {
	ZoneID      int64
	ChannelID   int64
	Platform    int64
	AppType     int
	CityCode    int64
	DeviceBrand string
	ProductUUID int64
	DspID       int64
	AppVersion  string
	Now         time.Time
}

func (m *MysqlKV) Get(_ context.Context, key model.LaunchShakeKey) (model.LaunchShake, error) {
	if key.VersionClass != model.LaunchShakeVersionClassDoublePairOld &&
		key.VersionClass != model.LaunchShakeVersionClassDoubleSame {
		return model.LaunchShake{}, db.ErrNotFound
	}
	shake := buildLaunchShake(m.match(matchContextFromLaunchKey(key), RuleTypeCtrAdjust))
	if shake == nil {
		return model.LaunchShake{}, db.ErrNotFound
	}
	return *shake, nil
}

func (m *MysqlKV) Set(context.Context, model.LaunchShakeKey, model.LaunchShake) error {
	return nil
}

func (m *MysqlKV) Del(context.Context, model.LaunchShakeKey) error {
	return nil
}

func (m *MysqlKV) MatchNewJump(ctx MatchContext) bool {
	if ctx.Platform != platformTypeAndroid {
		return false
	}
	return m.match(ctx, RuleTypeNewJump) != nil
}

func matchContextFromLaunchKey(key model.LaunchShakeKey) MatchContext {
	return MatchContext{
		ZoneID:      key.ZoneID,
		ChannelID:   key.ChannelID,
		Platform:    key.Platform,
		AppType:     key.AppType,
		CityCode:    key.CityCode,
		DeviceBrand: key.DeviceBrand,
		ProductUUID: key.ProductUUID,
		DspID:       key.DspID,
		AppVersion:  key.AppVersion,
		Now:         time.Now(),
	}
}

func (m *MysqlKV) match(ctx MatchContext, ruleType int64) *AdxCtrAdjustRule {
	if m == nil {
		return nil
	}
	for _, rule := range m.GetAll() {
		if normalizeRuleType(rule.RuleType) == ruleType && matchRule(rule, ctx) {
			return rule
		}
	}
	return nil
}

func normalizeRuleType(ruleType int64) int64 {
	if ruleType == 0 {
		return RuleTypeCtrAdjust
	}
	return ruleType
}

func matchRule(rule *AdxCtrAdjustRule, ctx MatchContext) bool {
	provinceCode := deriveProvinceCode(ctx)

	if len(rule.ContentPositionTypes) > 0 {
		posType := contentPositionTypeInSite
		if ctx.ChannelID > 0 {
			posType = contentPositionTypeLeague
		}
		if !slices.Contains(rule.ContentPositionTypes, posType) {
			return false
		}
	}

	if len(rule.LeagueChannelIds) > 0 && !slices.Contains(rule.LeagueChannelIds, ctx.ChannelID) {
		return false
	}

	if len(rule.InSiteContentZoneIds) > 0 && !slices.Contains(rule.InSiteContentZoneIds, ctx.ZoneID) {
		return false
	}

	if len(rule.AppPackages) > 0 {
		appPkg := appPackageMain
		if ctx.AppType == 1 {
			appPkg = appPackageLite
		}
		if !slices.Contains(rule.AppPackages, appPkg) {
			return false
		}
	}

	if len(rule.OsTypes) > 0 && !slices.Contains(rule.OsTypes, ctx.Platform) {
		return false
	}

	if len(rule.BrandIds) > 0 {
		if ctx.DeviceBrand == "" || !matchBrand(ctx.DeviceBrand, rule.BrandIds) {
			return false
		}
	}

	if len(rule.EffectCustomers) > 0 || len(rule.SspMediaCustomers) > 0 {
		hitEffect := false
		for _, c := range rule.EffectCustomers {
			if c.ProductUUID == ctx.ProductUUID {
				hitEffect = true
				break
			}
		}
		hitSsp := false
		for _, c := range rule.SspMediaCustomers {
			if c.SspCustomerID == ctx.DspID {
				hitSsp = true
				break
			}
		}
		if !hitEffect && !hitSsp {
			return false
		}
	}

	if !matchDateTime(rule, ctx.Now) {
		return false
	}

	if len(rule.RegionProvinceIds) > 0 && !slices.Contains(rule.RegionProvinceIds, provinceCode) {
		return false
	}

	if len(rule.RegionCityIds) > 0 && !slices.Contains(rule.RegionCityIds, ctx.CityCode) {
		return false
	}

	if rule.MaxAppVersion != "" {
		if ctx.AppVersion == "" || !version.Compare(rule.MaxAppVersion, ctx.AppVersion) {
			return false
		}
	}

	if rule.Probability > 0 && rule.Probability < 100 {
		if rand.Intn(100) >= int(rule.Probability) {
			return false
		}
	}

	return true
}

func deriveProvinceCode(ctx MatchContext) int64 {
	if ctx.CityCode <= 0 {
		return 0
	}
	return ctx.CityCode / 10000 * 10000
}

var matchDateTimeCST = time.FixedZone("UTC+8", 8*60*60)

func matchDateTime(rule *AdxCtrAdjustRule, now time.Time) bool {
	now = now.In(matchDateTimeCST)
	dateStr := now.Format("2006-01-02")
	timeStr := now.Format("15:04")

	startTime := rule.EffectiveStartTime
	endTime := rule.EffectiveEndTime

	if startTime != "" && endTime != "" && startTime > endTime {
		if timeStr > endTime && timeStr < startTime {
			return false
		}
		effectiveDate := dateStr
		if timeStr <= endTime {
			effectiveDate = now.AddDate(0, 0, -1).Format("2006-01-02")
		}
		if rule.EffectiveStartDate != "" && effectiveDate < rule.EffectiveStartDate {
			return false
		}
		if rule.EffectiveEndDate != "" && effectiveDate > rule.EffectiveEndDate {
			return false
		}
		return true
	}

	if rule.EffectiveStartDate != "" && dateStr < rule.EffectiveStartDate {
		return false
	}
	if rule.EffectiveEndDate != "" && dateStr > rule.EffectiveEndDate {
		return false
	}
	if startTime != "" && timeStr < startTime {
		return false
	}
	if endTime != "" && timeStr > endTime {
		return false
	}
	return true
}

func matchBrand(deviceBrand string, ruleBrands []string) bool {
	deviceBrandLower := strings.ToLower(deviceBrand)
	for _, b := range ruleBrands {
		bLower := strings.ToLower(b)
		if deviceBrandLower == bLower {
			return true
		}
		if subs, ok := brandSubGroups[bLower]; ok {
			for _, sub := range subs {
				if deviceBrandLower == sub {
					return true
				}
			}
		}
	}
	return false
}

func buildLaunchShake(rule *AdxCtrAdjustRule) *model.LaunchShake {
	if rule == nil || rule.ParamsJson == "" {
		return nil
	}
	var p ShakeParams
	if err := json.Unmarshal([]byte(rule.ParamsJson), &p); err != nil {
		return nil
	}
	shake := &model.LaunchShake{
		Type: typeconv.ToPointer(int32(1)),
	}
	if p.Tips != nil {
		shake.Content = p.Tips
	}
	if p.Acceleration != nil {
		shake.Acceleration = p.Acceleration
	}
	if p.Slope != nil {
		shake.Slope = p.Slope
	}
	if p.SlopeRoll != nil {
		shake.SlopeRoll = p.SlopeRoll
	}
	if p.SlopePitch != nil {
		shake.SlopePitch = p.SlopePitch
	}
	if p.ShakeLimit != nil {
		shake.ShakeLimit = p.ShakeLimit
	}
	if p.SlopePair != nil {
		shake.SlopePair = p.SlopePair
	}
	if p.SlopeRollPair != nil {
		shake.SlopeRollPair = p.SlopeRollPair
	}
	if p.SlopePitchPair != nil {
		shake.SlopePitchPair = p.SlopePitchPair
	}
	return shake
}
