package userfeaturehandler

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/effectuserdb"
	feature_user "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

func (h *UserFeatureHandler) buildOfflineStatsExclQuickapp(
	ctx context.Context, userID int64,
) *feature_user.EffectLeagueUserOfflineStats {
	if userID == 0 {
		return nil
	}
	s, err := h.UserEffectRollingKV.Get(ctx, userID)
	if err != nil || s == nil {
		return nil
	}
	return &feature_user.EffectLeagueUserOfflineStats{
		View:     h.buildViewOfflineEvent(s),
		Click:    h.buildClickOfflineEvent(s),
		Activate: h.buildActivateOfflineEvent(s),
		Pay:      h.buildPayOfflineEvent(s),
	}
}

func (h *UserFeatureHandler) buildViewOfflineEvent(s *effectuserdb.UserEffectRollingStats) *feature_user.EffectLeagueUserOfflineEventStats {
	cnt := &feature_user.EffectLeagueUserIntWindow{
		D1: s.View1D, D3: s.View3D, D7: s.View7D, D30: s.View30D,
	}
	if cnt.D1 == 0 && cnt.D3 == 0 && cnt.D7 == 0 && cnt.D30 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserOfflineEventStats{Cnt: cnt}
}

func (h *UserFeatureHandler) buildClickOfflineEvent(s *effectuserdb.UserEffectRollingStats) *feature_user.EffectLeagueUserOfflineEventStats {
	cnt := &feature_user.EffectLeagueUserIntWindow{
		D1: s.Click1D, D3: s.Click3D, D7: s.Click7D, D30: s.Click30D,
	}
	if cnt.D1 == 0 && cnt.D3 == 0 && cnt.D7 == 0 && cnt.D30 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserOfflineEventStats{
		Cnt: cnt,

		Rate: &feature_user.EffectLeagueUserFloatWindow{
			D1:  safeDivF(float64(s.Click1D), float64(s.View1D)),
			D3:  safeDivF(float64(s.Click3D), float64(s.View3D)),
			D7:  safeDivF(float64(s.Click7D), float64(s.View7D)),
			D30: safeDivF(float64(s.Click30D), float64(s.View30D)),
		},
	}
}

func (h *UserFeatureHandler) buildActivateOfflineEvent(s *effectuserdb.UserEffectRollingStats) *feature_user.EffectLeagueUserOfflineEventStats {
	cnt := &feature_user.EffectLeagueUserIntWindow{
		D1: s.Install1D, D3: s.Install3D, D7: s.Install7D, D30: s.Install30D,
	}
	if cnt.D1 == 0 && cnt.D3 == 0 && cnt.D7 == 0 && cnt.D30 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserOfflineEventStats{
		Cnt: cnt,

		Rate: &feature_user.EffectLeagueUserFloatWindow{
			D1:  safeDivF(float64(s.Install1D), float64(s.Click1D)),
			D3:  safeDivF(float64(s.Install3D), float64(s.Click3D)),
			D7:  safeDivF(float64(s.Install7D), float64(s.Click7D)),
			D30: safeDivF(float64(s.Install30D), float64(s.Click30D)),
		},

		Times: &feature_user.EffectLeagueUserIntWindow{
			D1: s.IsInstall1D, D3: s.IsInstall3D, D7: s.IsInstall7D, D30: s.IsInstall30D,
		},
	}
}

func (h *UserFeatureHandler) buildPayOfflineEvent(s *effectuserdb.UserEffectRollingStats) *feature_user.EffectLeagueUserOfflineEventStats {
	cnt := &feature_user.EffectLeagueUserIntWindow{
		D1: s.Payment1D, D3: s.Payment3D, D7: s.Payment7D, D30: s.Payment30D,
	}
	if cnt.D1 == 0 && cnt.D3 == 0 && cnt.D7 == 0 && cnt.D30 == 0 {
		return nil
	}
	return &feature_user.EffectLeagueUserOfflineEventStats{
		Cnt: cnt,

		Rate: &feature_user.EffectLeagueUserFloatWindow{
			D1:  safeDivF(float64(s.Payment1D), float64(s.Install1D)),
			D3:  safeDivF(float64(s.Payment3D), float64(s.Install3D)),
			D7:  safeDivF(float64(s.Payment7D), float64(s.Install7D)),
			D30: safeDivF(float64(s.Payment30D), float64(s.Install30D)),
		},
		Amount: &feature_user.EffectLeagueUserFloatWindow{
			D1: s.PaymentAmt1D, D3: s.PaymentAmt3D, D7: s.PaymentAmt7D, D30: s.PaymentAmt30D,
		},

		Times: &feature_user.EffectLeagueUserIntWindow{
			D1: s.IsPayment1D, D3: s.IsPayment3D, D7: s.IsPayment7D, D30: s.IsPayment30D,
		},

		AvgAmount: &feature_user.EffectLeagueUserFloatWindow{
			D1:  safeDivF(s.PaymentAmt1D, float64(s.Payment1D)),
			D3:  safeDivF(s.PaymentAmt3D, float64(s.Payment3D)),
			D7:  safeDivF(s.PaymentAmt7D, float64(s.Payment7D)),
			D30: safeDivF(s.PaymentAmt30D, float64(s.Payment30D)),
		},
	}
}

func safeDivF(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}
