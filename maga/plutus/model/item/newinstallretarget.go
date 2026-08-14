package item

import "git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"

type NewInstallRetargetData struct {
	Mark   bool
	Config *xgconfig.NewInstallRetargetConfig
}
