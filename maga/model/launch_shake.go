package model

import (
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	LaunchShakePlatformIOS     int64 = 1
	LaunchShakePlatformAndroid int64 = 2
	LaunchShakePlatformHarmony int64 = 5

	LaunchShakeBeijingCityCode int64 = 110000
)

type LaunchShakeBizLine string

const (
	LaunchShakeBizLineBrand        LaunchShakeBizLine = "brand"
	LaunchShakeBizLineEffect       LaunchShakeBizLine = "effect"
	LaunchShakeBizLineProgrammatic LaunchShakeBizLine = "programmatic"
)

const LaunchShakeApolloKey = "launch_shake_config"

type LaunchShakeVersionClass string

const (
	LaunchShakeVersionClassSingle           LaunchShakeVersionClass = "single"
	LaunchShakeVersionClassDoubleSame       LaunchShakeVersionClass = "double_same"
	LaunchShakeVersionClassDoublePairOld    LaunchShakeVersionClass = "double_pair_old"
	LaunchShakeVersionClassDoublePairLatest LaunchShakeVersionClass = "double_pair_latest"
)

type LaunchShakeVersionKey struct {
	Platform int64
	Version  string
}

type LaunchShakeKey struct {
	Platform     int64
	CityCode     int64
	AppVersion   string
	VersionClass LaunchShakeVersionClass
	ShakeLevel   int64
	UsePersonal  bool

	IsShake bool

	ZoneID      int64
	ChannelID   int64
	AppType     int
	DeviceBrand string
	ProductUUID int64
	DspID       int64
	GloryAdID   int64
}

type LaunchShakeApolloConfig struct {
	MaxLevel       LaunchShakeApolloMaxLevel `json:"maxLevel"`
	UseRayPersonal bool                      `json:"useRayPersonal"`
	UseAdxPersonal bool                      `json:"useAdxPersonal"`
}

type LaunchShakeApolloMaxLevel struct {
	Android int64 `json:"android"`
	IOS     int64 `json:"ios"`
	Harmony int64 `json:"harmony"`
}

func (c LaunchShakeApolloConfig) MaxLevelForPlatform(platform int64) int64 {
	switch platform {
	case LaunchShakePlatformIOS:
		return c.MaxLevel.IOS
	case LaunchShakePlatformAndroid:
		return c.MaxLevel.Android
	case LaunchShakePlatformHarmony:
		return c.MaxLevel.Harmony
	default:
		return 0
	}
}

type LaunchShake struct {
	Type         *int32   `json:"type,omitempty"`
	Content      *string  `json:"content,omitempty"`
	Slope        *float64 `json:"slope,omitempty"`
	SlopeRoll    *float64 `json:"slope_roll,omitempty"`
	SlopePitch   *float64 `json:"slope_pitch,omitempty"`
	Acceleration *float64 `json:"acceleration,omitempty"`
	ShakeLimit   *int32   `json:"shake_limit,omitempty"`

	SlopePair      *float64 `json:"slope_pair,omitempty"`
	SlopeRollPair  *float64 `json:"slope_roll_pair,omitempty"`
	SlopePitchPair *float64 `json:"slope_pitch_pair,omitempty"`
}

func NewDefaultLaunchShake() LaunchShake {
	return LaunchShake{
		Slope:         typeconv.ToPointer[float64](2000),
		SlopePitch:    typeconv.ToPointer[float64](2000),
		SlopeRoll:     typeconv.ToPointer[float64](35),
		SlopeRollPair: typeconv.ToPointer[float64](35),
		Acceleration:  typeconv.ToPointer[float64](1.53),
	}
}
