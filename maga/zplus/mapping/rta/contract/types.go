package contract

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/rtadb"
)

type DidType int

const (
	DidTypeDefault   DidType = 0
	DidTypeIDFA      DidType = 1
	DidTypeIMEI      DidType = 2
	DidTypeOAID      DidType = 3
	DidTypeAndroidID DidType = 4
	DidTypeCAID      DidType = 5
)

const (
	PlatformTypeDefault = 0
	PlatformTypeIOS     = 1
	PlatformTypeAndroid = 2
	PlatformTypeMacosx  = 3
	PlatformTypeWindows = 4
)

const (
	NotAvailableDeliverYes = 1
	NotAvailableDeliverNo  = 0
)

const (
	InvalidRequestAllowDeliver    = 1
	InvalidRequestDisallowDeliver = 0
)

type AdvertiserRtaInfoItems struct {
	AdvertiserID int64
	Items        []*model.FrameItem
}

type RtaInfoAdvertisers struct {
	RtaInfo         *rtadb.RTAInfo
	AdvertisersData []*AdvertiserRtaInfoItems
	ProtocolType    rtadb.ProtocolTyp
}

type HandleParam struct {
	Items         []*model.FrameItem
	RequestZone   int64
	CurrentTime   time.Time
	Platform      int
	Did           string
	DidType       DidType
	RequestID     string
	LoginUserID   int64
	ClientVersion string
	Gender        int64
	Age           int64
	Ip            string
	Lat           float64
	Lon           float64
	FreqData      map[string]map[string]int64
}

type HandlerResponse struct {
	ProtoTyp    rtadb.ProtocolTyp
	HandlerResp any
}
