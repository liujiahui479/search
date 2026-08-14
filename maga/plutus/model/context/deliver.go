package context

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
)

type ADData struct {
	User          *userdatadb.UserData
	YesterdayUser *userdatadb.UserData
}

type DeliverData struct {
	Config           map[int64]*tokendb.UserDeliverConf
	ItemsRecall      []*model.FrameItem
	ItemsPredeliver  []*model.FrameItem
	Data             map[int64]*ADData
	UserViewData5311 map[int64][]int64
	DeliverXTime     map[int64]int64
	BiddingList      []*model.FrameItem
	UserPCvr         float64
	UUIDClick        map[int64]int64
	LastAppList      []string
	PreviewUser      bool
	UserTestPool     map[int64][]string
}
