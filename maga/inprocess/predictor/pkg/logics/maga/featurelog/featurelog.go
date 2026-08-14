package featurelog

import (
	"context"
	"math/rand"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/logdb"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
)

type FeatureLogLogic struct {
	*model.FrameMappingLogic

	db         db.KV[logdb.Key, *feature.FeatureSet]
	percentage int
}

func NewFeatureLogLogic(name string, config map[string]string, db db.KV[logdb.Key, *feature.FeatureSet], percentage int) *FeatureLogLogic {
	res := &FeatureLogLogic{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		db:                db,
		percentage:        percentage,
	}
	res.MappingFunc = res.log
	return res
}

func (r *FeatureLogLogic) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	userFeatureValue, _ := user.DataMap().GetMap(ctx, plutusModel.Feature)
	userInfo, ok := userFeatureValue.(*feature.UserInfo)
	if !ok {
		log.Error(ctx, "user feature Type Err")
	}
	requestFeatureValue, _ := requestCtx.DataMap().GetMap(ctx, plutusModel.Feature)
	ctxFeature, ok := requestFeatureValue.(*feature.ContextInfo)
	if !ok {
		log.Error(ctx, "ctx feature Type Err")
	}
	contents := make([]*feature.ContentInfo, 0, len(items))

	sampleItems := r.sampleItems(items)
	for _, item := range sampleItems {
		itemFeatureValue, _ := item.GetMap(ctx, plutusModel.Feature)
		itemFeature, ok := itemFeatureValue.(*feature.ContentInfo)
		if !ok {
			log.Error(ctx, "item feature Type Err")
			continue
		}
		contents = append(contents, itemFeature)
	}
	featureSet := &feature.FeatureSet{
		User:             userInfo,
		Context:          ctxFeature,
		CandidateContent: contents,
	}
	key := logdb.Key{RequestID: requestCtx.GetCommonContext().RequestId()}

	err := r.db.Set(ctx, key, featureSet)
	if err != nil {
		return err
	}

	return nil
}

func (r *FeatureLogLogic) sampleItems(items []*model.FrameItem) []*model.FrameItem {
	newItems := make([]*model.FrameItem, 0, len(items))
	const percentBase = 100
	if r.percentage == percentBase {
		return items
	}
	for _, item := range items {
		if rand.Int()%percentBase < r.percentage {
			newItems = append(newItems, item)
		}
	}
	return newItems
}
