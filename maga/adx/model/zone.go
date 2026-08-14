package model

import (
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"
)

func IsDreamZone(zoneID int64) bool {
	switch zoneID {
	case int64(adzone.AdZoneID_ADZONE_ZHIMENG_FEED), int64(adzone.AdZoneID_ADZONE_ZHIMENG_INSTALL), int64(adzone.AdZoneID_ADZONE_ZHIMENG_VIDEO):
		return true
	}
	return false
}

func IsQAZone(zoneID int64) bool {
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_MOBILE_ANSWER_RECOMMEND, adzone.AdZoneID_ADZONE_MOBILE_QA_HOTRECOMMEND, adzone.AdZoneID_ADZONE_WEB_OA_FEED, adzone.AdZoneID_ADZONE_APP_QUESTION_FEED:
		return true
	}
	return false
}

func IsLaunchZone(zoneID int64) bool {
	adZoneID := adzone.AdZoneID(zoneID)

	if adZoneID == adzone.AdZoneID_ADZONE_APP_LAUNCH || adZoneID == adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH {
		return true
	}

	return false
}

func IsLaunchPrefetch(zoneID int64, prefetch bool) bool {
	if !prefetch {
		return false
	}
	return IsLaunchZone(zoneID)
}

func IsLaunchRealtime(zoneID int64, prefetch bool) bool {
	if prefetch {
		return false
	}
	return IsLaunchZone(zoneID)
}

func IsNext(zoneID int64) bool {
	return zoneID == int64(adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ANSWER) ||
		zoneID == int64(adzone.AdZoneID_ADZONE_APP_SHORT_CONTAINER_ARTICLE)
}

func IsZplusPcZone(zoneID int64) bool {
	return zoneID == int64(adzone.AdZoneID_ADZONE_PC_ANSWER_FEED) ||
		zoneID == int64(adzone.AdZoneID_ADZONE_PC_ARTICLE_BOTTOM)
}

func IsNegFeedbackExpZones(zoneID int64) bool {
	switch adzone.AdZoneID(zoneID) {
	case adzone.AdZoneID_ADZONE_WEB_HOME_RECTANGLES, adzone.AdZoneID_ADZONE_WEB_HOME_FOLLOW_RECTANGLES, adzone.AdZoneID_ADZONE_WEB_RECTANGLES,
		adzone.AdZoneID_ADZONE_WEB_FOLLOW_RECTANGLES, adzone.AdZoneID_ADZONE_WEB_FEED:
		return true
	default:
		return false
	}
}
