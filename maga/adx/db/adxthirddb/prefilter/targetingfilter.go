package filter

import (
	"context"
	"slices"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/devicetargetingdb"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

const (
	deviceModelKey = "device_model"
	deviceBrandKey = "device_brand"
)

func (t *ThirdPreRequestFilter) TargetingFilter(ctx context.Context, requestContext *model.FrameRequestContext, user *model.FrameUser, adxDsp *adxdsp.AdxDsp, adxOrder *adxorder.AdxOrder) (filtered bool, reason string) {

	if !t.appInstallFilter(ctx, user, adxDsp) {
		return true, TargetingFilterPackageInstalled
	}
	targeting := adxOrder.Targeting
	if targeting == nil {
		return
	}
	modelCtx := requestContext.GetBizContext()
	adxCtx := adxContext.AdxContext(modelCtx.Pandora)
	deviceInfo := user.GetBizUser().DeviceInfo
	if len(targeting.DeviceModel) > 0 && !t.deviceModelFilter(ctx, deviceInfo.Model, targeting.DeviceModel) {
		return true, TargetingFilterModel
	}
	if len(targeting.DeviceBrand) > 0 && !t.deviceBrandFilter(ctx, deviceInfo.Brand, targeting.DeviceBrand) {
		return true, TargetingFilterBrand
	}
	if !targeting.InGeo(modelCtx.CityCode, adxCtx.ProvinceCode) {
		return true, TargetingFilterGeo
	}
	if !targeting.InNetwork(deviceInfo.Network) {
		return true, TargetingFilterNetwork
	}
	if !targeting.InMemberID(user.MemberId()) {
		return true, TargetingFilterMemberID
	}
	return
}

func (t *ThirdPreRequestFilter) deviceBrandFilter(ctx context.Context, brand string, brands []int64) bool {
	if brand == "" {
		return true
	}
	key := devicetargetingdb.Key{
		Key:   deviceBrandKey,
		Value: brand,
	}
	val, _ := t.DeviceTargetingKV.Get(ctx, key)
	if val == 0 {
		return true
	}
	return slices.Contains(brands, val)
}

func (t *ThirdPreRequestFilter) deviceModelFilter(ctx context.Context, md string, models []int64) bool {
	if md == "" {
		return true
	}
	key := devicetargetingdb.Key{
		Key:   deviceModelKey,
		Value: md,
	}
	val, _ := t.DeviceTargetingKV.Get(ctx, key)
	if val == 0 {
		return true
	}
	return slices.Contains(models, val)
}

func (t *ThirdPreRequestFilter) appInstallFilter(ctx context.Context, user *model.FrameUser, adxDsp *adxdsp.AdxDsp) bool {
	packageNames, _ := t.AdxPackageTargetKV.Get(ctx, adxDsp.ID)
	if len(packageNames) == 0 {
		return true
	}

	installedAPPList := user.GetBizUser().InstalledAPPList
	if len(installedAPPList) == 0 {
		return false
	}

	for _, packageName := range packageNames {
		if slices.ContainsFunc(installedAPPList, func(installed string) bool {
			return strings.EqualFold(installed, packageName)
		}) {
			return true
		}
	}
	return false
}
