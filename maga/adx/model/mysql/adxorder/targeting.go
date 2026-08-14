package adxorder

import "slices"

type Targeting struct {
	Geo         []int64  `json:"geo"`
	Platform    []int64  `json:"os"`
	Brand       []string `json:"brand"`
	DeviceModel []int64  `json:"device_model"`
	DeviceBrand []int64  `json:"device_brand"`
	NetworkType []int64  `json:"network_type"`
	MemberID    []int64  `json:"member_id"`
}

func (t *Targeting) InGeo(provinceID, cityID int64) bool {
	if t == nil || len(t.Geo) == 0 {
		return true
	}
	return slices.Contains(t.Geo, provinceID) || slices.Contains(t.Geo, cityID)
}

func (t *Targeting) InPlatform(platform int64) bool {
	if t == nil || len(t.Platform) == 0 {
		return true
	}
	return slices.Contains(t.Platform, platform)
}

func (t *Targeting) InBrand(brand string) bool {
	if t == nil || len(t.Brand) == 0 {
		return true
	}
	return slices.Contains(t.Brand, brand)
}

func (t *Targeting) InNetwork(networkType int64) bool {
	if t == nil || len(t.NetworkType) == 0 {
		return true
	}
	return slices.Contains(t.NetworkType, networkType)
}

func (t *Targeting) InMemberID(memberID int64) bool {
	if t == nil || len(t.MemberID) == 0 {
		return true
	}
	return slices.Contains(t.MemberID, memberID)
}
