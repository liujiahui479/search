package model

import "git.in.zhihu.com/go/utils"

const (
	StatusOpen = 1
	StatusPart = 0
)

type BootAdvertisersConfig struct {
	Status      int      `json:"status"`
	Advertisers []string `json:"advertisers"`
}

func (c *BootAdvertisersConfig) CanAddZPT(advertiserID string) bool {
	if c.Status == StatusOpen {
		return true
	}

	return utils.ContainStr(c.Advertisers, advertiserID)
}
