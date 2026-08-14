package adv2

import (
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/apache/thrift/lib/go/thrift"
	"github.com/stretchr/testify/assert"
)

func TestSetPDBAssetQuickBackJump(t *testing.T) {
	tests := []struct {
		name      string
		asset     *ad_v2.Asset
		pdbThird  *item.PDBThird
		quickBack *bool
	}{
		{
			name: "enabled without final double jump",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			pdbThird:  &item.PDBThird{QuickBackJump: thrift.BoolPtr(true)},
			quickBack: thrift.BoolPtr(true),
		},
		{
			name: "skip when final double jump works",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			pdbThird: &item.PDBThird{DoubleJump: thrift.Int32Ptr(Open), QuickBackJump: thrift.BoolPtr(true)},
		},
		{
			name: "skip without landing url",
			asset: &ad_v2.Asset{
				DeepURL: thrift.StringPtr("zhihu://x"),
			},
			pdbThird: &item.PDBThird{QuickBackJump: thrift.BoolPtr(true)},
		},
		{
			name: "skip without deep url",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
			},
			pdbThird: &item.PDBThird{QuickBackJump: thrift.BoolPtr(true)},
		},
		{
			name: "skip when disabled",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			pdbThird:  &item.PDBThird{QuickBackJump: thrift.BoolPtr(false)},
			quickBack: thrift.BoolPtr(false),
		},
		{
			name: "skip without pdb candidate",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			pdbThird: &item.PDBThird{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adV2Creative := &ad_v2.Creative{Asset: tt.asset}
			(&AdV2{}).setPDBAsset(tt.asset, adV2Creative, tt.pdbThird, 0, 0)

			if tt.quickBack != nil {
				assert.NotNil(t, tt.asset.QuickBackJump)
				assert.Equal(t, *tt.quickBack, tt.asset.GetQuickBackJump())
				return
			}
			assert.Nil(t, tt.asset.QuickBackJump)
		})
	}
}

func TestSetDefaultAssetPDQuickBackJump(t *testing.T) {
	tests := []struct {
		name      string
		asset     *ad_v2.Asset
		order     *adxorder.AdxOrder
		dspID     int64
		quickBack *bool
	}{
		{
			name: "brand pd enabled without final double jump",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			order: &adxorder.AdxOrder{
				Type:      string(adxorder.SaleTypePD),
				Extension: &adxorder.Extension{},
			},
			dspID:     100,
			quickBack: thrift.BoolPtr(true),
		},
		{
			name: "skip when brand pd final double jump works",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			order: &adxorder.AdxOrder{
				Type: string(adxorder.SaleTypePD),
				Extension: &adxorder.Extension{
					DoubleJump: thrift.Int32Ptr(Open),
				},
			},
			dspID: 100,
		},
		{
			name: "skip brand pd not in dsp whitelist",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			order: &adxorder.AdxOrder{
				Type:      string(adxorder.SaleTypePD),
				Extension: &adxorder.Extension{},
			},
			dspID: 200,
		},
		{
			name: "skip rtb",
			asset: &ad_v2.Asset{
				LandingURL: "https://example.com",
				DeepURL:    thrift.StringPtr("zhihu://x"),
			},
			order: &adxorder.AdxOrder{
				Type:      string(adxorder.SaleTypeRTB),
				Extension: &adxorder.Extension{},
			},
			dspID: 100,
		},
		{
			name: "skip without landing url",
			asset: &ad_v2.Asset{
				DeepURL: thrift.StringPtr("zhihu://x"),
			},
			order: &adxorder.AdxOrder{
				Type:      string(adxorder.SaleTypePD),
				Extension: &adxorder.Extension{},
			},
			dspID: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adV2Creative := &ad_v2.Creative{Asset: tt.asset}
			whiteList := []int64{100}
			(&AdV2{QuickBackJumpPDDspWhiteList: &whiteList}).setDefaultAsset(tt.asset, adV2Creative, tt.order, 0, "", 0, tt.dspID, adxdsp.SystemGlory)

			if tt.quickBack != nil {
				assert.NotNil(t, tt.asset.QuickBackJump)
				assert.Equal(t, *tt.quickBack, tt.asset.GetQuickBackJump())
				return
			}
			assert.Nil(t, tt.asset.QuickBackJump)
		})
	}
}
