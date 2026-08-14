package requestlog

import (
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const RequestLogFieldNum = 64

func IsAdBottomNewPath(zoneid int64, nativeSign string) bool {
	return IsAdBottomZone(zoneid) && nativeSign == "1"
}

func IsAdBottomZone(zoneid int64) bool {
	adBottomZone := map[int64]struct{}{
		modelZone.AdZoneAppAnswerNewBig: {},
		modelZone.AdZoneArticleBottom:   {},
	}

	_, ok := adBottomZone[zoneid]
	return ok
}

const (
	KeywordType     = 0
	IntentionKwType = 1
	RealtimeKwType  = 2
	STMessageType   = 3
	InterestType    = 4
	CrowdType       = 5
	NormalType      = 6
	NewInterestType = 7
)

type IntentionMessage struct {
	Type         int                          `json:"type"`
	Message      interface{}                  `json:"msg,omitempty"`
	CreativeType *plutusItem.RankCreativeInfo `json:"creative_type,omitempty"`
}

type Target struct {
	AgeScope    *int64 `json:"age_scope,omitempty"`
	DevicePrice *int64 `json:"device_price,omitempty"`
}

const (
	intentionType = "plutus-adserver-service.fill.intention.type.%d.count"
)
