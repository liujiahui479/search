package model

import "git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

const (
	RankSuggestionFirst  int64 = 1
	RankSuggestionCPC    int64 = 2
	RankSuggestionMixBid int64 = 3
	RankSuggestionRM     int64 = 4
	RankSuggestionBottom int64 = 5
)

func GetElevatePriority(suggestion int64) *int64 {
	switch suggestion {
	case RankSuggestionFirst:
		return typeconv.ToPointer(int64(1))
	case RankSuggestionBottom:
		return typeconv.ToPointer(int64(-1))
	default:
		return typeconv.ToPointer(int64(0))
	}
}
