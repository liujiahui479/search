package model

const (
	MemberExcludeNone   = 0
	MemberExclude1Month = 1
	MemberExclude3Month = 2
	MemberExclude6Month = 3
)

const (
	OneMonthSeconds   = 86400 * 30
	ThreeMonthSeconds = 86400 * 30 * 3
	SixMonthSeconds   = 86400 * 30 * 6
)

const (
	RefreshTypeNone  = 0
	RefreshTypeTop1  = 1
	RefreshTypeTop3  = 2
	RefreshTypeTop10 = 3
)

const (
	BrushNumTop1  = 1
	BrushNumTop3  = 3
	BrushNumTop10 = 10
)

type FlowExclude struct {
	AdvertiserID int64 `db:"user_id"`
	FlowType     int64 `db:"flow_type"`
	UserType     int64 `db:"user_type"`
	RefreshType  int64 `db:"refresh_type"`
}

const (
	HighQualityFlowNone   = 0
	HighQualityFlowForbid = 1
)

const (
	BlackTypeAdvertiserID = 1
	BlackTypeMember       = 2
)

const (
	RTAInvalidRequestNotDeliver   = 0
	RTAInvalidRequestAllowDeliver = 1
)

type RiskControlType int64

const (
	RiskControlProductID RiskControlType = iota
	RiskControlAreaID
	RiskControlIndustry
	RiskControlZoneProductUID
	RiskControlZoneIndustry
	RiskControlZoneTemplate
	RiskControlZoneTarget
)
