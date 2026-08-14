package zhihuadzone

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
)

type Info struct {
	Sequence    [][]string          `json:"sequence"`
	CampaignSeq []*CampaignSequence `json:"campaign_sequence,omitempty"`
}

func (i *Info) UpstreamSequence() [][]string {
	if i == nil || len(i.Sequence) == 0 {
		return [][]string{
			{adxorder.UpstreamGlory, adxorder.UpstreamPlutus, adxorder.UpstreamAdxPD},
			{adxorder.UpstreamPlutusBottom},
		}
	}
	seqs := i.getCampaignSequence(time.Now().Unix())
	if len(seqs) > 0 {
		return seqs
	}
	return i.Sequence
}

func (i *Info) getCampaignSequence(now int64) (cSeq [][]string) {
	for _, campaign := range i.CampaignSeq {
		if campaign.isHit(now) {
			return campaign.Sequence
		}
	}
	return
}
