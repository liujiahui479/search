package adxdsp

import "git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

type Info struct {
	HTTPTimeout         int64   `json:"http_timeout"`
	CreativeAuditSwitch bool    `json:"creative_audit_switch"`
	ZhihuDSPFlag        bool    `json:"zhihu_dsp_flag"`
	AdvertisingFlag     bool    `json:"advertising_flag"`
	Version             *string `json:"version"`
	BrandName           *string `json:"brand_name"`
	BrandLogo           *string `json:"brand_logo"`
	LaunchSwitch        *bool   `json:"launch_switch"`
	ThirdID             *string `json:"third_id"`
	SoftDecoding        *bool   `json:"soft_decoding"`
	EnableCache         *bool   `json:"enable_cache"`
	EnableCachePreview  *bool   `json:"enable_cache_preview"`
	DisableMachineAudit *bool   `json:"disable_machine_audit"`
}

func (i *Info) GetAdvertisingFlag() bool {
	if i == nil {
		return false
	}
	return i.AdvertisingFlag
}

func (i *Info) GetSoftDecoding() *bool {
	if i == nil {
		return nil
	}
	return i.SoftDecoding
}

func (i *Info) DspTimeout() int64 {
	if i == nil {
		return 0
	}
	return i.HTTPTimeout
}

func (i *Info) IsZhihuDSPFlag() bool {
	if i == nil {
		return false
	}
	return i.ZhihuDSPFlag
}

func (i *Info) brandName() *string {
	if i == nil {
		return nil
	}
	return i.BrandName
}

func (i *Info) brandLogo() *string {
	if i == nil {
		return nil
	}
	return i.BrandLogo
}

func (i *Info) disableMachineAudit() bool {
	if i == nil || i.DisableMachineAudit == nil {
		return false
	}
	return typeconv.ToValue(i.DisableMachineAudit)
}
