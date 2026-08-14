package userfeaturehandler

import (
	feature_user "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

func (h *UserFeatureHandler) buildAttributionStatsExclQuickapp(
	src *feature_user.EffectLeaguePaidCvrUser, now int64,
) *feature_user.EffectLeagueUserAttributionStats {
	if src == nil {
		return nil
	}
	attrInstalls := src.GetAttrInstalls()
	attrPayments := src.GetAttrPayments()

	activateCnt := h.buildAttrIntWindow(attrInstalls, now)
	payCnt, payAmount := h.buildAttrPayWindow(attrPayments, now)

	return &feature_user.EffectLeagueUserAttributionStats{
		ActivateCnt:     activateCnt,
		PayCnt:          payCnt,
		PayAmount:       payAmount,
		LastActivateAgo: src.GetLastAttrInstallElapsed(),
		Sequence: &feature_user.EffectLeagueUserSequenceWindow{
			Activate: h.buildSequenceEvent(attrInstalls, now),
			Pay:      h.buildSequenceEvent(attrPayments, now),
		},
	}
}

func (h *UserFeatureHandler) buildAttrIntWindow(
	list []*feature_user.EffectLeagueBehavior, now int64,
) *feature_user.EffectLeagueUserIntWindow {
	if len(list) == 0 {
		return nil
	}
	startD1 := now - windowSecD1
	startD3 := now - windowSecD3
	startD7 := now - windowSecD7
	startD30 := now - windowSecD30

	var d1, d3, d7, d30 int64
	for _, b := range list {
		ts := b.GetTimeStamp()
		if ts < startD30 {
			continue
		}
		d30++
		if ts >= startD7 {
			d7++
			if ts >= startD3 {
				d3++
				if ts >= startD1 {
					d1++
				}
			}
		}
	}
	if d30 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserIntWindow{D1: d1, D3: d3, D7: d7, D30: d30}
}

func (h *UserFeatureHandler) buildAttrPayWindow(
	list []*feature_user.EffectLeagueBehavior, now int64,
) (*feature_user.EffectLeagueUserIntWindow, *feature_user.EffectLeagueUserFloatWindow) {
	if len(list) == 0 {
		return nil, nil
	}
	startD1 := now - windowSecD1
	startD3 := now - windowSecD3
	startD7 := now - windowSecD7
	startD30 := now - windowSecD30

	var cntD1, cntD3, cntD7, cntD30 int64
	var amtD1, amtD3, amtD7, amtD30 float64

	for _, b := range list {
		ts := b.GetTimeStamp()
		if ts < startD30 {
			continue
		}
		pay := b.GetPayment()
		cntD30++
		amtD30 += pay
		if ts >= startD7 {
			cntD7++
			amtD7 += pay
			if ts >= startD3 {
				cntD3++
				amtD3 += pay
				if ts >= startD1 {
					cntD1++
					amtD1 += pay
				}
			}
		}
	}
	if cntD30 == 0 {
		return nil, nil
	}
	cnt := &feature_user.EffectLeagueUserIntWindow{D1: cntD1, D3: cntD3, D7: cntD7, D30: cntD30}
	amt := &feature_user.EffectLeagueUserFloatWindow{D1: amtD1, D3: amtD3, D7: amtD7, D30: amtD30}
	return cnt, amt
}
