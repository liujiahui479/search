package userfeaturehandler

import (
	"strconv"

	feature_user "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

func (h *UserFeatureHandler) buildSequenceExclQuickapp(
	src *feature_user.EffectLeaguePaidCvrUser, now int64,
) *feature_user.EffectLeagueUserSequenceWindow {
	if src == nil {
		return nil
	}
	return &feature_user.EffectLeagueUserSequenceWindow{
		View:     h.buildSequenceEvent(src.GetViews(), now),
		Click:    h.buildSequenceEvent(src.GetClicks(), now),
		Activate: h.buildSequenceEvent(src.GetInstalls(), now),
		Pay:      h.buildSequenceEvent(src.GetPayments(), now),
	}
}

func (h *UserFeatureHandler) buildSequenceEvent(
	list []*feature_user.EffectLeagueBehavior, now int64,
) *feature_user.EffectLeagueUserSequenceEvent {
	if len(list) == 0 {
		return nil
	}
	n := len(list)
	startD1 := now - windowSecD1
	startD3 := now - windowSecD3
	startD7 := now - windowSecD7
	startD30 := now - windowSecD30

	cids := [4][]int64{
		make([]int64, 0, n), make([]int64, 0, n),
		make([]int64, 0, n), make([]int64, 0, n),
	}
	iids := [4][]string{
		make([]string, 0, n), make([]string, 0, n),
		make([]string, 0, n), make([]string, 0, n),
	}

	for _, b := range list {
		ts := b.GetTimeStamp()
		if ts < startD30 {
			continue
		}
		cid := b.GetCreativeId()
		iid := strconv.FormatInt(b.GetSecondIndustryId(), 10)

		cids[3] = append(cids[3], cid)
		iids[3] = append(iids[3], iid)
		if ts >= startD7 {
			cids[2] = append(cids[2], cid)
			iids[2] = append(iids[2], iid)
			if ts >= startD3 {
				cids[1] = append(cids[1], cid)
				iids[1] = append(iids[1], iid)
				if ts >= startD1 {
					cids[0] = append(cids[0], cid)
					iids[0] = append(iids[0], iid)
				}
			}
		}
	}

	makeData := func(i int) *feature_user.EffectLeagueUserSequenceData {
		if len(cids[i]) == 0 {
			return nil
		}
		return &feature_user.EffectLeagueUserSequenceData{
			CreativeIds: cids[i],
			IndustryIds: iids[i],
		}
	}
	return &feature_user.EffectLeagueUserSequenceEvent{
		D1:  makeData(0),
		D3:  makeData(1),
		D7:  makeData(2),
		D30: makeData(3),
	}
}
