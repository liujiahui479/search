package extra

import (
	"context"
	"strconv"

	"github.com/chenyanchen/db"
	"github.com/google/uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type Builder struct {
	baseBuilder          *baseBuilder
	zoneBuilder          ZoneBuilderInterface
	trackGenerator       *track.Generator
	adTrackCallbackURIKV db.KV[string, string]
	videoViewAsClickTMKV db.KV[string, map[string]int64]
}

func NewBuilder(baseBuilder *baseBuilder, zoneBuilder ZoneBuilderInterface, trackGenerator *track.Generator,
	adTrackCallbackURIKV db.KV[string, string], videoViewAsClickTMKV db.KV[string, map[string]int64],
) *Builder {
	return &Builder{
		baseBuilder:          baseBuilder,
		zoneBuilder:          zoneBuilder,
		trackGenerator:       trackGenerator,
		adTrackCallbackURIKV: adTrackCallbackURIKV,
		videoViewAsClickTMKV: videoViewAsClickTMKV,
	}
}

func (b *Builder) BuildExtra(ctx context.Context, requestCtx *model.FrameRequestContext, param *BuilderParam) (*commonItem.ZplusExtraInfo, error) {
	item := zplusItem.ZplusItem2(param.Item.Pandora)

	sign := uuid.New().String()
	item.GetBusiness().Sign = sign
	urlQueryInfo := b.buildTrackURLQueryInfo(ctx, param)

	item.GetBusiness().TrackURLQueryInfo = urlQueryInfo

	edEncrypted := urlQueryInfo.ED.Encrypt()
	oTrack, iTrack, bidTrack, err := b.trackGenerator.GenerateBasicTrackURL(ctx, urlQueryInfo, edEncrypted)
	if err != nil {
		return nil, err
	}
	callbacScheme, err := b.adTrackCallbackURIKV.Get(ctx, adTrackCallbackSchemeConfKey)
	if err != nil {
		return nil, err
	}

	trackParam := &track.GenerateParam{
		RequestCtx:      param.RequestCtx,
		User:            param.User,
		Item:            item,
		MagaItem:        param.Item,
		BaseTrack:       param.BaseTrack,
		BootAdvertisrKV: param.BootAdvertisrKV,
		URLQueryInfo:    urlQueryInfo,
		SessionID:       param.SessionID,
		Index:           param.Index,
		OTrack:          oTrack,
		ITrack:          iTrack,
		BidTrack:        bidTrack,
		CallbacScheme:   callbacScheme,
		EDEncrypted:     edEncrypted,
	}
	extra := &commonItem.ZplusExtraInfo{
		ID:               strconv.FormatInt(urlQueryInfo.ED.CreativeID, 10),
		Sign:             sign,
		ViewTracks:       b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeView),
		ViewXTracks:      b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeViewX),
		ClickTracks:      b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeClick),
		DeliverXTracks:   b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDeliverX),
		ImpressionTracks: b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeImpression),
		ConversionTracks: b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeConversion),
		VideoTracks:      b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeVideo),
		CloseTracks:      b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeClose),
		EndPointTrack:    b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeEndpoint)[0],
		Parameters:       b.trackGenerator.GetParameters(ctx, trackParam),
		IsCard:           b.isCard(param.RequestCtx.GetBizContext().ZoneID),
		ViewAsClickTm:    b.getVideoViewAsClickTM(ctx, strconv.FormatInt(param.Item.UserID, 10)),
		DebugTracks:      b.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDebug),
	}

	if b.zoneBuilder != nil {
		b.zoneBuilder.handlePersonalExtra(ctx, trackParam, extra)
	}
	return extra, nil
}

func (b *Builder) buildTrackURLQueryInfo(ctx context.Context, param *BuilderParam) *model2.TrackURLQueryInfo {
	urlQueryInfo := &model2.TrackURLQueryInfo{ED: &model2.EncryptParam{}}

	b.baseBuilder.buildTrackURLCommonQueryInfo(ctx, param, urlQueryInfo)

	if b.zoneBuilder != nil {
		b.zoneBuilder.buildTrackURLQueryInfo(ctx, param, urlQueryInfo)
	}

	return urlQueryInfo
}

func (b *Builder) isCard(zoneID int64) bool {
	if zoneID == zone.AdZoneArticle || zoneID == zone.AdZoneAnswer || zoneID == zone.AdZoneVideo {
		return false
	} else {
		return true
	}
}

func (b *Builder) getVideoViewAsClickTM(ctx context.Context, advertiserID string) int64 {
	conf, err := b.videoViewAsClickTMKV.Get(ctx, videoViewAsClickTMKey)
	if conf == nil || err != nil {
		return defaultVideoViewAsClickTM
	}

	if v, ok := conf[advertiserID]; ok {
		return v
	}
	return defaultVideoViewAsClickTM
}
