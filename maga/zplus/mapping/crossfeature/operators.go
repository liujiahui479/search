package crossfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

// @TYPE: feature_builder
type FillExpTag struct{}

func (l *FillExpTag) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type CrossFeature struct {
	ActionType string `config:"actionType"`
	Duration   string `config:"duration"`
}

func (l *CrossFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type CartesianProductFeature struct {
	ActionType string `config:"actionType"`
	Duration   string `config:"duration"`
}

func (l *CartesianProductFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type CrossFeatureDiversity struct {
	Field    string `config:"field"`
	Duration string `config:"duration"`
}

func (l *CrossFeatureDiversity) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type FuseAimocoSimBucket struct {
	FeatureName string `config:"featureName"`
}

func (l *FuseAimocoSimBucket) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type TargetDinFeature struct{}

func (l *TargetDinFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type HardSearchSeq struct {
	ActionType string `config:"actionType"`
}

func (l *HardSearchSeq) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type ImageSimBucket struct {
	FeatureName string `config:"featureName"`
}

func (l *ImageSimBucket) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type CrossFeatureOther struct{}

func (l *CrossFeatureOther) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}

// @TYPE: feature_builder
type ContentUnitMask struct{}

func (l *ContentUnitMask) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	return nil
}
