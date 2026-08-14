package launch

import (
	"time"

	"git.in.zhihu.com/thrift-go/ad_ray_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/fill/launch/cvfilter"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

func (b *FillLaunch) judgeBuildDate(strategyType ad_ray_thrift.StrategyType, builtDate *ad_ray_thrift.BuiltDate) (isEffect bool) {
	if strategyType == ad_ray_thrift.StrategyType_Longer || builtDate == nil {
		return true
	}
	now := time.Now()
	tm := b.getUnixTimestampOf0(now)
	if tm >= builtDate.StartDate && tm <= builtDate.EndDate {
		for _, rTime := range builtDate.RangeTime {
			if nowInt := now.Unix(); nowInt >= tm+rTime.StartTime && nowInt <= tm+rTime.EndTime {
				return true
			}
		}
		return false
	}

	return false
}

func (b *FillLaunch) getUnixTimestampOf0(t time.Time) int64 {
	location := time.FixedZone("beijing", 8*60*60)
	now := t.In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	return today.Unix()
}

func (b *FillLaunch) judgeClientVersion(platform int64, version *string, compVersion *ad_ray_thrift.CompareVersion) (isEffect bool) {
	if compVersion == nil || version == nil {
		return true
	}
	isCompare := false
	switch compVersion.Platform {
	case ad_ray_thrift.Platform_ALL:
		isCompare = true
	case ad_ray_thrift.Platform_IOS:
		isCompare = platform == modelContext.PlatformTypeIOS
	case ad_ray_thrift.Platform_ANDROID:
		isCompare = platform == modelContext.PlatformTypeAndroid
	}

	if !isCompare {
		return false
	}

	var function cvfilter.CVFilterFunc
	switch compVersion.Symbol {
	case ad_ray_thrift.Symbol_Equal:
		function = cvfilter.CVEqualFilter(compVersion.ClientVersion)
	case ad_ray_thrift.Symbol_Greater:
		function = cvfilter.CVGreatThanFilter(compVersion.ClientVersion)
	case ad_ray_thrift.Symbol_GreaterOrEqual:
		function = cvfilter.CVGreatEqualFilter(compVersion.ClientVersion)
	case ad_ray_thrift.Symbol_Less:
		function = cvfilter.CVLessThanFilter(compVersion.ClientVersion)
	case ad_ray_thrift.Symbol_LessOrEqual:
		function = cvfilter.CVLessEqualFilter(compVersion.ClientVersion)
	}

	if function != nil {
		return function(version)
	}
	return false
}

func (b *FillLaunch) judgeURLType(innerDomain bool, urlType ad_ray_thrift.UrlType) (isEffect bool) {
	switch urlType {
	case ad_ray_thrift.UrlType_ALL:
		return true
	case ad_ray_thrift.UrlType_InnerChain:
		return innerDomain
	case ad_ray_thrift.UrlType_OuterChain:
		return !innerDomain
	}
	return false
}

func (b *FillLaunch) judgeBuiltIP(userIP string, requiredIps map[string]struct{}) (isEffect bool) {
	if _, ok := requiredIps[userIP]; ok {
		return true
	}
	return false
}

func (b *FillLaunch) judgeBlackCity(cityCode int64, blacklistCitys map[int64]struct{}) (isEffect bool) {
	if _, ok := blacklistCitys[cityCode]; ok {
		return false
	}
	return true
}
