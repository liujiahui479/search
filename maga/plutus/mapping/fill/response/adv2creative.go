package response

import (
	"context"
	"math"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-video-board/video_board_thrift"
)

func (f *FillResponseLogic) constructAdV2Creative(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	canvas map[string]string,
) *ad_v2.Creative {
	adV2Creative := ad_v2.NewCreative()

	adV2Creative.ID = typeconv.ToPointer(plutusModel.GetCreativeID(ctx, item))
	adV2Creative.Asset = f.constructAdV2Asset(ctx, requestCtx, user, item, canvas)
	adV2Creative.VideoInfo = f.constructVideoInfo(ctx, item, adV2Creative.Asset)
	adV2Creative.ProtoInfo = f.constructProtoInfo(ctx, item)
	adV2Creative.VideoWatchNum = f.getVideoWatchNum(ctx, requestCtx, item)
	adV2Creative.LiveInfo = f.constructLiveInfo(ctx, requestCtx, user, item)
	adV2Creative.VerticalVideoInfo = f.constructVerticalVideo(ctx, item)
	adV2Creative.ViewNumText, adV2Creative.CreateTimeText = f.constructClickAndCreate(ctx, requestCtx, item)
	adV2Creative.FactCtr = typeconv.ToPointer(plutusModel.GetFactCtr(ctx, item))
	adV2Creative.FactCvr = typeconv.ToPointer(plutusModel.GetFactCvr(ctx, item))
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppSearchPage {
		adV2Creative.RelationScore = typeconv.ToPointer(plutusItem.PlutusItem(item.GetBizItem().Pandora).RelationScore)
	}

	return adV2Creative
}

func (f *FillResponseLogic) constructVideoInfo(
	ctx context.Context,
	item *model.FrameItem,
	asset *ad_v2.Asset,
) *ad_v2.VideoInfo {
	videoMeta := plutusModel.GetVideo(ctx, item)
	videoID := plutusModel.GetVideoID(ctx, item)
	if videoMeta == nil || videoID == 0 {
		return nil
	}
	videoInfo := f.parseVideoInfo(ctx, videoMeta, videoID)
	if videoInfo == nil {
		return nil
	}
	if asset != nil && len(asset.GetImgs()) > 0 {
		videoInfo.URL = &asset.GetImgs()[0]
	}
	return videoInfo
}

func (f *FillResponseLogic) parseVideoInfo(
	ctx context.Context,
	videoMeta *video_board_thrift.VideoMeta,
	videoID int64,
) *ad_v2.VideoInfo {
	videoType := "video"
	videoIDStr := strconv.FormatInt(videoID, 10)
	playlistInfo := videoMeta.PlayMedia

	video := &ad_v2.VideoInfo{
		Type:    &videoType,
		VideoID: &videoIDStr,
		URL:     videoMeta.CoverURL,
		Playlist: &ad_v2.PlayList{
			Hd: f.getVideoItem(ctx, playlistInfo["HD"], "hd"),
			Ld: f.getVideoItem(ctx, playlistInfo["LD"], "ld"),
			Sd: f.getVideoItem(ctx, playlistInfo["SD"], "sd"),
		},
		ShowMakerEntrance: typeconv.ToPointer(false),
	}
	if videoMeta.VideoMedia != nil {
		video.Height = videoMeta.VideoMedia.Height
		video.Width = videoMeta.VideoMedia.Width
		if videoMeta.VideoMedia.Duration != nil {

			video.Duration = typeconv.ToPointer(int64(math.Floor(*videoMeta.VideoMedia.Duration)))
		}
	}
	if video.Playlist.Sd == nil || video.Playlist.Ld == nil || video.Playlist.Hd == nil {
		return nil
	}
	return video
}

