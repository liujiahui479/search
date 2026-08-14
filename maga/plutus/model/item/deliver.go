package item

import (
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/deliverdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/userdatadb"
)

type DeliverData struct {
	UserDeliverConf *tokendb.UserDeliverConf
	IMPCount        int
	AdData          *deliverdb.AdData
	AdCostData      *userdatadb.UserData
	NoClick         bool
	TargetCTR       int
	CurrenCTR       int
}
