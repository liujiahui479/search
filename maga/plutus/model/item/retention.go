package item

import "git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"

type RetentionData struct {
	Mark   bool
	Config *xgconfig.DRetentionConfig
}
