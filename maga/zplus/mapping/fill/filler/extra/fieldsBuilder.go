package extra

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/track"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/logger"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"

	"github.com/google/uuid"

	commonItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

type FieldsBuilder struct {
	trackGenerator       *track.Generator
	adTrackCallbackURIKV db.KV[string, string]
	videoViewAsClickTMKV db.KV[string, map[string]int64]
	logApolloKV          db.KV[string, map[string]map[string]string]
	debugImpression      bool
	*ExtraApollKey
}

func NewFieldsBuilder(
	trackGenerator *track.Generator,
	adTrackCallbackURIKV db.KV[string, string],
	videoViewAsClickTMKV db.KV[string, map[string]int64],
	logApolloKV db.KV[string, map[string]map[string]string],
	debugImpression bool, extraKeys *ExtraApollKey,
) *FieldsBuilder {
	return &FieldsBuilder{
		trackGenerator:       trackGenerator,
		adTrackCallbackURIKV: adTrackCallbackURIKV,
		videoViewAsClickTMKV: videoViewAsClickTMKV,
		logApolloKV:          logApolloKV,
		debugImpression:      debugImpression,
		ExtraApollKey:        extraKeys,
	}
}

func (f *FieldsBuilder) BuildExtra(ctx context.Context, requestCtx *model.FrameRequestContext, param *BuilderParam) (*commonItem.ZplusExtraInfo, error) {
	sign := uuid.New().String()
	item := zplusItem.ZplusItem2(param.Item.Pandora)
	item.GetBusiness().Sign = sign

	edEncrypted := f.edEncryptedString(ctx, param)
	nonEd := f.nonEncryptedString(ctx, requestCtx, param)
	oTrack, iTrack, bidTrack, err := f.trackGenerator.GenerateBasicTrackURLApollo(ctx, nonEd, edEncrypted)
	if err != nil {
		return nil, err
	}
	callbacScheme, err := f.adTrackCallbackURIKV.Get(ctx, adTrackCallbackSchemeConfKey)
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
		SessionID:       param.SessionID,
		Index:           param.Index,
		OTrack:          oTrack,
		ITrack:          iTrack,
		BidTrack:        bidTrack,
		CallbacScheme:   callbacScheme,
		EDEncrypted:     edEncrypted,
	}
	extra := &commonItem.ZplusExtraInfo{
		ID:               strconv.FormatInt(param.Item.CreativeID, 10),
		Sign:             sign,
		IsCard:           f.isCard(param.RequestCtx.GetBizContext().ZoneID),
		ViewAsClickTm:    f.getVideoViewAsClickTM(ctx, strconv.FormatInt(param.Item.UserID, 10)),
		ViewTracks:       f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeView),
		ViewXTracks:      f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeViewX),
		ClickTracks:      f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeClick),
		DeliverXTracks:   f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDeliverX),
		ImpressionTracks: f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeImpression),
		ConversionTracks: f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeConversion),
		VideoTracks:      f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeVideo),
		CloseTracks:      f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeClose),
		EndPointTrack:    f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeEndpoint)[0],
		DebugTracks:      f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDebug),
		Parameters:       f.trackGenerator.GetParametersFields(ctx, trackParam),
	}

	if f.debugImpression {
		extra.ImpressionTracks = append(extra.ImpressionTracks, f.trackGenerator.GenerateTrackURL(ctx, trackParam, track.TrackTyeDebugImpression)[0])
	}
	return extra, nil
}

func mapToURL(m map[string]string) string {
	ret := ""
	if len(m) == 0 {
		return ret
	}
	for key, val := range m {
		ret += "&" + key + "=" + url.QueryEscape(val)
	}
	return ret[1:]
}

func XorEncrypt(origData []byte, pubkey []byte, crcLen int) ([]byte, error) {
	elen := len(pubkey)
	result := make([]byte, len(origData))

	for i, obyte := range origData {
		ebyte := pubkey[i%elen]
		result[i] = obyte ^ ebyte
	}

	sign := md5.New()
	if _, err := sign.Write(origData); err != nil {
		return nil, err
	}
	signmd5 := sign.Sum(nil)[0:crcLen]

	result = append(result, signmd5...)

	return result, nil
}

func (f *FieldsBuilder) edEncryptedString(ctx context.Context, param *BuilderParam) string {
	edFieldMap := f.getApolloLogField(ctx, param, f.CommonEdApollofKey)
	zoneEdField := f.getApolloLogField(ctx, param, f.ZoneEdApolloKey)

	for k, v := range zoneEdField {
		edFieldMap[k] = v
	}
	edURL := mapToURL(edFieldMap)

	CRCLen := 8
	en, err := XorEncrypt([]byte(edURL), []byte("kE9J8CZ@N%Rg1PL0"), CRCLen)
	if err != nil {
		log.Errorf(ctx, "edEncryptedString: %v", err)
	}
	return base64.URLEncoding.EncodeToString(en)
}

func (f *FieldsBuilder) nonEncryptedString(ctx context.Context, requestCtx *model.FrameRequestContext, param *BuilderParam) string {
	trackMap := f.getApolloLogField(ctx, param, f.CommonTrackApolloKey)
	zoneTrackField := f.getApolloLogField(ctx, param, f.ZoneTrackApolloKey)

	for k, v := range zoneTrackField {
		trackMap[k] = v
	}

	trackURL := mapToURL(trackMap)

	us, err := url.QueryUnescape(trackURL)
	if err != nil {
		us = trackURL
	}
	return us
}

func (f *FieldsBuilder) getApolloLogField(ctx context.Context, param *BuilderParam, key string) map[string]string {
	edMap := make(map[string]string, 0)

	if key == "" {
		return edMap
	}
	fieldsPath, err := f.logApolloKV.Get(ctx, key)
	if fieldsPath == nil || err != nil {
		return edMap
	}

	contextCache := logger.NewContextCache(param.RequestCtx)
	userCache := logger.NewUserCache(param.User)
	itemCache := logger.NewBizItemCache(param.Item)

	logger.ContextBuildString(contextCache, fieldsPath, edMap)
	logger.UserBuildString(userCache, fieldsPath, edMap)
	logger.ItemBuildString(itemCache, fieldsPath, edMap)

	return edMap
}

func (f *FieldsBuilder) isCard(zoneID int64) bool {
	if zoneID == zone.AdZoneArticle || zoneID == zone.AdZoneAnswer || zoneID == zone.AdZoneVideo {
		return false
	} else {
		return true
	}
}

func (f *FieldsBuilder) getVideoViewAsClickTM(ctx context.Context, advertiserID string) int64 {
	conf, err := f.videoViewAsClickTMKV.Get(ctx, videoViewAsClickTMKey)
	if conf == nil || err != nil {
		return defaultVideoViewAsClickTM
	}

	if v, ok := conf[advertiserID]; ok {
		return v
	}
	return defaultVideoViewAsClickTM
}
