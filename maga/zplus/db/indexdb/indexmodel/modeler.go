package indexmodel

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type IndexDataChanger interface {
	Get(model.FrameUniqueID) []*md.CreativePromotion
	GetCP(model.FrameUniqueID) []*CPData
	GetContentKeys() []string
	GetAllCPs() map[model.FrameUniqueID][]*md.CreativePromotion
	GetAllCreativeIds() []int64

	ApplyCPData(*CPData) bool
	ApplyAllCPData([]*CPData) bool
}
