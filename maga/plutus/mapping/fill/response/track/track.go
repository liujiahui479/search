package track

import (
	"context"
	"encoding/base64"
	"fmt"
	"math/rand"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	uuid "github.com/satori/go.uuid"
	"github.com/spf13/cast"
)

type Generator struct {
	TrackBaseURL     string
	DeliverXTrackURL string
	CallbackURL      string
	s2STrackConf     *S2STrackConfig
	ray              *tokendb.MysqlKV
}

func NewGenerator(config map[string]string, tokenKV *tokendb.MysqlKV) *Generator {
	return &Generator{
		TrackBaseURL:     config["trackBaseURL"],
		DeliverXTrackURL: config["deliverXTrackURL"],
		CallbackURL:      config["callbackURL"],
		ray:              tokenKV,
	}
}

func (g *Generator) getPriority(elevatePriority int64, zoneID int64) int64 {
	if elevatePriority == 1 {
		return 91
	}
	if elevatePriority == -1 {
		return 1
	}
	if zoneID == modelZone.AdZoneAppLaunch {
		return 60
	}
	return 50
}

func (g *Generator) BaseMap(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, index int) map[string]string {
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)
	indexAd := pandoraItem.IndexAd
	bizCtx := requestCtx.GetBizContext()
	elevatePriority := plutusModel.GetElevatePriority(pandoraItem.Suggestion)
	var bottom string
	if *elevatePriority == -1 {
		bottom = "1"
	}

	return map[string]string{
		"at":      "",
		"si":      plutusModel.GetDeliverID(ctx, item),
		"az":      cast.ToString(requestCtx.GetBizContext().ZoneID),
		"aid":     cast.ToString(plutusModel.GetAdID(ctx, item)),
		"pi":      cast.ToString(plutusModel.GetCampaignID(ctx, item)),
		"ci":      cast.ToString(plutusModel.GetCreativeID(ctx, item)),
		"ct":      cast.ToString(plutusModel.GetBidType(ctx, item)),
		"co":      cast.ToString(plutusModel.GetPrice(ctx, item)),
		"bp":      cast.ToString(plutusModel.GetBidPrice(ctx, item)),
		"lu":      cast.ToString(plutusModel.GetMemberID(ctx, user)),
		"uuid":    cast.ToString(indexAd.GetProductUUID()),
		"ar":      cast.ToString(plutusModel.GetCtr(ctx, item)),
		"nt":      cast.ToString(user.GetBizUser().DeviceInfo.Network),
		"tu":      g.targetURL(ctx, requestCtx, item),
		"ut":      cast.ToString(plutusModel.GetUserTrackID(ctx, user)),
		"pf":      cast.ToString(requestCtx.GetBizContext().PlatformType),
		"xs":      requestCtx.GetBizContext().Sugar,
		"ui":      requestCtx.GetBizContext().UserIP,
		"uiv4":    requestCtx.GetBizContext().UserIPV4,
		"ts":      cast.ToString(requestCtx.GetBizContext().Timestamp.Unix()),
		"za":      g.appZA(ctx, requestCtx),
		"cv":      requestCtx.GetBizContext().ClientVersion,
		"pdi":     cast.ToString(indexAd.GetProductUID()),
		"idi":     cast.ToString(indexAd.GetIndustryID()),
		"au":      cast.ToString(plutusModel.GetUserID(ctx, item)),
		"lt":      g.landingURLToken(ctx, item),
		"sku":     g.skuID(ctx, item),
		"cl":      g.commodityLibray(ctx, item),
		"ch":      cast.ToString(requestCtx.GetBizContext().ChannelID),
		"pai":     cast.ToString(indexAd.GetAdParentID()),
		"zsi":     cast.ToString(pandoraCtx.ZmSessionID),
		"tso":     cast.ToString(indexAd.GetTrafficSource()),
		"cp":      cast.ToString(indexAd.GetConversionPrice()),
		"ocs":     cast.ToString(plutusModel.GetOcpcStatus(ctx, item)),
		"ocg":     cast.ToString(indexAd.GetOcpcGoal()),
		"mcr":     cast.ToString(plutusModel.GetModelConvRate(ctx, item)),
		"di":      "tower",
		"aic":     g.userControlStatus(indexAd.UserControlStatus),
		"tzi":     requestCtx.GetBizContext().Headers["zone_id"],
		"pn":      indexAd.GetProductName(),
		"re":      cast.ToString(pandoraItem.EcpmScore),
		"rcr":     cast.ToString(pandoraItem.RankConvRate),
		"bf":      g.getBudgetFactor(item),
		"s":       uuid.NewV4().String(),
		"oaid":    user.GetBizUser().DeviceInfo.OAID,
		"om":      user.GetBizUser().DeviceInfo.OAIDMd5,
		"imei":    user.GetBizUser().DeviceInfo.IMEI,
		"idfa":    user.GetBizUser().DeviceInfo.IDFA,
		"im":      user.GetBizUser().DeviceInfo.IDFAMd5,
		"caid":    g.getCAID(user.GetBizUser().DeviceInfo, 0),
		"caid2":   g.getCAID(user.GetBizUser().DeviceInfo, 1),
		"bdid":    bizCtx.BundleID,
		"pkg":     g.qaPackage(item),
		"oneid":   cast.ToString(pandoraUser.OneID),
		"tt":      pandoraItem.IndexAd.GetTargetType(),
		"qpw":     cast.ToString(pandoraItem.QuickPriceWeight),
		"qpt":     cast.ToString(pandoraItem.QuickPriceTraffic),
		"qptt":    pandoraItem.QuickPriceTrafficType,
		"qpce":    pandoraItem.QuickPriceCTRExpGroup,
		"qetl":    cast.ToString(pandoraCtx.EcpmThresholdLevel),
		"qctdt":   pandoraItem.CtrQuickDefaultType,
		"qcvdt":   pandoraItem.CvrQuickDefaultType,
		"qmag":    plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID,
		"qmcvrag": plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID,
		"qmlag":   plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ModelLaunchExpID,
		"qmls":    cast.ToString(pandoraItem.ModelLaunchScore),
		"mft":     user.GetBizUser().DeviceInfo.Brand,
		"dm":      user.GetBizUser().DeviceInfo.Model,
		"rs":      cast.ToString(pandoraItem.RelationScore),
		"cht":     cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType),
		"atp":     cast.ToString(requestCtx.GetBizContext().AppType),
		"ft":      cast.ToString(pandoraCtx.FrequencyType),
		"lo":      requestCtx.GetBizContext().Location,
		"bn":      cast.ToString(requestCtx.GetBizContext().UserBrushNum),
		"st":      cast.ToString(pandoraCtx.StartType),
		"pty":     cast.ToString(g.getPriority(*elevatePriority, requestCtx.GetBizContext().ZoneID)),
		"btm":     bottom,
		"ri":      g.pvid(requestCtx, index),
		"rui":     requestCtx.GetBizContext().PVID,
		"mctr":    cast.ToString(pandoraItem.ModelCTR),
		"mcvr":    cast.ToString(pandoraItem.ModelCVR),
		"rctr":    cast.ToString(pandoraItem.Ctr),
		"rcvr":    cast.ToString(pandoraItem.RankCVR),
		"anis":    cast.ToString(pandoraItem.AnimateStyleType),
		"rtm":     g.getRetentionMark(item),
		"rc":      cast.ToString(pandoraItem.RewardCount),
		"bt":      pandoraItem.IndexAd.GetBusinessType(),
		"cbr":     g.getCostBearer(item),
		"dcp":     g.getDeepConversionPrice(item),
		"cri":     requestCtx.GetBizContext().Headers["channel_request_id"],
	}
}

