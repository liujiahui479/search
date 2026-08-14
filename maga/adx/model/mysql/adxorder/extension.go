package adxorder

import (
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type Extension struct {
	ADID                   *int64                        `json:"ad_id"`
	CampaignID             *int64                        `json:"campaign_id"`
	AdvertiserID           *int64                        `json:"ad_user_id"`
	CreativeID             *int64                        `json:"creative_id"`
	ThirdDealID            *string                       `json:"third_deal_id"`
	TemplateName           *string                       `json:"template_name"`
	Style                  *string                       `json:"style"`
	NewStyle               *assigner_engine_thrift.Style `json:"new_style"`
	MaskSwitch             *string                       `json:"mask_switch"`
	IntelSplice            *bool                         `json:"intel_splice"`
	LaunchHotZoneText      *string                       `json:"launch_hot_zone_text"`
	LaunchHotZoneAnimation *string                       `json:"launch_hot_zone_animation"`
	ClickButtonStyles      []string                      `json:"click_button_styles"`
	SwipeDistance          *int32                        `json:"swipe_distance"`
	SwipeAnimation         *string                       `json:"swipe_animation"`
	Buttons                []*ad_v2.ButtonInfo           `json:"buttons"`
	DropMaterial           *ad_v2.DropMaterial           `json:"drop_material"`
	DynamicEffect          *int32                        `json:"dynamic_effect"`
	CreativeAssetReverse   *ad_v2.FlipInfo               `json:"creative_asset_reverse"`
	DynamicEffectConfig    *ad_v2.PlatformDynamicEffect  `json:"dynamic_effect_config"`
	RealtimeLanding        *bool                         `json:"realtime_landing"`
	AnimateStyleConfig     *ad_v2.AnimateStyleConfig     `json:"animate_style_config"`
	AnimateStyleConfig2    *ad_v2.AnimateStyleConfig     `json:"animate_style_config2"`
	CloseLogo              *bool                         `json:"close_logo"`
	DoubleJump             *int32                        `json:"double_jump"`
	InterceptCall          *int32                        `json:"intercept_call"`
	GroundControl          *ad_v2.GroundControl          `json:"ground_control"`
	BigButtonStyle         *int64                        `json:"big_button_style"`
	TargetApps             []string                      `json:"target_apps,omitempty"`
}

func (e *Extension) GetExtensionIntelSplice() *bool {
	if e == nil {
		return nil
	}
	return e.IntelSplice
}

func (e *Extension) GetCreativeID() int64 {
	if e == nil || e.CreativeID == nil {
		return 0
	}
	return typeconv.ToValue(e.CreativeID)
}
func (e *Extension) GetExtensionThirdDealID() string {
	if e == nil || e.ThirdDealID == nil {
		return ""
	}
	return typeconv.ToValue(e.ThirdDealID)
}

func (e *Extension) GetExtensionTemplateName() string {
	if e == nil || e.TemplateName == nil {
		return ""
	}
	return typeconv.ToValue(e.TemplateName)
}

func (e *Extension) GetExtensionAdID() int64 {
	if e == nil || e.ADID == nil {
		return 0
	}
	return typeconv.ToValue(e.ADID)
}

func (e *Extension) GetExtensionCampaignID() int64 {
	if e == nil || e.CampaignID == nil {
		return 0
	}
	return typeconv.ToValue(e.CampaignID)
}

func (e *Extension) GetExtensionAdvertiserID() int64 {
	if e == nil || e.AdvertiserID == nil {
		return 0
	}
	return typeconv.ToValue(e.AdvertiserID)
}

func (e *Extension) GetExtensionMaskSwitch() *string {
	if e == nil {
		return nil
	}
	return e.MaskSwitch
}

func (e *Extension) GetExtensionNewStyle(location string) *string {
	if location == "" || e == nil || e.NewStyle == nil {
		return nil
	}
	if location == assigner_thrift.FEED_RECOMMED {
		return e.NewStyle.Recommend
	}
	if location == assigner_thrift.FEED_FOLLOW {
		return e.NewStyle.Follow
	}
	return typeconv.ToPointer(e.NewStyle.DefaultValue)
}

func (e *Extension) GetExtensionBigButtonStyle() int64 {
	if e == nil || e.BigButtonStyle == nil {
		return 0
	}
	return typeconv.ToValue(e.BigButtonStyle)
}
