package predict

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type PredictLogic struct {
	*mapping.Paginator

	client      serving.PredictServiceClient
	predictType int32
	modelName   string
	target      map[string]string
}

func NewPredictLogic(name string, config map[string]string, cli serving.PredictServiceClient, predictType int32, modelName string, target map[string]string) *PredictLogic {
	res := &PredictLogic{
		Paginator:   mapping.NewPaginator(name, config),
		client:      cli,
		predictType: predictType,
		modelName:   modelName,
		target:      target,
	}
	res.Func = res.predict
	return res
}

func (r *PredictLogic) predict(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	userFeatureValue, _ := user.DataMap().GetMap(ctx, plutusModel.Feature)
	userInfo, ok := userFeatureValue.(*feature.UserInfo)
	if !ok {
		userInfo = &feature.UserInfo{}
		log.Errorf(ctx, "invalid user feature type: %T", userFeatureValue)
	}
	requestFeatureValue, _ := requestCtx.DataMap().GetMap(ctx, plutusModel.Feature)
	ctxFeature, ok := requestFeatureValue.(*feature.ContextInfo)
	if !ok {
		ctxFeature = &feature.ContextInfo{}
		log.Errorf(ctx, "invalid context feature type: %T", requestFeatureValue)
	}
	contents := make([]*feature.ContentInfo, 0, len(items))
	for _, item := range items {
		itemFeatureValue, _ := item.GetMap(ctx, plutusModel.Feature)
		itemFeature, ok := itemFeatureValue.(*feature.ContentInfo)
		if !ok {
			log.Errorf(ctx, "invalid item feature type: %T", itemFeatureValue)
			continue
		}
		contents = append(contents, itemFeature)
	}

	featureSet := &feature.FeatureSet{
		User:             userInfo,
		Context:          ctxFeature,
		CandidateContent: contents,
	}
	predictRequest := &serving.PredictRequest{
		Request:     featureSet,
		ModelName:   r.modelName,
		PredictType: serving.PredictType(r.predictType),
	}

	predictResponse, err := r.client.PredictModel(ctx, predictRequest)
	if err != nil {
		log.Errorf(ctx, "predict: %v", err)
		return items, err
	}
	if len(predictResponse.Result) != len(items) {
		log.Errorf(ctx, "predict: result count not match, expect %d, got %d", len(items), len(predictResponse.Result))
		return items, err
	}

	for idx, item := range items {
		taskScore := predictResponse.Result[idx].TaskScore
		for targetField, targetValue := range r.target {
			if score, ok := taskScore[targetValue]; ok {
				item.SetFloat64(ctx, targetField, score)
			}
		}
	}
	return items, nil
}
