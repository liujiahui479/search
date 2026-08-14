package response

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
)

const (
	prefetchTime                  = 604800
	prefetchAppLaunchViewInterval = 1800
)

const (
	maxImpressionTimes = 1000
	viewInterval       = 1
)

func (f *FillResponseLogic) constructCreative(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) *assigner_engine_thrift.Creative {
	creative := assigner_engine_thrift.NewCreative()
	creative.CreativeID = typeconv.ToPointer(plutusModel.GetCreativeID(ctx, item))

	creative.Canvas = f.constructCanvas(ctx, requestCtx, user, item)
	creative.Image = f.getImageURL(ctx, requestCtx, user, item)
	creative.VideoID = f.getVideoID(ctx, item)
	creative.Title = f.getTitle(ctx, requestCtx, user, item)
	creative.Description = f.getDescription(ctx, requestCtx, user, item)
	creative.Footer = f.getFooter()
	creative.Cta = f.getCta(ctx, requestCtx, item)
	creative.Brand = f.getBrand(ctx, item)
	creative.Button = f.getButton(ctx, requestCtx, item)
	creative.Gallery = f.getGallery(ctx, requestCtx, user, item)
	creative.ImageBottom = f.getImageBottom(ctx, item)
	creative.ImageRatioExtra = f.getImageRatio(ctx, item)
	creative.AppPromotionURL = typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).AppPromotionURL)
	creative.AppInfo = f.getAppInfo(ctx, requestCtx, item)
	creative.VideoWatchNum = f.getVideoWatchNum(ctx, requestCtx, item)
	creative.PackageName = f.constructPackageName(ctx, item)

	creative.Prefetch = f.getPrefetch(ctx, requestCtx, item)
	creative.ContentType = f.getContentType(ctx, requestCtx, item)
	creative.TargetID = f.getTargetID(ctx, requestCtx, item)
	creative.TargetToken = f.getTargetToken(requestCtx.GetBizContext().ZoneID)
	creative.LandingURL = f.getLandingURL(ctx, requestCtx, user, item, plutusModel.GetCreativeInfo(ctx, item).LandingURL, creative.Canvas)
	creative.DeepURL = f.getDeepURL(ctx, requestCtx, user, item, typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).DeepURL))
	return creative
}

func (f *FillResponseLogic) getPrefetch(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *assigner_engine_thrift.Prefetch {
	timestamp := requestCtx.GetBizContext().Timestamp.Unix()
	startTime := plutusModel.GetIndexAd(ctx, item).GetStartTime()

	if requestCtx.GetBizContext().Prefetch {
		return &assigner_engine_thrift.Prefetch{

			StartTime: startTime,

			EndTime: timestamp + prefetchTime,

			MaxImpressionTimes: maxImpressionTimes,

			ViewInterval: viewInterval,
		}
	}
	return nil
}

func (f *FillResponseLogic) getContentType(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *string {
	zoneID := requestCtx.GetBizContext().ZoneID

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeArticle && plutusModel.GetCreativeInfo(ctx, item).EntityID > 0 {
		return typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).ContentType)
	}

	if zoneID == modelZone.AdZoneAppAnswerNewBig ||
		zoneID == modelZone.AdZoneArticleBottom ||
		zoneID == modelZone.AdZoneMobileAnswerRecommend ||
		zoneID == modelZone.AdZoneAppAnswerRecommend {
		return typeconv.ToPointer("out_link")
	}
	return nil
}

func (f *FillResponseLogic) getTargetID(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *int64 {
	zoneID := requestCtx.GetBizContext().ZoneID
	entityID := plutusModel.GetCreativeInfo(ctx, item).EntityID

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeArticle && entityID > 0 {
		return typeconv.ToPointer(entityID)
	}

	if zoneID == modelZone.AdZoneAppAnswerNewBig ||
		zoneID == modelZone.AdZoneArticleBottom ||
		zoneID == modelZone.AdZoneMobileAnswerRecommend ||
		zoneID == modelZone.AdZoneAppAnswerRecommend {
		return typeconv.ToPointer(int64(0))
	}

	return nil
}

func (f *FillResponseLogic) getTargetToken(zoneID int64) *string {

	if zoneID == modelZone.AdZoneAppAnswerNewBig ||
		zoneID == modelZone.AdZoneArticleBottom ||
		zoneID == modelZone.AdZoneMobileAnswerRecommend ||
		zoneID == modelZone.AdZoneAppAnswerRecommend {
		return typeconv.ToPointer("")
	}
	return nil
}
