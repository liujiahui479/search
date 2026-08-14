package storefeature

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/cross"
	userpb "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

// @TYPE: feature_builder
type FillFeature struct{}

func (f *FillFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil {
		return nil
	}

	for _, item := range items {
		zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().GetContentInfo()
	}

	if bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return nil
	}

	zuser := bizUser.Features.UserInfo.ZplusUser
	if zuser == nil {
		zuser = &userpb.ZplusUser{}
		bizUser.Features.UserInfo.ZplusUser = zuser
	}
	if zuser.BehaviorsZplus == nil {
		zuser.BehaviorsZplus = &userpb.BehaviorsZplus{}
	}
	if zuser.Bert4Rec == nil {
		zuser.Bert4Rec = &cross.Bert4Rec{}
	}

	f.initConvBehaviors(zuser)
	return nil
}

func (f *FillFeature) initConvBehaviors(zuser *userpb.ZplusUser) {
	if zuser.UserEduContentBehaviors_30D == nil {
		zuser.UserEduContentBehaviors_30D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduContentBehaviors_60D == nil {
		zuser.UserEduContentBehaviors_60D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduContentBehaviors_90D == nil {
		zuser.UserEduContentBehaviors_90D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduContentBehaviors == nil {
		zuser.UserEduContentBehaviors = &userpb.UserConvBehaviors{}
	}

	if zuser.UserEduPluginBehaviors_30D == nil {
		zuser.UserEduPluginBehaviors_30D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduPluginBehaviors_60D == nil {
		zuser.UserEduPluginBehaviors_60D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduPluginBehaviors_90D == nil {
		zuser.UserEduPluginBehaviors_90D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduPluginBehaviors == nil {
		zuser.UserEduPluginBehaviors = &userpb.UserConvBehaviors{}
	}

	if zuser.UserEduOrderBehaviors_30D == nil {
		zuser.UserEduOrderBehaviors_30D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduOrderBehaviors_60D == nil {
		zuser.UserEduOrderBehaviors_60D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduOrderBehaviors_90D == nil {
		zuser.UserEduOrderBehaviors_90D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserEduOrderBehaviors == nil {
		zuser.UserEduOrderBehaviors = &userpb.UserConvBehaviors{}
	}

	if zuser.UserZplusOrderBehaviors_30D == nil {
		zuser.UserZplusOrderBehaviors_30D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusOrderBehaviors_60D == nil {
		zuser.UserZplusOrderBehaviors_60D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusOrderBehaviors_90D == nil {
		zuser.UserZplusOrderBehaviors_90D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusOrderBehaviors == nil {
		zuser.UserZplusOrderBehaviors = &userpb.UserConvBehaviors{}
	}

	if zuser.UserZplusClueBehaviors_30D == nil {
		zuser.UserZplusClueBehaviors_30D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusClueBehaviors_60D == nil {
		zuser.UserZplusClueBehaviors_60D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusClueBehaviors_90D == nil {
		zuser.UserZplusClueBehaviors_90D = &userpb.UserConvBehaviors{}
	}
	if zuser.UserZplusClueBehaviors == nil {
		zuser.UserZplusClueBehaviors = &userpb.UserConvBehaviors{}
	}
}
