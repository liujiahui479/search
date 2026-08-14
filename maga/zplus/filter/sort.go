package filter

import (
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type OrderByECPMDesc []*model.FrameItem

func (s OrderByECPMDesc) Len() int {
	return len(s)
}

func (s OrderByECPMDesc) Less(i, j int) bool {
	return zplusItem.ZplusItem2(s[i].GetBizItem().Pandora).GetRanking().ECPM > zplusItem.ZplusItem2(s[j].GetBizItem().Pandora).GetRanking().ECPM
}

func (s OrderByECPMDesc) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

type OrderByRankScoreDesc []*model.FrameItem

func (s OrderByRankScoreDesc) Len() int {
	return len(s)
}

func (s OrderByRankScoreDesc) Less(i, j int) bool {
	return zplusItem.ZplusItem2(s[i].GetBizItem().Pandora).GetRanking().RankScore > zplusItem.ZplusItem2(s[j].GetBizItem().Pandora).GetRanking().RankScore
}

func (s OrderByRankScoreDesc) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

type OrderByMORankScoreDesc []*model.FrameItem

func (s OrderByMORankScoreDesc) Len() int {
	return len(s)
}

func (s OrderByMORankScoreDesc) Less(i, j int) bool {
	return zplusItem.ZplusItem2(s[i].GetBizItem().Pandora).GetRanking().MORankScore > zplusItem.ZplusItem2(s[j].GetBizItem().Pandora).GetRanking().MORankScore
}

func (s OrderByMORankScoreDesc) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}
