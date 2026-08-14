package freqfilter

import plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

type Strategy struct {
	Zone           int64 `json:"zone"`
	ProductInteval int64 `json:"product_interval"`
	ProductMax     int   `json:"product_max"`
	MaxDeliverX    int   `json:"max_deliverx"`
}

type TypeStrategy struct {
	GCommon []*Strategy `json:"gcommon"`
	G777    []*Strategy `json:"g777"`
	GPC     []*Strategy `json:"gpc"`
}

func (ts *TypeStrategy) Strategy(freqType int64, zone int64) *Strategy {

	var group []*Strategy
	switch freqType {
	case plutusContext.FrequencyType777:
		group = ts.G777
	case plutusContext.FrequencyType26Q2:
		group = ts.GCommon
	case plutusContext.FrequencyTypePC:
		group = ts.GPC
	}

	if group == nil {
		return nil
	}

	var s *Strategy
	for _, g := range group {
		if g.Zone == 0 {
			s = g
		}
		if g.Zone == zone {
			s = g
			break
		}
	}
	return s
}