func (g *Generator) getRetentionMark(item *model.FrameItem) string {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).NewInstallRetarget.Mark {
		return "2"
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
		return "1"
	}
	return ""
}

func (g *Generator) getCostBearer(item *model.FrameItem) string {
	cfg := plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Config
	if cfg == nil {
		return ""
	}

	switch cfg.CostBearer {
	case xgconfig.CostBearerPlatform:
		return "1"
	case xgconfig.CostBearerCustomer:
		return "2"
	default:
		return ""
	}
}

func (g *Generator) getCAID(deviceInfo *modelUser.DeviceInfo, index int) string {
	if len(deviceInfo.CAIDs) > index {
		return deviceInfo.CAIDs[index].String()
	}
	return ""
}

func (g *Generator) getBudgetFactor(item *model.FrameItem) string {
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).AlgFactors["BudgetFactor"]
}

func (g *Generator) qaPackage(item *model.FrameItem) string {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		return pandoraItem.CreativeInfo.ApkName
	}
	return ""
}

func (g *Generator) pvid(requestCtx *model.FrameRequestContext, n int) string {
	pvids := requestCtx.GetBizContext().PVIDs
	if len(pvids) <= n {
		return requestCtx.GetBizContext().PVID
	}
	return pvids[n]
}

func (g *Generator) userControlStatus(userControlStatus *int64) string {
	if userControlStatus != nil {
		return cast.ToString(*userControlStatus)
	}
	return ""
}

