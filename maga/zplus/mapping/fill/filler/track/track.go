package track

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/url"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type Generator struct {
	logURIKV, logHaProxyURIKV, bidURIKV, plutusCallbackURLKV db.KV[string, string]
}

func NewGenerator(logURIKV, logHaProxyURIKV, bidURIKV, plutusCallbackURLKV db.KV[string, string]) *Generator {
	return &Generator{
		logURIKV:            logURIKV,
		logHaProxyURIKV:     logHaProxyURIKV,
		bidURIKV:            bidURIKV,
		plutusCallbackURLKV: plutusCallbackURLKV,
	}
}

func (g *Generator) GenerateTrackURL(ctx context.Context, param *GenerateParam, trackType int) []string {
	callbacScheme := param.CallbacScheme
	edEncrypted := param.EDEncrypted
	oTrack := param.OTrack
	iTrack := param.ITrack
	bidTrack := param.BidTrack

	isBenchTest := g.isBenchTest(param.RequestCtx.GetBizContext().Headers)
	switch trackType {
	case TrackTyeView:
		return g.generateViewTracks(ctx, param, callbacScheme, edEncrypted, oTrack)
	case TrackTyeViewX:
		return g.generateViewXTracks(ctx, param, callbacScheme, edEncrypted, oTrack)
	case TrackTyeClick:
		return g.generateClickTracks(ctx, param, callbacScheme, edEncrypted, oTrack)
	case TrackTyeDeliverX:
		return g.generateDeliverXTracks(iTrack, isBenchTest)
	case TrackTyeImpression:
		return g.generateImpressionTracks(oTrack)
	case TrackTyeConversion:
		return g.generateConversionTracks(oTrack)
	case TrackTyeVideo:
		return g.generateVideoTracks(oTrack)
	case TrackTyeClose:
		return g.generateCloseTracks(oTrack)
	case TrackTyeEndpoint:
		return []string{g.generateEndPointTracks(bidTrack, isBenchTest)}
	case TrackTyeDebugImpression:
		return g.generateDebugImpressionTracks(oTrack)
	case TrackTyeDebug:
		return []string{g.getDebugURL(oTrack)}
	default:
		log.Errorf(ctx, "unknown track type: %d", trackType)
		return nil
	}
}

func (g *Generator) GenerateBasicTrackURL(ctx context.Context, urlQueryInfo *model2.TrackURLQueryInfo, edEncrypted string) (oTrack string, iTrack string, bidTrack string, err error) {
	strURLQueryInfo := urlQueryInfo.ToURLString()
	urlParam := fmt.Sprintf("%s&ed=%s&at=", strURLQueryInfo, edEncrypted)

	logURI, _ := g.logURIKV.Get(ctx, adTrackLogURIKey)
	haProxyURI, _ := g.logHaProxyURIKV.Get(ctx, adTrackHaProxyLogURIKey)
	bidURI, _ := g.bidURIKV.Get(ctx, adTrackBidLogURIKey)
	if logURI == "" || haProxyURI == "" || bidURI == "" {
		return "", "", "", errors.New("generate track url err")
	}
	return fmt.Sprintf("%s%s", logURI, urlParam), fmt.Sprintf("%s%s", haProxyURI, urlParam), fmt.Sprintf("%s%s", bidURI, urlParam), nil
}

func (g *Generator) GenerateBasicTrackURLApollo(ctx context.Context, nonEd string, edEncrypted string) (oTrack string, iTrack string, bidTrack string, err error) {
	urlParam := fmt.Sprintf("%s&ed=%s&at=", nonEd, edEncrypted)

	logURI, _ := g.logURIKV.Get(ctx, adTrackLogURIKey)
	haProxyURI, _ := g.logHaProxyURIKV.Get(ctx, adTrackHaProxyLogURIKey)
	bidURI, _ := g.bidURIKV.Get(ctx, adTrackBidLogURIKey)
	if logURI == "" || haProxyURI == "" || bidURI == "" {
		return "", "", "", errors.New("generate track url err")
	}
	return fmt.Sprintf("%s%s", logURI, urlParam), fmt.Sprintf("%s%s", haProxyURI, urlParam), fmt.Sprintf("%s%s", bidURI, urlParam), nil
}

