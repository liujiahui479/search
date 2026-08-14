package response

import (
	"testing"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
)

func TestApplyLaunchSwipeParams(t *testing.T) {
	asset := &ad_v2.Asset{
		ClickButtonStyles:  []string{"reverse_click"},
		LaunchHotZoneStyle: typeconv.ToPointer(int32(1)),
		BigButtonStyle:     typeconv.ToPointer(int64(1)),
		UIClickButton:      &ad_v2.UIClickButton{Height: typeconv.ToPointer(int64(82))},
		Buttons:            []*ad_v2.ButtonInfo{{BigButtonStyle: typeconv.ToPointer(int64(1))}},
	}
	itemContext := &plutusItem.Item{
		DynamicEffect: modelContext.DynamicEffectSwipe,
		CreativeInfo: &creativedb.AdCreativeInfo{
			NewAssetStruct: &ad_v2.Asset{
				SwipeDistance:     typeconv.ToPointer(int32(50)),
				ClickButtonStyles: []string{"swipe_up"},
				SwipeAnimation:    typeconv.ToPointer("arrow_light"),
				LaunchHotZoneText: typeconv.ToPointer("滑动至详情页或第三方应用"),
			},
		},
	}

	applyLaunchSwipeParams(asset, itemContext)

	if asset.GetSwipeDistance() != 50 {
		t.Fatalf("SwipeDistance = %v, want 50", asset.GetSwipeDistance())
	}
	if len(asset.ClickButtonStyles) != 1 || asset.ClickButtonStyles[0] != "swipe_up" {
		t.Fatalf("ClickButtonStyles = %#v, want [swipe_up]", asset.ClickButtonStyles)
	}
	if asset.GetSwipeAnimation() != "arrow_light" {
		t.Fatalf("SwipeAnimation = %v, want arrow_light", asset.GetSwipeAnimation())
	}
	if asset.GetLaunchHotZoneText() != "滑动至详情页或第三方应用" {
		t.Fatalf("LaunchHotZoneText = %v, want 滑动至详情页或第三方应用", asset.GetLaunchHotZoneText())
	}
	if asset.BigButtonStyle != nil {
		t.Fatalf("BigButtonStyle = %v, want nil", asset.GetBigButtonStyle())
	}
	if asset.UIClickButton != nil {
		t.Fatal("UIClickButton is not nil")
	}
	if asset.Buttons != nil {
		t.Fatalf("Buttons = %#v, want nil", asset.Buttons)
	}
	if asset.LaunchHotZoneStyle != nil {
		t.Fatalf("LaunchHotZoneStyle = %v, want nil", asset.GetLaunchHotZoneStyle())
	}
}

func TestApplyLaunchSwipeParamsSkipNonSwipe(t *testing.T) {
	asset := &ad_v2.Asset{
		ClickButtonStyles: []string{"reverse_click"},
	}
	itemContext := &plutusItem.Item{
		DynamicEffect: modelContext.DynamicEffectFlip,
		CreativeInfo: &creativedb.AdCreativeInfo{
			NewAssetStruct: &ad_v2.Asset{
				SwipeDistance:     typeconv.ToPointer(int32(50)),
				ClickButtonStyles: []string{"swipe_up"},
			},
		},
	}

	applyLaunchSwipeParams(asset, itemContext)

	if asset.SwipeDistance != nil {
		t.Fatalf("SwipeDistance = %v, want nil", asset.GetSwipeDistance())
	}
	if len(asset.ClickButtonStyles) != 1 || asset.ClickButtonStyles[0] != "reverse_click" {
		t.Fatalf("ClickButtonStyles = %#v, want [reverse_click]", asset.ClickButtonStyles)
	}
}