func (g *Generator) targetURL(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) string {

	if zone.IsZhiMengZone(requestCtx.GetBizContext().ZoneID) {
		return ""
	}
	tu := plutusModel.GetCreativeInfo(ctx, item).LandingURL
	if tu == "" {
		return tu
	}
	return url.QueryEscape(tu)
}

func (g *Generator) appZA(_ context.Context, requestCtx *model.FrameRequestContext) string {
	if requestCtx.GetBizContext().AppZa != "" {
		return base64.URLEncoding.EncodeToString([]byte(requestCtx.GetBizContext().AppZa))
	}
	return ""
}

func (g *Generator) landingURLToken(
	ctx context.Context,
	item *model.FrameItem,
) string {
	if canvasData := plutusModel.GetCreativeInfo(ctx, item).CanvasData; canvasData == nil ||
		canvasData.CanvasLanding == nil ||
		canvasData.CanvasLanding.CanvasToken == "" {
		return ""
	} else {
		return canvasData.CanvasLanding.CanvasToken
	}
}

func (g *Generator) skuID(
	ctx context.Context,
	item *model.FrameItem,
) string {
	if sku := plutusModel.GetSkuObj(ctx, item); sku != nil {
		return cast.ToString(sku.ID)
	}
	return ""
}

func (g *Generator) commodityLibray(
	ctx context.Context,
	item *model.FrameItem,
) string {
	if sku := plutusModel.GetSkuObj(ctx, item); sku != nil {
		return cast.ToString(sku.CommodityLibray)
	}
	return ""
}

func (g *Generator) generate(ctx context.Context, actionType int64, baseMap map[string]string) string {
	data := copyMap(baseMap)
	at := cast.ToString(actionType)
	data["at"] = at
	data["t"] = at
	setEncrytData(ctx, data)
	first := true
	logmsg := g.getTrackBaseURL(actionType)
	for key, value := range data {
		if value != "" {
			if first {
				logmsg += key + "=" + url.QueryEscape(value)
				first = false
			} else {
				logmsg += "&" + key + "=" + url.QueryEscape(value)
			}
		}
	}

	return logmsg
}

func (g *Generator) getTrackBaseURL(actionType int64) string {
	if actionType == plutusModel.ActionTypeDeliverX || actionType == plutusModel.ActionTypeDeliver {
		return g.DeliverXTrackURL
	}
	return g.TrackBaseURL
}

func (g *Generator) Impression(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, baseMap map[string]string,
) []string {
	var tracks []string
	third := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.C2SImpTracks
	if !g.isMovethirdTrackToViewTracks(ctx, requestCtx) {
		tracks = make([]string, 0, len(third)+1)
		for _, url := range third {
			tracks = append(tracks, g.replaceThirdTrack(ctx, requestCtx, user, item, url, ReplaceTypeImpression))
		}
	} else {
		tracks = make([]string, 0, 1)
	}
	return append(tracks, g.generate(ctx, plutusModel.ActionTypeImpression, baseMap))
}

func (g *Generator) Click(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	baseMap map[string]string,
) []string {
	third := plutusModel.GetCreativeInfo(ctx, item).C2SClickTracks
	tracks := make([]string, 0, len(third)+1)
	for _, url := range third {
		tracks = append(tracks, g.replaceThirdTrack(ctx, requestCtx, user, item, url, ReplaceTypeClick))
	}
	return append(tracks, g.generate(ctx, plutusModel.ActionTypeClick, baseMap))
}

func (g *Generator) Conversion(
	ctx context.Context,
	baseMap map[string]string,
) []string {
	tracks := []string{g.generate(ctx, plutusModel.ActionTypeConversion, baseMap)}
	return tracks
}

