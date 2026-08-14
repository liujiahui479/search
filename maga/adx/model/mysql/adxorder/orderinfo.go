package adxorder

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type Info struct {
	VersionIOS        string        `json:"ios_version"`
	VersionAndroid    string        `json:"android_version"`
	Discount          *float32      `json:"discount,omitempty"`
	DynamicLandingURL bool          `json:"dynamic_landing_url"`
	DetailBudget      *DetailBudget `json:"detail_budget"`
	ImagePos          *int64        `json:"image_pos,omitempty"`
	ImageMatch        *int64        `json:"image_match,omitempty"`
	UniqueView        bool          `json:"unique_view,omitempty"`
}

func (i *Info) EnableDynamicLandingURL() bool {
	if i == nil {
		return false
	}
	return i.DynamicLandingURL
}

func (i *Info) GetFilterVersions() (string, string) {
	if i == nil {
		return "", ""
	}
	return i.VersionIOS, i.VersionAndroid
}

func (i *Info) getDetailBudget(now time.Time) *int64 {
	if i == nil {
		return nil
	}
	return i.DetailBudget.getBudget(now)
}

func (i *Info) GetImageMatch() LaunchImageMatch {
	if i == nil || i.ImageMatch == nil {
		return LaunchImageMatchShort
	}
	switch typeconv.ToValue(i.ImageMatch) {
	case 1:
		return LaunchImageMatchWidth
	default:
		return LaunchImageMatchShort
	}
}

func (i *Info) getImagePos() *LaunchImagePos {
	if i == nil || i.ImagePos == nil {
		return nil
	}
	switch typeconv.ToValue(i.ImagePos) {
	case 1:
		return typeconv.ToPointer(LaunchImagePosAlignTop)
	case 2:
		return typeconv.ToPointer(LaunchImagePosAlignBottom)
	default:
		return typeconv.ToPointer(LaunchImagePosAlignMiddle)
	}
}
