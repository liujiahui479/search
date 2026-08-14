package adxctradjdb

type AdxCtrAdjustRule struct {
	ID                   int64
	RuleType             int64
	ContentPositionTypes []int64
	InSiteContentZoneIds []int64
	LeagueChannelIds     []int64
	AppPackages          []int64
	OsTypes              []int64
	CustomerTypes        []int64
	BrandIds             []string
	EffectCustomers      []*EffectCustomer
	SspMediaCustomers    []*SspMediaCustomer
	EffectiveStartDate   string
	EffectiveEndDate     string
	EffectiveStartTime   string
	EffectiveEndTime     string
	RegionProvinceIds    []int64
	RegionCityIds        []int64
	Probability          int64
	ParamsJson           string
	MaxAppVersion        string
}

const (
	RuleTypeCtrAdjust = int64(1)
	RuleTypeNewJump   = int64(2)
)

type EffectCustomer struct {
	ProductUUID  int64  `json:"customerId"`
	CustomerName string `json:"customerName"`
}

type SspMediaCustomer struct {
	SspCustomerID int64  `json:"sspCustomerId"`
	CustomerName  string `json:"customerName"`
}

type ShakeParams struct {
	Acceleration *float64 `json:"acceleration"`
	Slope        *float64 `json:"slope"`
	SlopeRoll    *float64 `json:"slope_roll"`
	SlopePitch   *float64 `json:"slope_pitch"`
	ShakeLimit   *int32   `json:"shake_limit"`

	SlopePair      *float64 `json:"slope_pair"`
	SlopeRollPair  *float64 `json:"slope_roll_pair"`
	SlopePitchPair *float64 `json:"slope_pitch_pair"`

	Tips *string `json:"tips"`

	Delay     *int64  `json:"delay"`
	Distance  *int64  `json:"distance"`
	Duration  *int64  `json:"duration"`
	File      *string `json:"file"`
	SwitchTag *int64  `json:"switch_tag"`
}