func (g *Generator) ConversionTrackJS(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	track []string,
) []string {
	conversionJS := g.getConversionScript(ctx, requestCtx, item)
	if conversionJS == nil || *conversionJS == "" || len(track) == 0 {
		return nil
	}
	return []string{strings.Replace(*conversionJS, "__PLACEHOLDER_CODE__", track[0], 1)}
}

func (g *Generator) View(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, baseMap map[string]string,
) []string {
	var tracks []string
	third := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.C2SImpTracks
	if g.isMovethirdTrackToViewTracks(ctx, requestCtx) {
		tracks = make([]string, 0, len(third)+1)
		for _, url := range third {
			tracks = append(tracks, g.replaceThirdTrack(ctx, requestCtx, user, item, url, ReplaceTypeView))
		}
	} else {
		tracks = make([]string, 0, 1)
	}
	return append(tracks, g.generate(ctx, plutusModel.ActionTypeView, baseMap))
}

func (g *Generator) ViewX(
	ctx context.Context,
	baseMap map[string]string,
) []string {
	return []string{g.generate(ctx, plutusModel.ActionTypeViewX, baseMap)}
}

func (g *Generator) DeliverX(ctx context.Context, zoneID int64, baseMap map[string]string) []string {
	track := g.generate(ctx, plutusModel.ActionTypeDeliverX, baseMap)
	if zoneID == modelZone.AdZoneZoca {
		track = fmt.Sprintf("%s&dwp=__DREAM_WIN_PRICE__", track)
	}
	return []string{track}
}

func (g *Generator) Deliver(ctx context.Context, baseMap map[string]string) []string {
	tracks := []string{g.generate(ctx, plutusModel.ActionTypeDeliver, baseMap)}
	return tracks
}

func (g *Generator) Close(
	ctx context.Context,
	baseMap map[string]string,
) []string {
	tracks := []string{g.generate(ctx, plutusModel.ActionTypeClose, baseMap)}
	return tracks
}

func (g *Generator) RevertClose(
	ctx context.Context,
	baseMap map[string]string,
) *string {
	ret := g.generate(ctx, plutusModel.ActionTypeRevertClose, baseMap)
	return &ret
}

func (g *Generator) Video(
	ctx context.Context,
	item *model.FrameItem,
	baseMap map[string]string,
) []string {
	if !creativedb.IsVideoLaunch(plutusModel.GetIndexCreative(ctx, item).GetTemplateName()) {
		return nil
	}
	return []string{g.generate(ctx, plutusModel.ActionTypeVideoPlay, baseMap)}
}

func (g *Generator) Debug(
	ctx context.Context,
	baseMap map[string]string,
) []string {
	return []string{g.generate(ctx, plutusModel.ActionTypeDebug, baseMap)}
}

func (g *Generator) Callback(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) string {
	return g.replaceThirdTrack(ctx, requestCtx, user, item, g.callbackURL(ctx, requestCtx, user, item), ReplaceTypeCallback)
}

func (g *Generator) ExtraConversion(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) (ret map[string][]string) {
	ret = make(map[string][]string, 1)
	ret[CallbackKeyInExtraConversionTracks] = []string{g.Callback(ctx, requestCtx, user, item)}
	return ret
}

func (g *Generator) AdV2ExtraConversion(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	videoTracks []string,
) (ret map[string][]string) {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppBlackVideo && len(videoTracks) != 0 {
		etKeys := ExtraConversionTracksKeyAndET()
		ret = make(map[string][]string, len(etKeys)*len(videoTracks)+1)
		for key, et := range etKeys {
			tracks := make([]string, 0, len(videoTracks))
			for _, track := range videoTracks {
				tracks = append(tracks, track+"&et="+et)
			}
			ret[key] = tracks
		}
	} else {
		ret = make(map[string][]string, 1)
	}
	ret[CallbackKeyInExtraConversionTracks] = []string{g.Callback(ctx, requestCtx, user, item)}
	return ret
}

func (g *Generator) LandingURL(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	landingURL string,
) string {
	if landingURL == "" {
		return ""
	}
	landingURL = g.replaceThirdTrack(ctx, requestCtx, user, item, landingURL, ReplaceTypeLandingURL)
	if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeArticle || plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeNative {
		if strings.ContainsRune(landingURL, '?') {
			landingURL += "&plugcb=" + url.QueryEscape(g.Callback(ctx, requestCtx, user, item))
		} else {
			landingURL += "?plugcb=" + url.QueryEscape(g.Callback(ctx, requestCtx, user, item))
		}
	}
	landingURL = g.landingSPU(ctx, requestCtx, item, landingURL)
	return landingURL
}

