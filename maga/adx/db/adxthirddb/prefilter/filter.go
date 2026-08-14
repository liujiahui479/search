package filter

import (
	"context"

	"git.in.zhihu.com/go/base/redis"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxtrafficcontroldb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/devicetargetingdb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/usercrowddb"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	BudgetFilterNoBudgetToday       = "budget_filter_no_today"
	BudgetFilterBudge               = "budget_filter"
	ClientVersionFilter             = "client_version_blank"
	ClientVersionFilterPlatform     = "client_version_platform"
	DeviceFilterBlank               = "device_filter_blank"
	DeviceFilterBlankAndroid        = "device_filter_blank_android"
	DeviceFilterBlankIOS            = "device_filter_blank_ios"
	DeviceFilterBlankPlatform       = "device_filter_blank_platform"
	DspFrequencyFilter              = "dsp_frequency_filter"
	DspQPSFilterBlank               = "dsp_qps_filter_blank"
	DspQPSFilter                    = "dsp_qps_filter"
	OrderQPSFilter                  = "order_qps_filter"
	TargetingFilterGeo              = "targeting_filter_geo"
	TargetingFilterBrand            = "targeting_filter_brand"
	TargetingFilterModel            = "targeting_filter_model"
	TargetingFilterNetwork          = "targeting_filter_network"
	TargetingFilterMemberID         = "targeting_filter_member_id"
	TrafficControlFilter            = "traffic_control_filter"
	CrowdFilter                     = "crowd_filter"
	SocializeFilter                 = "socialize_filter"
	TargetingFilterPackageInstalled = "targeting_filter_package_installed"
)

type PreRequestFilter func(context.Context, *model.FrameRequestContext, *model.FrameUser, *adxdsp.AdxDsp, *adxorder.AdxOrder) (filtered bool, reason string)

type ThirdPreRequestFilter struct {
	DataStatsRedis     redis.Client
	AdxClusterRedis    redis.Client
	DeviceTargetingKV  db.KV[devicetargetingdb.Key, int64]
	DmpUserCrowd       db.KV[usercrowddb.Key, bool]
	TrafficControl     *adxtrafficcontroldb.TrafficControl
	AdxPackageTargetKV db.KV[int64, []string]
}

func RegisterPreFilter(dataStatsRedis, adxClusterRedis redis.Client, deviceTargetingKV db.KV[devicetargetingdb.Key, int64], dmpUserCrowd db.KV[usercrowddb.Key, bool], trafficControl *adxtrafficcontroldb.TrafficControl, adxPackageTargetKV db.KV[int64, []string]) []PreRequestFilter {
	t := &ThirdPreRequestFilter{
		DataStatsRedis:     dataStatsRedis,
		AdxClusterRedis:    adxClusterRedis,
		DeviceTargetingKV:  deviceTargetingKV,
		DmpUserCrowd:       dmpUserCrowd,
		TrafficControl:     trafficControl,
		AdxPackageTargetKV: adxPackageTargetKV,
	}
	return []PreRequestFilter{
		t.DeviceFilter,
		t.TargetingFilter,
		t.ClientVersionFilter,
		t.SocializeFilter,
		t.BudgetFilter,
		t.DspQPSFilter,
		t.OrderQPSFilter,
		t.DspFrequencyFilter,
		t.TrafficFilter,
		t.UserCrowdFilter,
	}
}
