package recalldeliverdb

import "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"

const (
	recallDeliverKey      = "zp:recall-deliver:result:v2:creative:%d"
	recallLevelUpdateTime = 10 * 60
)

type RecallDeliverData struct {
	CreativeID              int64   `json:"creative_id"`
	RecallLevel             int     `json:"recall_level"`
	RecallDeliverRatio      float64 `json:"recall_deliver_ratio"`
	PreciseRankDeliverRatio float64 `json:"precise_rank_deliver_ratio"`
	Version                 int64   `json:"version"`
}

func defaultData(creativeID int64) *RecallDeliverData {
	return &RecallDeliverData{
		CreativeID:              creativeID,
		RecallLevel:             promotion.RecallLevel5,
		RecallDeliverRatio:      0,
		PreciseRankDeliverRatio: 0,
	}
}