func (f *FillResponseLogic) getVideoItem(
	ctx context.Context,
	videoSource *video_board_thrift.PlayMedia,
	listType string,
) *ad_v2.VideoItem {
	if videoSource == nil {
		log.Errorf(ctx, "cache getVideoItem: get [%s] PlayMedia is nil", listType)
		return nil
	}
	video := &ad_v2.VideoItem{
		URL:     videoSource.PlayURL,
		Height:  videoSource.Height,
		Width:   videoSource.Width,
		Format:  videoSource.Format,
		Quality: &listType,
		Size:    videoSource.Size,
	}
	if videoSource.Fps != nil {
		video.Fps = typeconv.ToPointer(int64(math.Floor(*videoSource.Fps)))
	}
	if videoSource.Duration != nil {
		video.Duration = typeconv.ToPointer(int64(math.Floor(*videoSource.Duration)))
	}
	if videoSource.Bitrate != nil {
		video.Bitrate = typeconv.ToPointer(int64(math.Floor(*videoSource.Bitrate)))
	}
	return video
}

func (f *FillResponseLogic) constructProtoInfo(
	ctx context.Context,
	item *model.FrameItem,
) *ad_v2.ProtoInfo {
	switch plutusModel.GetCreativeInfo(ctx, item).ContentType {
	case creativedb.ContentTypeArticle, creativedb.ContentTypeAnswer:
		return f.constructArticleOrAnswerProtoInfo(ctx, item)
	default:
		return f.constructDefaultProtoInfo(ctx, item)
	}
}

func (f *FillResponseLogic) constructArticleOrAnswerProtoInfo(
	ctx context.Context,
	item *model.FrameItem,
) *ad_v2.ProtoInfo {
	protoInfo := ad_v2.NewProtoInfo()
	protoInfo.ContentType = plutusModel.GetCreativeInfo(ctx, item).ContentType

	if showNum := plutusModel.GetShowNumInfo(ctx, item); showNum != nil {
		protoInfo.CommentNum = typeconv.ToPointer(showNum.CommentNum)
		protoInfo.VoteupNum = typeconv.ToPointer(showNum.VoteUpNum)
	}
	return protoInfo
}

func (f *FillResponseLogic) constructDefaultProtoInfo(
	ctx context.Context,
	item *model.FrameItem,
) *ad_v2.ProtoInfo {
	if plutusModel.GetCreativeInfo(ctx, item).ContentType != "" {
		return &ad_v2.ProtoInfo{
			ContentType: plutusModel.GetCreativeInfo(ctx, item).ContentType,
		}
	}
	return nil
}

func (f *FillResponseLogic) constructLiveInfo(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) *ad_v2.LiveInfo {
	return nil
}

func (f *FillResponseLogic) constructVerticalVideo(
	ctx context.Context,
	item *model.FrameItem,
) *ad_v2.VideoInfo {
	asset := plutusModel.GetCreativeInfo(ctx, item).AssetStruct
	if asset.VerticalVideo == nil || asset.VerticalVideo.ID == "" {
		return nil
	}

	return &ad_v2.VideoInfo{
		URL:     asset.VerticalVideo.ThumbImage,
		VideoID: &asset.VerticalVideo.ID,
	}
}

func (f *FillResponseLogic) constructClickAndCreate(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) (*string, *string) {
	var createTimeText *string

	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneAppFeed, modelZone.AdZoneAppCommentsCard:
		createTimeText = text.CreateTimeBy10(requestCtx.GetBizContext().Timestamp, plutusModel.GetCreativeInfo(ctx, item).CreativeCreateTime)
		return text.ClickNum(plutusModel.GetHistoryAllClick(ctx, item)), createTimeText
	case modelZone.AdZoneAppQuestionFeed:
		createTimeText = text.CreateTime(requestCtx.GetBizContext().Timestamp, plutusModel.GetCreativeInfo(ctx, item).CreativeCreateTime)
		return text.ClickNum(plutusModel.GetHistoryAllClick(ctx, item)), createTimeText
	default:
		return nil, nil
	}
}
