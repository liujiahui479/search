package item

import (
	"git.in.zhihu.com/one-rpc-go/grpc-dream-albert/albert"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

type Item struct {
	ThirdEncryptPrice     func(price int64) string `json:"-"`
	NewAd                 *assigner_engine_thrift.Ad2
	PDBThird              *PDBThird
	SaleType              adxorder.SaleType
	AdxOrder              *adxorder.AdxOrder
	AdxDsp                *adxdsp.AdxDsp
	ReasonName            string
	AdPosition            *int32
	TemplateVersion       *string
	IsThird               bool
	IsBottom              bool
	Reason                string
	ID                    int64
	AgentID               int64
	Name                  string
	CampaignID            int64
	Category              int64
	AdVerb                string
	Template              string
	ImpressionTracks      []string
	ClickTracks           []string
	ExternalClickURL      *string
	ConversionTracks      []string
	ViewTracks            []string
	CloseTracks           []string
	VideoTracks           []string
	RevertCloseTrack      *string
	DebugTracks           []string
	EffectTracks          []string
	ZaAdInfo              string
	ZaAdInfoJSON          *string
	DisplayAdvertisingTag *bool
	LandPrefetch          bool
	Creatives             []*Creative
	Style                 *string
	NewStyle              *string
	ExperimentInfo        *string
	MobileExperiment      map[string]string
	WebExperiment         map[string]string
	IsNewWebview          *bool
	DownloadSilent        *bool
	ConversionTrackJs     []string
	IsEvergreen           bool
	IsSpeeding            *bool
	CdnMap                map[string]string
	Priority              int64
	ExtraConversionTracks map[string][]string
	BidPrice              *int64
	WinPrice              int64
	OrderBidfloor         int64
	WinNoticeURL          *string
	LossNoticeURL         *string
	PVID                  *string
	PartyID               int64
	BusinessUnit          assigner_engine_thrift.BusinessUnit
	HTTPDeliverTracks     []string
	Type                  *int64
	TrafficSource         *int64
	HTTPDeliverXTracks    []string
	IsInAppLaunch         *bool
	IntelSplice           *bool
	PrefetchGroupKey      *string
	HumanAuditStatus      bool
	DeliverID             *string
	WinnerStatus          int64
	ThirdSimilarID        *string
	IsDarkAsset           bool
	RewardCount           int64
	MarketUrl             string
	IsFromCache           bool        `json:"-"`
	OriginalBid           *albert.Bid `json:"-"`
}

func (i *Item) GetNewAdV2() *ad_v2.AdV2 {
	if i.NewAd == nil || len(i.NewAd.AdsV2) == 0 {
		return nil
	}
	return i.NewAd.AdsV2[0]
}

func (i *Item) GetThirdSimilarID() string {
	if i.ThirdSimilarID == nil {
		return ""
	}
	return typeconv.ToValue(i.ThirdSimilarID)
}

func (i *Item) GetLossNoticeURL() string {
	if i.LossNoticeURL == nil {
		return ""
	}
	return typeconv.ToValue(i.LossNoticeURL)
}

func (i *Item) GetPDBWeight() int64 {
	if i.PDBThird == nil {
		return 0
	}
	return i.PDBThird.Weight
}

func (i *Item) GetBidPrice() int64 {
	if i.BidPrice == nil {
		return 0
	}
	return typeconv.ToValue(i.BidPrice)
}

func NewAdxItem(requestCtx *model.FrameRequestContext, reason string, reasonName string) *model.FrameItem {
	item := model.NewFrameItemData(requestCtx)
	item.SetBizItem(&modelItem.Item{
		Pandora: &Item{
			Reason:     reason,
			ReasonName: reasonName,
		},
	})
	return item
}

func AdxItem(pandora any) *Item {
	return pandora.(*Item)
}

func (i *Item) IsGloryPDB() bool {
	if i == nil {
		return false
	}
	return i.SaleType == adxorder.SaleTypePDB
}

func (i *Item) IsFilter() bool {
	if i == nil {
		return false
	}
	if !i.IsThird {
		return false
	}
	if i.Reason != Ok {
		return false
	}
	return true
}
