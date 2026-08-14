package context

import (
	"sync"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	adxModel "git.in.zhihu.com/ad-engine/tower/maga/adx/model"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/launch"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/zhihuadzone"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/third"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Context struct {
	ZhihuDealID            int64
	TurnID                 *int64
	SubjectID              *string
	IsAsync                bool
	SkuID                  *int64
	ZVideoID               *int64
	LogRequest             *bool
	PreviewCreativeKey     string
	MockPreviewCreativeKey string
	PreviewDate            string
	PageOffset             int64
	PageLimit              int64
	ZMSessionID            *string
	IsRecommend            *string
	MediaType              []int64
	Extension              string
	NonFullSize            *string
	StartIndex             int64
	LaunchCostType         *int64
	LaunchScheduleID       *int64
	VideoNum               *int64
	AdSize                 *string
	AdIDs                  []int64
	FlowType               string
	AdPreview              string
	ProvinceCode           int64
	IsPreview              bool
	IsTestUser             bool
	IsAdQuantity           bool
	PreFilterReason        string
	IsBiddingZone          bool
	LaunchSetting          *launch.LaunchSetting
	SafeDeliverInfo        *SafeDeliverInfo
	SDKSceneCode           string

	Upstreams             [][]string
	ThirdRecallers        []*third.ThirdRecaller
	PreviewThirdRecallers *third.ThirdRecaller

	ZhihuAdZone *zhihuadzone.ZhiHuAdZone
	AdxAdZone   *adxadzone.AdxAdZone

	PlutusBottom []*model.FrameItem
	PDBThirds    []*adxItem.PDBThird
	Items        []*model.FrameItem

	ThirdSDKInfo []*ad_v2.ThirdSDKInfo

	FeedUserInfo            []byte
	FeedContextInfo         []byte
	BlackList               []byte
	RfdcmFrequency          string
	UserProfile             []byte
	RewardRequestCount      int64
	RewardDistributionCount int64
	RewardCode              int32
	RewardGuardians         string
	GuardiansParam          map[string]string

	LastExposeRecords     []byte
	IsMaxAnimateStyleFreq bool
	ExpAnimateStyleType   int

	ThirdGuardians     string
	ThirdGuardiansOnce sync.Once
	TopStoryExp        bool
	Source             assigner_thrift.Source
	Zone               assigner_thrift.Zone
}

func AdxContext(pandora any) *Context {
	return pandora.(*Context)
}

func (c *Context) AppendItems(items []*model.FrameItem) {
	if c.Items == nil {
		c.Items = items
		return
	}
	c.Items = append(c.Items, items...)
}

func (c *Context) SkipFilter(reqCtx *model.FrameRequestContext) bool {
	if c.IsTestUser {
		return true
	}
	if c.IsPreview {
		return true
	}
	if adxModel.IsLaunchPrefetch(reqCtx.GetBizContext().ZoneID, reqCtx.GetBizContext().Prefetch) {
		return true
	}
	return false
}
