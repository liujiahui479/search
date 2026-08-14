package rtafilter

import plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

type RtaParam struct {
	notRtaCampaigns map[int64]struct{}
	notBidCampaigns map[int64]struct{}
	rtaResult       map[string]*plutusContext.RtaResult
	strategySkus    map[int64]string
	strategyBids    map[int64]float64
}