func (g *Generator) landingSPU(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	landingURL string,
) string {
	spu := url.Values{}
	spu.Set("si", requestCtx.GetBizContext().PVID)
	spu.Set("zid", cast.ToString(requestCtx.GetBizContext().ZoneID))
	spu.Set("ts", cast.ToString(requestCtx.GetBizContext().Timestamp.Unix()))
	spu.Set("ci", cast.ToString(plutusModel.GetCreativeID(ctx, item)))
	spu.Set("biz", "0")
	if strings.ContainsRune(landingURL, '?') {
		landingURL += "&spu=" + url.QueryEscape(spu.Encode())
	} else {
		landingURL += "?spu=" + url.QueryEscape(spu.Encode())
	}
	return landingURL
}

func (g *Generator) DeepURL(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, url string) string {
	if url == "" {
		return url
	}
	return g.replaceThirdTrack(ctx, requestCtx, user, item, url, ReplaceTypeDeepURL)
}

func (g *Generator) ViewAsClick(view, click []string, flag *int64) []string {
	if flag != nil && *flag == 1 {
		views := make([]string, 0, len(view)+len(click))
		views = append(views, view...)
		for _, url := range click {
			if strings.HasPrefix(url, g.TrackBaseURL) {
				url += "&et=view_as_click"
			}
			views = append(views, url)
		}
		return views
	}
	return view
}

func (g *Generator) ImpAsView(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	imps []string,
	views []string,
	viewxs []string,
) []string {

	if plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeCPM && plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeOCPM {
		return imps
	}

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() != creativedb.TargetTypeAndroid && plutusModel.GetIndexAd(ctx, item).GetTargetType() != creativedb.TargetTypeIOS {
		return imps
	}

	addView := false
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppFeed && requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		if plutusModel.GetBidType(ctx, item) == plutusModel.BidTypeOCPM {
			addView = plutusModel.GetRankConvRate(ctx, item) >= impressionRankConvRate
		} else if plutusModel.GetBidType(ctx, item) == plutusModel.BidTypeCPM {
			addView = rand.Intn(randBase) < impressionCPMPercent
		}
	}

	if addView {
		imps = g.addViewToImp(imps, views)
		imps = g.addViewToImp(imps, viewxs)
	}
	return imps
}

func (g *Generator) addViewToImp(imps, views []string) []string {
	for _, vu := range views {
		newVu := vu
		if strings.Contains(vu, g.TrackBaseURL) {
			newVu += "&k=8"
		}
		imps = append(imps, newVu)
	}
	return imps
}

func (g *Generator) PlayClick(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) (*int64, *int64) {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).Retention.Mark {
		return nil, nil
	}

	var clickInterval int64 = SecondOfDay

	if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.TargetType == creativedb.TargetTypeLandingURL {
		return nil, nil
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		return g.constructPlayClick21(ctx, requestCtx, item, clickInterval)
	}
	return g.constructPlayClick(ctx, requestCtx, item, clickInterval)
}

var quarkProductName = []string{"夸克", "UC浏览器", "UC极速版"}