func (g *Generator) GetParameters(ctx context.Context, param *GenerateParam) string {
	baseTrack := param.BaseTrack
	if baseTrack == nil {
		baseTrack = &BaseTrackParam{}
	}
	ed := param.URLQueryInfo.ED
	plutusCallbackURL, _ := g.plutusCallbackURLKV.Get(ctx, plutusCallbackURLConfKey)
	segQuery := zplusContext.ZplusContext3(param.RequestCtx).Features.QueryInfo.Segments

	os := g.getFinalOS(baseTrack)
	imei := g.getFinalIMEI(baseTrack)
	idfa := g.getFinalIDFA(baseTrack)
	androidid := g.getFinalAndroidID(baseTrack)
	ip := g.getFinalUserIP(baseTrack)
	ua := url.QueryEscape(g.getFinalUserAgent(baseTrack))
	oaid := g.getFinalOAID(baseTrack)
	caid := url.QueryEscape(url.QueryEscape(g.getFinalCAIDMix(baseTrack)))

	return g.urlEncode(ed.CreativeID, ed.CtID, ed.AdZoneID, ed.AdID,
		ed.SessionID, ed.OcpxType, ed.OcpxPrice, ed.DynamicTitleID,
		ed.CampID, "zhi_plus", plutusCallbackURL, param.EDEncrypted, param.Item.GetBusiness().IsNative,
		strings.Join(segQuery, ","),
		ed.AdvertiserID,
		ed.ContentID,
		ed.ContentType,
		os,
		imei,
		idfa,
		androidid,
		ip,
		ua,
		oaid,
		caid,
	)
}

func (g *Generator) GetParametersFields(ctx context.Context, param *GenerateParam) string {
	baseTrack := param.BaseTrack
	if baseTrack == nil {
		baseTrack = &BaseTrackParam{}
	}
	item := param.Item
	creativeID := param.MagaItem.CreativeID
	ctID := item.Creative.GetCtID()
	adZoneID := param.RequestCtx.GetBizContext().ZoneID
	adID := item.Promotion.AdID
	sessionID := param.SessionID

	ocpxType := item.GetBusiness().DeliverLogInfo.OcpxType
	ocpxPrice := item.GetBusiness().DeliverLogInfo.OcpcConversionPrice
	dynamicTitleID := item.GetBusiness().DeliverLogInfo.DynamicTitleID
	campID := item.Promotion.CampID
	advertiserID := item.Promotion.AdvertiserID
	contentID := item.Creative.ContentID
	contentType := item.Creative.ContentType
	plutusCallbackURL, _ := g.plutusCallbackURLKV.Get(ctx, plutusCallbackURLConfKey)
	segQuery := g.truncateSegQuery(zplusContext.ZplusContext2(param.RequestCtx.GetBizContext().Pandora).Features.QueryInfo.Segments)

	os := g.getFinalOS(baseTrack)
	imei := g.getFinalIMEI(baseTrack)
	idfa := g.getFinalIDFA(baseTrack)
	androidid := g.getFinalAndroidID(baseTrack)
	ip := g.getFinalUserIP(baseTrack)
	ua := url.QueryEscape(g.getFinalUserAgent(baseTrack))
	oaid := g.getFinalOAID(baseTrack)
	caid := url.QueryEscape(url.QueryEscape(g.getFinalCAIDMix(baseTrack)))

	return g.urlEncode(creativeID, ctID, adZoneID, adID,
		sessionID, ocpxType, ocpxPrice, dynamicTitleID,
		campID, "zhi_plus", plutusCallbackURL, param.EDEncrypted, item.GetBusiness().IsNative, strings.Join(segQuery, ","),
		advertiserID, contentID, contentType, os, imei, idfa, androidid, ip, ua, oaid, caid)
}

func (g *Generator) truncateSegQuery(segments []string) []string {
	var effectiveLen int
	commaLen := 1
	effectiveStr := make([]string, 0, len(segments))
	for _, seg := range segments {
		effectiveLen += len([]rune(seg))
		if effectiveLen <= maxSegQueryLen {
			effectiveStr = append(effectiveStr, seg)
			effectiveLen += commaLen
		} else {
			break
		}
	}

	return effectiveStr
}

