package user

import (
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/ad-proto/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	featureUser "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/interactiondb"
)

type User struct {
	IsBlockTraffic bool

	OneID                 int64
	UserType              int
	VIPType               int64
	UserTrackID           string
	UserTagCoreInterest   []*tag_core.TagValueInfo
	UserDMPPhoneNumber    string
	UserDMPTopic          map[string]float64
	UserDMPAppPkgs        []string
	UserDMPAppCategories  []int64
	UserDMPCrowdIDs       map[string]struct{}
	UserDMPRegisteredTime int64
	UserDMPAdZoneStrategy int64
	EquipmentPrice        int64
	ZmDMPCrowdIDs         map[int64]struct{}

	InteractionData *interactiondb.InteractionData

	Feature         *feature.UserInfo
	ZhihuFeature    *feature.UserInfo
	ZhihuMemberInfo *ad.MemberInfo
	LastNFeature    *BehaviorScans

	PaidCvrUser *featureUser.EffectLeaguePaidCvrUser
}

type BehaviorScans struct {
	TotalRequest, RequestBundleCount, TotalDelivery, DeliveryBundleCount, TotalActualDelivery, ActualDeliveryBundleCount int64
	RequestBundles, DeliveryBundles, ActualDeliveryBundles                                                               []string
	Conv, Arouse, Click, View                                                                                            *BehaviorScan
}

type BehaviorScan struct {
	Creative1D, Creative7D               ListFeature
	Advertiser1D, Advertiser7D           ListFeature
	Bundle1D, Bundle7D                   ListFeature
	NotDoCreative1D, NotDoCreative7D     ListFeature
	NotDoAdvertiser1D, NotDoAdvertiser7D ListFeature
	NotDoBundle1D, NotDoBundle7D         ListFeature
	Keys                                 BehaviorKeySets
	LastTimeStamp                        int64
}

type ListFeature struct {
	ListInt64  []int64
	ListString []string
	Cnt        int64
}

type BehaviorKeySets struct {
	Creative1D, Creative7D     map[int64]struct{}
	Advertiser1D, Advertiser7D map[int64]struct{}
	Bundle1D, Bundle7D         map[string]struct{}
}