func (g *Generator) callbackURL(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) string {
	cb := g.CallbackURL
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	pandoraUser := plutusUser.PlutusUser(user.GetBizUser().Pandora)

	indexAd := pandoraItem.IndexAd
	if slices.Contains(quarkProductName, strings.ToUpper(pandoraItem.IndexAd.GetProductName())) {
		cb += "&transformType=ACTIVATE"
	}
	bizCtx := requestCtx.GetBizContext()
	if indexAd.IsSetOcpcGoal() {
		cb += "&ocg=" + cast.ToString(indexAd.GetOcpcGoal())
	}
	if indexAd.IsSetConversionPrice() {
		cb += "&cp=" + cast.ToString(int64(indexAd.GetConversionPrice()))
	}
	if indexAd.IsSetOcpcStatus() {
		cb += "&ocs=" + cast.ToString(plutusModel.GetOcpcStatus(ctx, item))
	}
	if indexAd.IsSetUserControlStatus() {
		cb += "&aic=" + cast.ToString(indexAd.GetUserControlStatus())
	}

	cb += "&atp=" + cast.ToString(requestCtx.GetBizContext().AppType)
	cb += "&ct=" + cast.ToString(indexAd.GetBidType())

	encryptData := make([]string, 0, 32)
	if bizCtx.BundleID != "" {
		encryptData = append(encryptData, "bdid="+bizCtx.BundleID)
	}
	if pandoraItem.CreativeInfo.ApkName != "" && indexAd.GetTargetType() == creativedb.TargetTypeQuickApp {
		encryptData = append(encryptData, "pkg="+pandoraItem.CreativeInfo.ApkName)
	}
	if bizCtx.ThirdZoneID != "" {
		encryptData = append(encryptData, "tzi="+bizCtx.ThirdZoneID)
	}
	if deviceInfo := user.GetBizUser().DeviceInfo; deviceInfo != nil {
		if deviceInfo.Brand != "" {
			encryptData = append(encryptData, "mft="+user.GetBizUser().DeviceInfo.Brand)
		}
		if deviceInfo.Model != "" {
			encryptData = append(encryptData, "dm="+user.GetBizUser().DeviceInfo.Model)
		}
		if deviceInfo.OAID != "" {
			encryptData = append(encryptData, "oaid="+deviceInfo.OAID)
		} else if deviceInfo.OAIDMd5 != "" {
			encryptData = append(encryptData, "om="+deviceInfo.OAIDMd5)
		}
		if deviceInfo.IMEI != "" {
			encryptData = append(encryptData, "imei="+deviceInfo.IMEI)
		}
		if deviceInfo.IDFA != "" {
			encryptData = append(encryptData, "idfa="+deviceInfo.IDFA)
		} else if deviceInfo.IDFAMd5 != "" {
			encryptData = append(encryptData, "im="+deviceInfo.IDFAMd5)
		}
		if len(deviceInfo.CAIDs) > 0 {
			encryptData = append(encryptData, "caid="+deviceInfo.CAIDs[0].String())
			if len(deviceInfo.CAIDs) > 1 {
				encryptData = append(encryptData, "caid2="+deviceInfo.CAIDs[1].String())
			}
		}
	}

	if requestCtx.GetBizContext().ChannelID != 0 {
		encryptData = append(encryptData, "ch="+strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10))
	}
	if rtm := g.getRetentionMark(item); rtm != "" {
		encryptData = append(encryptData, "rtm="+rtm)
	}

	if dcp := g.getDeepConversionPrice(item); dcp != "" {
		encryptData = append(encryptData, "dcp="+dcp)
	}

	encryptData = append(encryptData, "qetl="+cast.ToString(pandoraCtx.EcpmThresholdLevel))
	encryptData = append(encryptData, "cht="+cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType))
	encryptData = append(encryptData, "qctdt="+cast.ToString(pandoraItem.CtrQuickDefaultType))
	encryptData = append(encryptData, "qcvdt="+cast.ToString(pandoraItem.CvrQuickDefaultType))
	encryptData = append(encryptData, "qmag="+cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID))
	encryptData = append(encryptData, "qmcvrag="+cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CvrPcocCalibationExpID))
	encryptData = append(encryptData, "qmlag="+cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ModelLaunchExpID))
	encryptData = append(encryptData, "qmls="+cast.ToString(pandoraItem.ModelLaunchScore))
	encryptData = append(encryptData, "uuid="+cast.ToString(pandoraItem.IndexAd.GetProductUUID()))
	encryptData = append(encryptData, "oneid="+cast.ToString(pandoraUser.OneID))
	encryptData = append(encryptData, "lu="+cast.ToString(plutusModel.GetMemberID(ctx, user)))

	channelRequestID := requestCtx.GetBizContext().Headers["channel_request_id"]
	if channelRequestID != "" {
		encryptData = append(encryptData, "cri="+channelRequestID)
	}
	if len(encryptData) == 0 {
		return cb
	}
	if res, err := xorEncrypt([]byte(strings.Join(encryptData, "&")), Sugar2Cipher); err == nil {
		cb += "&ed=" + base64.URLEncoding.EncodeToString(res)
	}

	return cb
}