func (g *Generator) urlEncode(cid, ccid, zoneid, aid, sid, ocpxs, ocpxp, cdti, campaignID, adsource, path, ed, isNative, segQuery, advertiserID, contentID, contentType, os, imei, idfa, androidid, ip, ua, oaid, caid interface{}) string {
	params := url.Values{}
	plugcb := fmt.Sprintf("%vcid=%v&ccid=%v&zoneid=%v&adid=%v&sid=%v&adsource=%v&ocpxs=%v&ocpxp=%v&dynamictitle=%v&mixinfo=%v&campaignid=%v&cbed=%v&cmixid=%v&isnative=%v&seg=%v&advertiser_id=%v&content_id=%v&content_type=%v&creative=%v&caid=%v&os=%v&imei=%v&idfa=%v&androidid=%v&ip=%v&ua=%v&oaid=%v",
		path,
		cid,
		ccid,
		zoneid,
		aid,
		sid,
		adsource,
		ocpxs,
		ocpxp,
		cdti,
		MacroMixInfo,
		campaignID,
		ed,
		MacroCreativeMixID,
		isNative,
		segQuery,
		advertiserID,
		contentID,
		contentType,
		cid,
		caid,
		os,
		imei,
		idfa,
		androidid,
		ip,
		ua,
		oaid,
	)
	params.Add("plugcb", plugcb)
	return params.Encode()
}

func (g *Generator) generateViewTracks(
	ctx context.Context,
	param *GenerateParam,
	callbackScheme string,
	edEncrypted string,
	oTrack string,
) []string {
	thirdTracks := g.handleThirdTracks(ctx, param, callbackScheme, param.Item.Creative.ViewTracks, edEncrypted, TrackTyeView)
	return append(thirdTracks, fmt.Sprintf("%s%s", oTrack, EncryptView))
}

func (g *Generator) generateViewXTracks(
	ctx context.Context,
	param *GenerateParam,
	callbackScheme string,
	edEncrypted string,
	oTrack string,
) []string {
	urls := make([]string, 0, len(param.Item.Creative.ValidTracks))
	if g.isFillValidTracks(param.Item.Prediction.Ctr) {
		urls = g.handleThirdTracks(ctx, param, callbackScheme, param.Item.Creative.ValidTracks, edEncrypted, TrackTyeViewX)
		urls = append(urls, oTrack+EncryptValidTouch)
	}

	return append(urls, fmt.Sprintf("%s%s", oTrack, EncryptViewX))
}

func (g *Generator) generateClickTracks(
	ctx context.Context,
	param *GenerateParam,
	callbackScheme string,
	edEncrypted string,
	oTrack string,
) []string {
	thirdTracks := g.handleThirdTracks(ctx, param, callbackScheme, param.Item.Creative.ClickTracks, edEncrypted, TrackTyeClick)
	return append(thirdTracks, fmt.Sprintf("%s%s", oTrack, EncryptClick))
}

func (g *Generator) handleThirdTracks(
	ctx context.Context,
	param *GenerateParam,
	callbackScheme string,
	thirdTracks []string,
	edEncrypted string,
	trackType int,
) []string {
	resp := make([]string, 0, len(thirdTracks))
	for _, url := range thirdTracks {
		if url == "" {
			continue
		}

		if !strings.Contains(url, urlDefinitionPrefix) {
			resp = append(resp, url)
			continue
		}

		replacer := newTrackReplacer(param, edEncrypted, callbackScheme, trackType)
		trackURL := replacer.ReplaceThirdTrack(ctx, url, param.Item.Promotion)
		resp = append(resp, trackURL)
	}

	return resp
}

func (g *Generator) isFillValidTracks(ctr float64) bool {
	//nolint:gocritic
	if ctr <= validFillMinCtr {
		return rand.Float64() <= validFillMinRate
	} else if ctr >= validFillMaxCtr {
		return rand.Float64() <= validFillMaxRate
	} else {

		return rand.Float64() <= 1.25*ctr+0.25
	}
}

