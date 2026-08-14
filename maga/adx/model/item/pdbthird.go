package item

import (
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
)

type PDBThird struct {
	PlatformID             int64
	ConcurrenceThird       bool
	AdID                   int64
	CampaignID             int64
	Category               int64
	AdUserID               int64
	HTTPStatus             int64
	Status                 int64
	DealID                 *string
	ZhDealID               int64
	TemplateName           *string
	Style                  *string
	NewStyle               *assigner_engine_thrift.Style
	StartTime              int64
	EndTime                int64
	IntelSplice            *bool
	MaskSwitch             *string
	LaunchHotZoneText      *string
	LaunchHotZoneAnimation *string
	Shake                  *ad_v2.Shake
	ClickButtonStyles      []string
	SwipeDistance          int32
	SwipeAnimation         string
	Buttons                []*ad_v2.ButtonInfo
	UISkipButton           *ad_v2.UISkipButton
	UIClickButton          *ad_v2.UIClickButton
	UIAdTag                *ad_v2.UIAdTag
	DropMaterial           *ad_v2.DropMaterial
	DynamicEffect          int32
	RealtimeLanding        *bool
	AnimateStyleConfig     *ad_v2.AnimateStyleConfig
	Weight                 int64
	CloseLogo              *bool
	CostType               int64
	BrandID                int64
	DoubleJump             *int32
	InterceptCall          *int32
	QuickBackJump          *bool
	LaunchHotZoneStyle     *int32
	GroundControl          *ad_v2.GroundControl
	FlowStrategy           *int32
	DarkZone               int32
}

func (p *PDBThird) GetFlowStrategy() int32 {
	if p == nil || p.FlowStrategy == nil {
		return 0
	}
	return *p.FlowStrategy
}
