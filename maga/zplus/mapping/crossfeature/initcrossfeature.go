package crossfeature

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/cross"
	userpb "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: feature_builder
type InitCrossFeature struct{}

func (cf *InitCrossFeature) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	for _, item := range items {
		contentInfo := zplusItem.ZplusItem3(item).GetContent().GetFeatureInfo().GetContentInfo()

		if contentInfo == nil {
			log.Warnf(ctx, "initcrossfeature: contentInfo is nil")
			continue
		}
		if contentInfo.Cross == nil {
			contentInfo.Cross = &cross.Cross{}
		}
		if contentInfo.Cross.LastNMatchCount == nil {
			contentInfo.Cross.LastNMatchCount = &cross.LastNMatchCount{}
		}
		if contentInfo.Cross.DiversityFeature == nil {
			contentInfo.Cross.DiversityFeature = &cross.DiversityFeature{}
		}
		if contentInfo.Cross.ZplusCross == nil {
			contentInfo.Cross.ZplusCross = &cross.ZplusCrossFeature{}
		}

		zcross := contentInfo.Cross.ZplusCross
		if zcross.SeqCross == nil {
			zcross.SeqCross = &cross.SeqCross{}
		}
		if zcross.ExposeSeqCross == nil {
			zcross.ExposeSeqCross = &cross.SeqCross{}
		}
		if zcross.SearchSeqCross == nil {
			zcross.SearchSeqCross = &cross.SeqCross{}
		}
		if zcross.PluginClickSeqCross == nil {
			zcross.PluginClickSeqCross = &cross.SeqCross{}
		}
		if zcross.ZplusExposeNotView == nil {
			zcross.ZplusExposeNotView = &cross.SeqCross{}
		}
		if zcross.CartesianProduct == nil {
			zcross.CartesianProduct = &cross.CartesianProduct{}
		}
		if zcross.ActiveEngaCartesianProduct == nil {
			zcross.ActiveEngaCartesianProduct = &cross.CartesianProduct{}
		}
		if zcross.PluginCartesianProduct == nil {
			zcross.PluginCartesianProduct = &cross.CartesianProduct{}
		}
		if zcross.NaturalCartesianProduct == nil {
			zcross.NaturalCartesianProduct = &cross.CartesianProduct{}
		}
		if zcross.ZplusActiveEnga == nil {
			zcross.ZplusActiveEnga = &cross.SeqCross{}
		}
		if zcross.HardSearchSeqNatural == nil {
			zcross.HardSearchSeqNatural = &cross.HardSearcSeq{}
		}
		if zcross.HardSearchSeqZplus == nil {
			zcross.HardSearchSeqZplus = &cross.HardSearcSeq{}
		}
		if zcross.ImageSimBucket == nil {
			zcross.ImageSimBucket = &cross.ImageSimBucket{}
		}

		if contentInfo.ZplusInfo == nil {
			contentInfo.ZplusInfo = &content.ZplusInfo{}
		}
		if contentInfo.ZplusInfo.SimTier == nil {
			contentInfo.ZplusInfo.SimTier = &content.SimTier{}
		}
	}

	bizUser := zplusUser.ZplusUser3(user)
	if bizUser == nil || bizUser.Features == nil || bizUser.Features.UserInfo == nil {
		return nil
	}
	if bizUser.Features.UserInfo.ZplusUser == nil {
		bizUser.Features.UserInfo.ZplusUser = &userpb.ZplusUser{}
	}
	if bizUser.Features.UserInfo.ZplusUser.UserSummaryEmbedding == nil {
		bizUser.Features.UserInfo.ZplusUser.UserSummaryEmbedding = &userpb.UserSummaryEmbedding{}
	}
	if bizUser.Features.UserInfo.ZplusUser.UserContentImageLevel == nil {
		bizUser.Features.UserInfo.ZplusUser.UserContentImageLevel = &userpb.UserContentImageLevel{}
	}
	if bizUser.Features.UserInfo.ZplusUser.UserContentImageEmb == nil {
		bizUser.Features.UserInfo.ZplusUser.UserContentImageEmb = &userpb.UserContentImageEmb{}
	}
	return nil
}