func (g *Generator) constructPlayClick21(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, clickInterval int64) (*int64, *int64) {

	if requestCtx.GetBizContext().Prefetch {
		return nil, nil
	}

	flag := "view_click_21"
	defer func() {
		statsd.Increment(fmt.Sprintf(viewAsClickStatus, zae.Service(), plutusModel.GetUserID(ctx, item), plutusModel.GetCreativeID(ctx, item), flag))
	}()

	if plutusModel.GetCreativeInfo(ctx, item).ExpansionCollisionStatus != ExpansionCollisionStatusOK {
		flag = "status"
		return nil, nil
	}

	if plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeCPM && plutusModel.GetBidType(ctx, item) != plutusModel.BidTypeOCPM {
		flag = "bid_type"
		return nil, nil
	}

	if !g.checkClick(requestCtx, item, clickInterval) {
		flag = "click"
		return nil, nil
	}

	if creativedb.NewTemplateIsVideo(plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexCreative.GetNewTemplateName_()) && g.ray.CanPlayClick(item.GetBizItem().UserID) {
		flag = "play_click_21"
		return typeconv.ToPointer(int64(plutusModel.PlayClickSecondLaunch)), nil
	}

	if plutusModel.GetCreativeInfo(ctx, item).ExpansionCollisionFlowRatio > 0 && int64(rand.Intn(randBase)) < plutusModel.GetCreativeInfo(ctx, item).ExpansionCollisionFlowRatio {
		return nil, typeconv.ToPointer(int64(1))
	}

	flag = "ratio"
	return nil, nil
}

func (g *Generator) constructPlayClick(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, clickInterval int64) (*int64, *int64) {
	ratio, viewClick := g.canViewAsClick(ctx, requestCtx, item, clickInterval)
	if viewClick {
		return nil, typeconv.ToPointer(int64(1))
	}
	if ratio > 0 || !g.canPlayClick(requestCtx, item, clickInterval) {
		return nil, nil
	}
	return g.getPlayClickValue(ctx, requestCtx, item), nil
}

func (g *Generator) getPlayClickValue(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *int64 {
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppAnswerNewBig || requestCtx.GetBizContext().ZoneID == modelZone.AdZoneArticleBottom {
		if second := plutusModel.ExpVideoSecond(requestCtx.GetBizContext().Timestamp.Unix(), int32(plutusModel.GetUserID(ctx, item)), plutusModel.GetCreativeID(ctx, item)); second > 0 {
			return &second
		}
		if second := plutusModel.AdSecond(int32(plutusModel.GetAdID(ctx, item))); second > 0 {
			return typeconv.ToPointer(second)
		}
		if plutusModel.IsGameIndustry(plutusModel.GetIndexAd(ctx, item).GetIndustryID()) {
			return typeconv.ToPointer(int64(plutusModel.PlayClickSecondGame))
		}
		return typeconv.ToPointer(int64(plutusModel.PlayClickSecond))
	}
	if version.Compare(requestCtx.GetBizContext().ClientVersion, plutusModel.PlayClickSecondVersion) {
		if second := plutusModel.ExpVideoSecond(requestCtx.GetBizContext().Timestamp.Unix(), int32(plutusModel.GetUserID(ctx, item)), plutusModel.GetCreativeID(ctx, item)); second > 0 {
			return &second
		}
		if second := plutusModel.AdFeedSecond(int32(plutusModel.GetAdID(ctx, item))); second > 0 {
			return typeconv.ToPointer(second)
		}
		return typeconv.ToPointer(int64(plutusModel.PlayClickSecondFeed))
	}
	return typeconv.ToPointer(int64(plutusModel.PlayClickSecondDefault))
}

func (g *Generator) getConversionScript(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) *string {
	script := plutusModel.GetCreativeInfo(ctx, item).ConversionScript
	if script == nil || requestCtx.GetBizContext().ClientVersion == "" {
		return nil
	}

	var v string
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid:
		v = "5.36"
	case modelContext.PlatformTypeIOS:
		v = "4.34"
	default:
		return nil
	}
	if version.Compare(requestCtx.GetBizContext().ClientVersion, v) {
		if script.Version2 != "" {
			return &script.Version2
		}
	} else if script.Version1 != "" {
		return &script.Version1
	}
	return nil
}

func (g *Generator) getDeepConversionPrice(item *model.FrameItem) string {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetDeepConversionPrice() > 0 {
		return cast.ToString(plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetDeepConversionPrice())
	}
	return ""
}
