package zhihuadzone

type CampaignSequence struct {
	StartTime int64      `json:"start_time"`
	EndTime   int64      `json:"end_time"`
	Sequence  [][]string `json:"sequence"`
}

func (c *CampaignSequence) isHit(now int64) bool {
	if c.StartTime <= now && c.EndTime >= now {
		return true
	}
	return false
}
