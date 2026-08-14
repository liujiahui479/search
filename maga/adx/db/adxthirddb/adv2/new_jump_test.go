package adv2

import (
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/apache/thrift/lib/go/thrift"
	"github.com/stretchr/testify/assert"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
)

func TestFillPackageNameFromDeepLink(t *testing.T) {
	deepLinkMap := map[string]string{
		"eleme":           "me.ele",
		"apps.example.cn": "com.example.app",
	}
	adV2 := &AdV2{DeepLinkSchemePackageMap: &deepLinkMap}

	t.Run("fills android package name from scheme", func(t *testing.T) {
		asset := &ad_v2.Asset{DeepURL: thrift.StringPtr("eleme://home")}

		adV2.fillPackageNameFromDeepLink(asset, modelContext.PlatformTypeAndroid)

		assert.Equal(t, "me.ele", asset.GetPackageName())
	})

	t.Run("does not override existing package name", func(t *testing.T) {
		asset := &ad_v2.Asset{
			DeepURL:     thrift.StringPtr("eleme://home"),
			PackageName: thrift.StringPtr("com.origin.app"),
		}

		adV2.fillPackageNameFromDeepLink(asset, modelContext.PlatformTypeAndroid)

		assert.Equal(t, "com.origin.app", asset.GetPackageName())
	})

	t.Run("skips non android platform", func(t *testing.T) {
		asset := &ad_v2.Asset{DeepURL: thrift.StringPtr("eleme://home")}

		adV2.fillPackageNameFromDeepLink(asset, modelContext.PlatformTypeIOS)

		assert.Equal(t, "", asset.GetPackageName())
	})

	t.Run("fills android package name from https host", func(t *testing.T) {
		asset := &ad_v2.Asset{DeepURL: thrift.StringPtr("https://apps.example.cn/path")}

		adV2.fillPackageNameFromDeepLink(asset, modelContext.PlatformTypeAndroid)

		assert.Equal(t, "com.example.app", asset.GetPackageName())
	})
}

func TestFillIsNewJumpKeepsBrandEnabled(t *testing.T) {
	gloryAdID := int64(123)
	cases := []struct {
		name      string
		thirdInfo *third.ThirdInfo
	}{
		{
			name: "brand pdb",
			thirdInfo: &third.ThirdInfo{
				PDBThird: &item.PDBThird{},
			},
		},
		{
			name: "brand system",
			thirdInfo: &third.ThirdInfo{
				AdxDsp: &adxdsp.AdxDsp{System: adxdsp.SystemGlory},
			},
		},
		{
			name: "brand pd order",
			thirdInfo: &third.ThirdInfo{
				AdxOrder: &adxorder.AdxOrder{Extension: &adxorder.Extension{ADID: &gloryAdID}},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			asset := &ad_v2.Asset{}
			(&AdV2{}).fillIsNewJump(asset, newJumpRequestCtx(modelContext.PlatformTypeAndroid), nil, tc.thirdInfo)
			if asset.IsNewJump == nil || !*asset.IsNewJump {
				t.Fatal("brand ad should keep is_new_jump enabled")
			}
		})
	}
}

func TestFillIsNewJumpSkipsNonAndroidBrand(t *testing.T) {
	asset := &ad_v2.Asset{}

	(&AdV2{}).fillIsNewJump(asset, newJumpRequestCtx(modelContext.PlatformTypeIOS), nil, &third.ThirdInfo{
		AdxDsp: &adxdsp.AdxDsp{System: adxdsp.SystemGlory},
	})

	if asset.IsNewJump != nil {
		t.Fatal("non-android brand ad should not enable is_new_jump")
	}
}

func TestFillIsNewJumpWithoutRuleDoesNotEnableNonBrand(t *testing.T) {
	asset := &ad_v2.Asset{}
	(&AdV2{}).fillIsNewJump(asset, newJumpRequestCtx(modelContext.PlatformTypeAndroid), nil, &third.ThirdInfo{
		AdxDsp: &adxdsp.AdxDsp{System: adxdsp.SystemSDK},
	})
	if asset.IsNewJump != nil {
		t.Fatal("non-brand ad without rule should not enable is_new_jump")
	}
}

func newJumpRequestCtx(platform int64) *model.FrameRequestContext {
	requestCtx := &model.FrameRequestContext{}
	requestCtx.SetBizContext(&modelContext.Context{PlatformType: platform})
	return requestCtx
}
