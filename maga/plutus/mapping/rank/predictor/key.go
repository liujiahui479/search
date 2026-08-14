package predictor

import "time"

const (
	FixedZoneOffset        = 8 * 60 * 60
	channelEffectGame      = int64(1721)
	predictorZoneTime      = "%s.rank.zone.%d.predictor.time"
	predictorZone10005Time = "%s.rank.zone10005.%d.predictor.time"
	ctr2AdReturnEmpty      = "%s.rank.ctr2.return.empty.platform.%d.zone.%d.count"
	qaPredictorCount       = "%s.rank.predictor.zone.%d.qa.timing"
)

var defaultGameIndustryIDs = []int64{100010069, 100010070, 100010071, 100010072, 100010073}

func yesterday() string {
	now := time.Now()
	ys, _ := time.ParseDuration("-24h")
	return now.Add(ys).In(time.FixedZone("beijing", FixedZoneOffset)).Format("20060102")
}
