package userfeaturehandler

import (
	feature_user "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

func (h *UserFeatureHandler) buildRealtimeStatsExclQuickapp(
	src *feature_user.EffectLeaguePaidCvrUser,
) *feature_user.EffectLeagueUserRealtimeStats {
	if src == nil {
		return nil
	}
	return &feature_user.EffectLeagueUserRealtimeStats{
		View:     h.buildRealtimeWindow(src.GetViewCountToday(), src.GetViewCount_1H()),
		Click:    h.buildRealtimeWindow(src.GetClickCountToday(), src.GetClickCount_1H()),
		Activate: h.buildRealtimeWindow(src.GetInstallCountToday(), src.GetInstallCount_1H()),
		Pay:      h.buildRealtimeWindow(src.GetPaymentCountToday(), src.GetPaymentCount_1H()),
	}
}

func (h *UserFeatureHandler) buildRealtimeWindow(today, h1 int64) *feature_user.EffectLeagueUserRealtimeWindow {
	if today == 0 && h1 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserRealtimeWindow{
		Today: today,
		H1:    h1,
	}
}
