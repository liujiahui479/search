package modelpredictor

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

const businessSignTuneup = "app_tune_up"

type ModelPredictor struct {
	modelClient serving.PredictServiceClient
	modelName   string
	predictType serving.PredictType
	dimension   string
}

func NewModelPredictor(model serving.PredictServiceClient, modelName string, predictType serving.PredictType, dimension string) *ModelPredictor {
	return &ModelPredictor{
		modelClient: model,
		modelName:   modelName,
		predictType: predictType,
		dimension:   dimension,
	}
}

func (m *ModelPredictor) Predict(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, predictFields []string, businessSign string) {
	if len(items) == 0 {
		return
	}
	if len(predictFields) == 0 {
		return
	}

	specialPredict := m.isSpecialPredict(predictFields, businessSign)

	request := m.buildPredictRequest(requestCtx, user, items, specialPredict)

	predictResp, err := m.modelClient.PredictModel(ctx, request)
	if err != nil {
		log.Errorf(ctx, "[QuickAppModel] predict failed: %v", err)
		return
	}

	if specialPredict {
		m.handleSpecialPredictResponse(requestCtx, items, predictResp, predictFields)
	} else {
		m.handlePredictResponse(requestCtx, items, predictResp, predictFields)
	}
	return
}

func (m *ModelPredictor) isSpecialPredict(predictFields []string, businessSign string) bool {
	return m.dimension == "user"
}

func (m *ModelPredictor) buildPredictRequest(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem, specialPredict bool) *serving.PredictRequest {
	req := &serving.PredictRequest{
		ModelName:   m.modelName,
		PredictType: m.predictType,
	}
	if specialPredict {
		req.Request = m.buildFeatureSet(requestCtx, user, nil)
	} else {
		req.Request = m.buildFeatureSet(requestCtx, user, items)
	}

	return req
}

func (m *ModelPredictor) buildFeatureSet(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) *feature.FeatureSet {
	return &feature.FeatureSet{
		User:             plutusUser.PlutusUser(user.GetBizUser().Pandora).Feature,
		Context:          plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Feature,
		CandidateContent: m.buildContentFeatures(requestCtx, user, items),
	}
}

func (m *ModelPredictor) buildContentFeatures(requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*feature.ContentInfo {
	itemFeatures := make([]*feature.ContentInfo, 0, len(items))
	for _, item := range items {
		itemFeature := plutusItem.PlutusItem(item.GetBizItem().Pandora).Feature
		itemFeatures = append(itemFeatures, itemFeature)
	}
	return itemFeatures
}

func (m *ModelPredictor) handlePredictResponse(requestCtx *model.FrameRequestContext, items []*model.FrameItem, predictResp *serving.PredictResponse, predictFields []string) {
	if predictResp == nil || len(predictResp.Result) != len(items) {
		log.Errorf(context.Background(), "[QuickAppModel] predict response is invalid, resp: %v , items len: %d", predictResp, len(items))
		return
	}

	for idx, item := range items {
		taskScore := predictResp.Result[idx].TaskScore
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

		for _, field := range predictFields {
			switch field {
			case "ctr":

				pandoraItem.ModelCTR = taskScore["pCTR"]
				pandoraItem.CtrQuickDefaultType = "model"
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			case "cvr":
				pandoraItem.ModelCVR = taskScore["pCVR"]
				pandoraItem.CvrQuickDefaultType = "model"
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			case "pInstall":
				pandoraItem.ModelConvRate = taskScore["pInstall"]
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			case "pInstallPayment":
				pandoraItem.ModelDCVR = taskScore["pInstallPayment"]
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			}
		}
	}
	return
}

func (m *ModelPredictor) handleSpecialPredictResponse(requestCtx *model.FrameRequestContext, items []*model.FrameItem, predictResp *serving.PredictResponse, predictFields []string) {
	results := predictResp.GetResult()
	if len(results) == 0 {
		log.Errorf(context.Background(), "[QuickAppModel] special predict response is invalid, resp: %v", predictResp)
		return
	}
	firstResult := results[0]
	if firstResult == nil {
		log.Errorf(context.Background(), "[QuickAppModel] special predict first result is nil")
		return
	}

	for _, field := range predictFields {
		switch field {
		case "pLaunch":
			score := firstResult.TaskScore["pLaunch"]
			for _, item := range items {
				pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
				pandoraItem.ModelLaunchScore = score
				targetType := pandoraItem.IndexAd.GetTargetType()
				ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
				costType := pandoraItem.IndexAd.GetBidType()
				if ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP) || (targetType == creativedb.TargetTypeDeeplink && costType == plutusModel.BidTypeCPC) {
					pandoraItem.ModelCVR = score
					pandoraItem.CvrQuickDefaultType = "model"
				}
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			}
		case "ctr":
			score := firstResult.TaskScore["pCTR"]
			for _, item := range items {
				pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
				pandoraItem.ModelCTR = score
				pandoraItem.CtrQuickDefaultType = "model"
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			}
		case "cvr":
			score := firstResult.TaskScore["pCVR"]
			for _, item := range items {
				pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
				pandoraItem.ModelCVR = score
				pandoraItem.CvrQuickDefaultType = "model"
				plutusItem.PlutusItem(item.GetBizItem().Pandora).HasPredictorResult = true
			}
		}
	}
}
