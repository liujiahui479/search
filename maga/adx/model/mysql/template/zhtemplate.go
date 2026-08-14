package template

import "git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

type ZhiHuTemplate struct {
	ID            int64            `json:"id"`
	System        int64            `json:"system"`
	Name          string           `json:"name"`
	DisplayName   string           `json:"display_name"`
	AssetSpec     []*AssetSpec     `json:"asset_spec"`
	ClientVersion map[int64]string `json:"client_version"`
	Info          *Info            `json:"info"`
	Style         string           `json:"style"`
	NewStyle      string           `json:"new_style"`
	AdVerb        string           `json:"ad_verb"`
	Status        int64            `json:"status"`
}

func (z *ZhiHuTemplate) IsGloryFeedVideo() bool {
	return z.Name == templateNameFeedVideoGlory || z.Name == templateNameVideoAppFeed
}

func (z *ZhiHuTemplate) GetInfo() *Info {
	if z == nil {
		return nil
	}
	return z.Info
}

func (z *ZhiHuTemplate) GetVersionThreshold(platform int64, adZoneID int64) *string {
	if z.ClientVersion == nil {
		return nil
	}

	if v, ok := z.ClientVersion[platform*verShift+adZoneID]; ok {
		return typeconv.ToPointer(v)
	}

	if v, ok := z.ClientVersion[platform]; ok {
		return typeconv.ToPointer(v)
	}
	return nil
}