func (g *Generator) generateDeliverXTracks(iTrack string, isBenchTest bool) []string {
	if isBenchTest {
		return []string{iTrack + FtEncryptDeliverX}
	}
	return []string{iTrack + EncryptDeliverX}
}

func (g *Generator) isBenchTest(header map[string]string) bool {
	if v, ok := header["baggage-flow-tag"]; ok && v == "1" {
		return true
	}
	return false
}

func (g *Generator) generateImpressionTracks(oTrack string) []string {
	return []string{oTrack + EncryptImpression}
}

func (g *Generator) generateConversionTracks(oTrack string) []string {
	return []string{oTrack + EncryptConversion}
}

func (g *Generator) generateVideoTracks(oTrack string) []string {
	return []string{oTrack + EncryptVideoPlay}
}

func (g *Generator) generateCloseTracks(oTrack string) []string {
	return []string{oTrack + EncryptClose}
}

func (g *Generator) generateEndPointTracks(bidTrack string, isBenchTest bool) string {
	encryptFeedInfo := EncryptFeedInfo
	if isBenchTest {
		encryptFeedInfo = FtEncryptFeedInfo
	}
	return bidTrack + encryptFeedInfo + "&rki=__RANK__INFO__&fri=__FILTER__INFO__&fin=1"
}

func (g *Generator) generateDebugImpressionTracks(oTrack string) []string {
	debugURL := g.getDebugURL(oTrack)
	return []string{fmt.Sprintf("%s&dat=debug_beforefesend", debugURL)}
}

func (g *Generator) getDebugURL(oTrack string) string {
	return fmt.Sprintf("%s%s", oTrack, EncryptDebugImpression)
}

func (g *Generator) getFinalOS(bt *BaseTrackParam) string {
	if bt == nil {
		return "3"
	}
	switch bt.Platform {
	case zplusUser.OsIOS:
		return "1"
	case zplusUser.OsAndroid:
		return "0"
	default:
		if bt.UserEquipmentInfo == nil {
			return "3"
		}
		if bt.UserEquipmentInfo.Os == modelContext.PlatformIOSStr {
			return "1"
		} else if bt.UserEquipmentInfo.Os == modelContext.PlatformAndroidStr {
			return "0"
		} else {
			return "3"
		}
	}
}

func (g *Generator) getFinalIMEI(bt *BaseTrackParam) string {
	imei := bt.IMEI
	if imei == "" && bt.UserEquipmentInfo != nil {
		return bt.UserEquipmentInfo.Imei
	}
	return imei
}

func (g *Generator) getFinalAndroidID(bt *BaseTrackParam) string {
	androidid := bt.AndroidID
	if androidid == "" && bt.UserEquipmentInfo != nil {
		return bt.UserEquipmentInfo.AndroidID
	}
	return androidid
}

func (g *Generator) getFinalIDFA(bt *BaseTrackParam) string {
	idfa := bt.IDFA
	if idfa == "" && bt.UserEquipmentInfo != nil {
		return bt.UserEquipmentInfo.Idfa
	}
	return idfa
}

func (g *Generator) getFinalOAID(bt *BaseTrackParam) string {
	oaid := bt.OAID
	if oaid == "" && bt.UserEquipmentInfo != nil {
		return bt.UserEquipmentInfo.Oaid
	}
	return oaid
}

func (g *Generator) getFinalUserIP(bt *BaseTrackParam) string {
	return bt.UserIP
}

func (g *Generator) getFinalUserAgent(bt *BaseTrackParam) string {
	return bt.UserAgent
}

func (g *Generator) getFinalCAIDMix(bt *BaseTrackParam) string {
	if bt.CAID == "" && bt.CAID2 == "" && bt.UserEquipmentInfo != nil {
		return fmt.Sprintf("[{\"version\":\"%s\"},{\"version2\":\"%s\"}]", bt.UserEquipmentInfo.Caid, bt.UserEquipmentInfo.Caid2)
	}
	return fmt.Sprintf("[{\"version\":\"%s\"},{\"version2\":\"%s\"}]", bt.CAID, bt.CAID2)
}
