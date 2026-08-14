package allrecall

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type TargetItem struct {
	UniqueID                model.FrameUniqueID
	CreativeID              int64
	RecallLevel             int
	RecallDeliverRatio      float64
	PreciseRankDeliverRatio float64
	Promotion               *promotion.Promotion
	Creative                *promotion.Creative
}
