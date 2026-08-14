package ecpmlimit

import (
	"context"
	"fmt"

	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	bfpackage "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/bf"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

type ECPMLimit struct {
	limitByThirdZoneID *map[string]float64
}

const (
	apolloKey     = "THIRD_ECPM_LIMIT"
	defaultLimit  = 8000
	quickAppLimit = 50000
)

func (l *ECPMLimit) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed || requestCtx.GetBizContext().ThirdZoneID == "" {
		return nil
	}
	limitByThirdZoneID := *l.limitByThirdZoneID
	ecpmLimit, ok := limitByThirdZoneID[requestCtx.GetBizContext().ThirdZoneID]
	if !ok || ecpmLimit == 0 {
		ecpmLimit = defaultLimit
	}

	expID := requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_ecpmlimit"]

	for _, item := range items {
		curLimit := ecpmLimit

		ocpxGoal := plutusItem.GetPlutusItem(item).IndexAd.GetOcpcGoal()
		targetType := plutusItem.GetPlutusItem(item).IndexAd.GetTargetType()
		costType := plutusItem.GetPlutusItem(item).IndexAd.GetBidType()

		if (ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP) || (targetType == creativedb.TargetTypeQuickApp && (costType == plutusModel.BidTypeCPC || costType == plutusModel.BidTypeCPM))) && (expID == "1" || expID == "2") {
			curLimit = quickAppLimit
		}

		if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark || plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark {
			curLimit *= 2
		}

		if plutusItem.PlutusItem(item.GetBizItem().Pandora).BudgetFactor.CmstBFType == bfpackage.CmstBFTypeOuter &&
			plutusItem.PlutusItem(item.GetBizItem().Pandora).BudgetFactor.IsItemLeagueEffectExpGroup &&
			plutusItem.PlutusItem(item.GetBizItem().Pandora).ExternalCost < 0.95*plutusItem.PlutusItem(item.GetBizItem().Pandora).ExternalAdvv {

			curLimit = quickAppLimit
		}

		if plutusItem.GetPlutusItem(item).EcpmScore > curLimit {
			plutusItem.GetPlutusItem(item).EcpmScore = curLimit
		}
	}
	return nil
}

func (l *ECPMLimit) Load(ctx context.Context, name string, config map[string]string) error {
	err := apollo.Monitoring("application", apolloKey, apollo.ParseAsJSON[map[string]float64], &l.limitByThirdZoneID)
	if err != nil {
		return fmt.Errorf("apollo monitoring failed: %v", err)
	}
	return nil
}
