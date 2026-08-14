package response

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"

	uuid "github.com/satori/go.uuid"
)

const adCategory = 1

func (f *FillResponseLogic) constructAds(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) []*assigner_engine_thrift.Ad {
	ads := make([]*assigner_engine_thrift.Ad, 0, len(items))

	for index, item := range items {
		ads = append(ads, f.constructAd(ctx, requestCtx, user, item, index))
	}

	return ads
}

func (f *FillResponseLogic) constructAd(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, adIndex int) *assigner_engine_thrift.Ad {
	ad := assigner_engine_thrift.NewAd()

	plutusModel.SetDeliverID(ctx, item, uuid.NewV4().String())
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	ad.ID = plutusModel.GetAdID(ctx, item)
	ad.Name = plutusModel.GetIndexAd(ctx, item).GetAdName()
	ad.Category = adCategory
	ad.AdVerb = f.constructAdverb(requestCtx.GetBizContext().ZoneID, plutusModel.GetIndexCreative(ctx, item).GetTemplateName())
	ad.ExternalClickURL = f.getExternalClickURL(requestCtx.GetBizContext().ZoneID, plutusModel.GetIndexCreative(ctx, item).GetTemplateName())
	ad.ZaAdInfo = f.getZaInfo(ctx, requestCtx, item)
	ad.ZaAdInfoJSON = f.getZaInfoJSON(ctx, requestCtx, item)
	ad.Creatives = []*assigner_engine_thrift.Creative{f.constructCreative(ctx, requestCtx, user, item)}
	ad.Template = typeconv.ToPointer(plutusModel.GetIndexCreative(ctx, item).GetTemplateName())
	ad.DisplayAdvertisingTag = f.isDisplayAdvertisingTag(requestCtx.GetBizContext().ZoneID, plutusModel.GetCreativeInfo(ctx, item).AdSign)
	ad.Style = f.getStyle(requestCtx.GetBizContext().ZoneID, plutusModel.GetCreativeInfo(ctx, item).StyleCacheMap)
	ad.ExperimentInfo = typeconv.ToPointer("{}")
	ad.DeliverID = typeconv.ToPointer(plutusModel.GetDeliverID(ctx, item))
	ad.DownloadSilent = typeconv.ToPointer(false)
	ad.BidPrice = typeconv.ToPointer(int64(pandoraItem.EcpmScore))
	ad.IsSpeeding = typeconv.ToPointer(false)
	ad.CdnMap = f.constructCdnMap(ctx, requestCtx, item)
	ad.ElevatePriority = plutusModel.GetElevatePriority(pandoraItem.Suggestion)
	ad.IsNewWebview = true
	ad.AuctionType = f.getAuctionType(plutusModel.GetSuggestion(ctx, item))
	ad.QueryType = f.getQueryType(requestCtx.GetBizContext().ZoneID)
	ad.AgentID = typeconv.ToPointer(plutusModel.GetIndexAd(ctx, item).GetAgentID())

	baseMap := f.TrackGenerator.BaseMap(ctx, requestCtx, user, item, adIndex)
	ad.ImpressionTracks = f.TrackGenerator.Impression(ctx, requestCtx, user, item, baseMap)
	ad.ClickTracks = f.TrackGenerator.Click(ctx, requestCtx, user, item, baseMap)
	ad.ConversionTracks = f.TrackGenerator.Conversion(ctx, baseMap)
	ad.ConversionTrackJs = f.TrackGenerator.ConversionTrackJS(ctx, requestCtx, item, ad.ConversionTracks)
	ad.ViewTracks = f.TrackGenerator.View(ctx, requestCtx, user, item, baseMap)
	ad.CloseTracks = f.TrackGenerator.Close(ctx, baseMap)
	ad.RevertCloseTrack = f.TrackGenerator.RevertClose(ctx, baseMap)
	ad.VideoTracks = f.TrackGenerator.Video(ctx, item, baseMap)
	ad.DebugTracks = f.TrackGenerator.Debug(ctx, baseMap)
	_, viewAsClick := f.TrackGenerator.PlayClick(ctx, requestCtx, item)
	ad.ViewTracks = f.TrackGenerator.ViewAsClick(ad.ViewTracks, ad.ClickTracks, viewAsClick)
	ad.ImpressionTracks = f.TrackGenerator.ImpAsView(ctx, requestCtx, item, ad.ImpressionTracks, ad.ViewTracks, nil)

	return ad
}

func (f *FillResponseLogic) constructAdverb(zoneID int64, template string) string {
	if zoneID == modelZone.AdZoneAppFeed && template == creativedb.TemplateCardAppFeedWord {
		template = creativedb.TemplateCardAppFeed
	}
	return creativedb.GetAdVerbFromTemplate(template)
}

func (f *FillResponseLogic) getExternalClickURL(
	zoneID int64,
	template string,
) *string {

	if zoneID == modelZone.AdZoneAppAnswerRecommend &&
		template == creativedb.TemplateCardAppFeedWord {
		return typeconv.ToPointer("")
	}
	return nil
}

func (f *FillResponseLogic) isDisplayAdvertisingTag(zoneID int64, adSign int64) bool {
	if zone.IsAdSignZone(zoneID) {
		return true
	}
	return adSign != zone.AdSignHide
}

func (f *FillResponseLogic) getStyle(zoneID int64, styleCacheMap map[int64]string) *string {
	if styleCacheMap == nil {
		return nil
	}

	if curStyle, ok := styleCacheMap[zoneID]; ok {
		return typeconv.ToPointer(curStyle)
	}
	return nil
}

func (f *FillResponseLogic) constructCdnMap(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) map[string]string {
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid:

		return plutusModel.GetCreativeInfo(ctx, item).CdnURLMapAndroid
	case modelContext.PlatformTypeIOS:

		return plutusModel.GetCreativeInfo(ctx, item).CdnURLMapIos
	default:

		return nil
	}
}

func (f *FillResponseLogic) getElevatePriority(suggestion int64) *int64 {
	switch suggestion {
	case plutusModel.RankSuggestionFirst:
		return typeconv.ToPointer(int64(1))
	case plutusModel.RankSuggestionBottom:
		return typeconv.ToPointer(int64(-1))
	default:
		return typeconv.ToPointer(int64(0))
	}
}

func (f *FillResponseLogic) getAuctionType(suggestion int64) *int64 {
	if suggestion != plutusModel.RankSuggestionMixBid {
		return typeconv.ToPointer(int64(0))
	}
	return typeconv.ToPointer(int64(1))
}

func (f *FillResponseLogic) getQueryType(zoneID int64) *int64 {
	if zoneID == modelZone.AdZoneAppSearchPage {
		return typeconv.ToPointer(int64(1))
	}
	return nil
}
