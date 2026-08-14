package predictor

import (
	"context"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

type PredictFillLogic struct{}

func (p *PredictFillLogic) Load(ctx context.Context, name string, config map[string]string) error {
	return nil
}

func (p *PredictFillLogic) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {

	ecpmCalExpFlag := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData.EcpmExpFlag
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if pandoraItem.AlgFactors == nil {
			pandoraItem.AlgFactors = make(map[string]string)
		}
		pandoraItem.BudgetFactor.FillAlgFactors(pandoraItem.AlgFactors)
		pandoraItem.AlgFactors["BudgetFactor"] = cast.ToString(pandoraItem.BudgetFactor.FinalBf)
		costType := pandoraItem.IndexAd.GetBidType()

		if pandoraItem.BusinessSign != "" {
			switch costType {
			case plutusModel.BidTypeCPC, plutusModel.BidTypeCPM:
			case plutusModel.BidTypeOCPC:
				pandoraItem.EstimateBid = pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.RankCVR
			case plutusModel.BidTypeOCPM:
				if pandoraItem.BusinessSign == businessSignLeagueActivateOCpm {
					pandoraItem.EstimateCpmBid = 1000 * pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.ModelConvRate
					if plutusContext.IsEcpmCalExpEnabled(ecpmCalExpFlag) {
						pandoraItem.EstimateCpmBid = 1000 * pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.RankConvRate
					}
				} else {
					pandoraItem.EstimateCpmBid = 1000 * pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.Ctr * pandoraItem.RankCVR
				}
			}
		} else {
			if plutusContext.IsEcpmCalExpEnabled(ecpmCalExpFlag) {
				pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
				bizItem := item.GetBizItem()
				costType := pandoraItem.IndexAd.GetBidType()
				ocpxStatus := bizItem.OcpcStatus
				if costType == plutusModel.BidTypeOCPM && ocpxStatus == plutusModel.OCPCStage2 {

					isDeepOcpm := pandoraItem.IndexAd.GetOcpcGoal() == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT)
					if !isDeepOcpm {

						if pandoraItem.RankConvRate > 0 {
							pandoraItem.EstimateCpmBid = plutusModel.AdCpmBaseUnit * pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.RankConvRate
						} else {

							pandoraItem.EstimateCpmBid = plutusModel.AdCpmBaseUnit * pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.Ctr * pandoraItem.RankCVR
						}
					}
				} else if costType == plutusModel.BidTypeOCPC && ocpxStatus == plutusModel.OCPCStage2 {

					pandoraItem.EstimateBid = pandoraItem.IndexAd.GetConversionPrice() * pandoraItem.RankCVR
				}
			}
		}
	}

	return nil
}
