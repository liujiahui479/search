package response

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"

	"git.in.zhihu.com/ad-engine/tower/maga/db/adxctradjdb"
	"git.in.zhihu.com/ad-engine/tower/maga/db/rightslideconfig"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const dynamicEffectFlip = 3

const videoMiddleIOSVersion = "17.0"

const (
	newLaunchWidthRatio2        = 2
	newLaunchHeightRatio3       = 3
	newLaunchWidthRatio6        = 6
	newLaunchHeightRatio13      = 13
	newLaunchDefaultWidthRatio  = 9
	newLaunchDefaultHeightRatio = 16
)

const (
	newLaunchImgsCount = 3
)

const (
	ratio563 = 0.563
	ratio667 = 0.667
)

const (
	logoBaseHeight = 136
)

const (
	width640  = 640
	width720  = 720
	width1080 = 1080
)

const (
	channel1008 = 1008
	channel1370 = 1370
	channel1371 = 1371
)

func (f *FillResponseLogic) constructAdV2Asset(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, canvas map[string]string) *ad_v2.Asset {
	if plutusModel.GetCreativeInfo(ctx, item).NewAsset == "" {
		log.Errorf(ctx, "new_asset is empty creative id: %d", plutusModel.GetCreativeID(ctx, item))
		return nil
	}

	adV2Asset := ad_v2.NewAsset()
	if e := json.Unmarshal([]byte(plutusModel.GetCreativeInfo(ctx, item).NewAsset), adV2Asset); e != nil {
		log.Errorf(ctx, "parse new_asset err: %v", e)
		return nil
	}
	var interactionCopy string
	itemContext := plutusItem.GetPlutusItem(item)
	if itemContext != nil && itemContext.InteractionCopy != "" {
		interactionCopy = itemContext.InteractionCopy
	}
	adV2Asset.Imgs, adV2Asset.ImgSize, adV2Asset.ImageRatioExtra = f.getAdV2ImagesInfo(ctx, requestCtx, user, item, adV2Asset)
	adV2Asset.Title = f.getAdV2Title(ctx, requestCtx, user, item, adV2Asset.Title)
	adV2Asset.Desc = f.getAdV2Desc(ctx, requestCtx, user, item, adV2Asset.GetDesc())
	adV2Asset.AppInfo = f.getAdV2AppInfo(ctx, requestCtx, user, item, adV2Asset)
	adV2Asset.LandingURL = f.getLandingURL(ctx, requestCtx, user, item, adV2Asset.LandingURL, canvas)
	adV2Asset.ZmLandingURL = typeconv.ToPointer(f.getLandingURL(ctx, requestCtx, user, item, adV2Asset.GetZmLandingURL(), canvas))
	adV2Asset.MLandingURL = typeconv.ToPointer(f.getLandingURL(ctx, requestCtx, user, item, plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.MLandingURL, canvas))
	adV2Asset.DeepURL = f.getDeepURL(ctx, requestCtx, user, item, adV2Asset.DeepURL)
	adV2Asset.NativeAsset = f.getAdV2NativeAsset(adV2Asset.NativeAsset)
	adV2Asset.PackageName = f.getAdV2PackageName(item, adV2Asset.GetPackageName(), requestCtx.GetBizContext().PlatformType)
	adV2Asset.Cta = f.constructAdV2Cta(ctx, requestCtx, item, adV2Asset.Cta)
	adV2Asset.DynamicEffect = f.getDynamicEffect(ctx, requestCtx, item)
	adV2Asset.AnimateStyleConfig = f.getAdV2AnimateStyle(ctx, requestCtx, user, item)
	adV2Asset.SearchLogo = f.constructSearchLogo(requestCtx)
	adV2Asset.InteractionCopy = &interactionCopy
	adV2Asset.DynamicEffect = typeconv.ToPointer(itemContext.DynamicEffect)
	adV2Asset.Shake = itemContext.Shake
	adV2Asset.LaunchHotZoneStyle = itemContext.LaunchHotZoneStyle
	adV2Asset.UIClickButton = itemContext.LaunchButtonStyle
	adV2Asset.Buttons = itemContext.LaunchButtons
	applyLaunchSwipeParams(adV2Asset, itemContext)
	if itemContext.IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp && requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		adV2Asset.ImgFullScreen = typeconv.ToPointer(true)
	}
	if requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid && f.CtrAdjRuleKV != nil && itemContext.IndexAd != nil {
		bizCtx := requestCtx.GetBizContext()
		matchCtx := adxctradjdb.MatchContext{
			ZoneID:      bizCtx.ZoneID,
			ChannelID:   bizCtx.ChannelID,
			Platform:    bizCtx.PlatformType,
			AppType:     bizCtx.AppType,
			CityCode:    bizCtx.CityCode,
			DeviceBrand: user.GetBizUser().DeviceInfo.Brand,
			ProductUUID: itemContext.IndexAd.GetProductUUID(),
			AppVersion:  bizCtx.ClientVersion,
			Now:         time.Now(),
		}
		if f.CtrAdjRuleKV.MatchNewJump(matchCtx) {
			adV2Asset.IsNewJump = typeconv.ToPointer(true)
		}
	}
	return adV2Asset
}

func applyLaunchSwipeParams(asset *ad_v2.Asset, itemContext *plutusItem.Item) {
	if asset == nil || itemContext == nil || itemContext.DynamicEffect != modelContext.DynamicEffectSwipe {
		return
	}
	if itemContext.CreativeInfo == nil {
		return
	}
	src := itemContext.CreativeInfo.NewAssetStruct
	if src == nil {
		return
	}
	if src.SwipeDistance != nil {
		asset.SwipeDistance = src.SwipeDistance
	}
	if len(src.ClickButtonStyles) > 0 {
		asset.ClickButtonStyles = append([]string(nil), src.ClickButtonStyles...)
	}
	if src.SwipeAnimation != nil {
		asset.SwipeAnimation = src.SwipeAnimation
	}
	if src.LaunchHotZoneText != nil {
		asset.LaunchHotZoneText = src.LaunchHotZoneText
	}
	asset.BigButtonStyle = src.BigButtonStyle
	if src.GetBigButtonStyle() != 1 {
		asset.UIClickButton = nil
		asset.Buttons = nil
	}
	asset.LaunchHotZoneStyle = nil
}

func (f *FillResponseLogic) getAdV2ImagesInfo(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	assetV2.Imgs = f.replaceAdV2Images(ctx, requestCtx, user, item, assetV2.GetImgs())

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed {
		return f.selectAndReplaceZMImage(ctx, requestCtx, item, assetV2)
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppFeed {
		return f.selectFeedImage(ctx, requestCtx, item, assetV2)
	}

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch {
		return assetV2.Imgs, assetV2.ImgSize, assetV2.ImageRatioExtra
	}

	if len(assetV2.Imgs) > 1 || assetV2.GetImgSize() > 1 || len(assetV2.GetLaunchGalleries()) > 1 {
		return f.selectLaunchImage(ctx, requestCtx, user, item, assetV2)
	} else {
		return f.cutLaunchImgs(ctx, requestCtx, assetV2)
	}
}

func (f *FillResponseLogic) replaceAdV2Images(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	imgs []string,
) []string {
	sku := plutusModel.GetSkuObj(ctx, item)
	if sku == nil {
		return imgs
	}
	for i, img := range imgs {
		newImg := f.replace(ctx, requestCtx, user, img, sku)
		imgs[i] = newImg
	}
	return imgs
}

func (f *FillResponseLogic) selectAndReplaceZMImage(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	imgs, imgSize, imgRatioExtra := f.selectZMImage(ctx, requestCtx, item, assetV2)
	return f.zmReplaceGif(ctx, requestCtx, item, imgs), imgSize, imgRatioExtra
}

func (f *FillResponseLogic) selectZMImage(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	if plutusModel.GetIndexCreative(ctx, item).GetTemplateName() != creativedb.TemplateZMBigImage {
		return assetV2.Imgs, assetV2.ImgSize, assetV2.ImageRatioExtra
	}

	ratios := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ZMImageRatio
	zmImageGalleries := assetV2.GetGalleries()
	if len(ratios) == 0 && len(zmImageGalleries) > 0 {
		gallery := zmImageGalleries[0]
		return []string{gallery.Image}, typeconv.ToPointer(int64(1)), gallery.Ratio
	}

	for _, v := range zmImageGalleries {
		ratio := v.GetRatio()
		if ratio == nil {
			continue
		}
		s := fmt.Sprintf("%d:%d", ratio.Width, ratio.Height)
		if slices.Contains(ratios, s) {
			return []string{v.Image}, typeconv.ToPointer(int64(1)), ratio
		}
	}

	return assetV2.Imgs, assetV2.ImgSize, assetV2.ImageRatioExtra
}

func (f *FillResponseLogic) zmReplaceGif(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	imgs []string,
) []string {
	if len(imgs) != 1 {
		return imgs
	}

	if gif := f.getZMUUIDGif(requestCtx.GetBizContext().ChannelID, plutusModel.GetIndexAd(ctx, item).GetProductUUID()); gif != "" {
		return []string{gif}
	}
	return imgs
}

func (f *FillResponseLogic) getZMUUIDGif(channel int64, uuid int64) string {
	if channel != channel1008 && channel != channel1370 && channel != channel1371 {
		return ""
	}

	switch uuid {
	case plutusModel.Honkai:
		return "https://picx.zhimg.com/v2-ffa206db55acbeddbb59274b8cb53072.gif"
	case plutusModel.GenShin:
		return "https://picx.zhimg.com/v2-16c1d1f4b8107b93f2ca51b5e4a22b90.gif"
	case plutusModel.ZenlessZoneZero:
		return "https://picx.zhimg.com/v2-2ab07b2e22508ad73d5a215a56649204.gif"
	case plutusModel.ManManBuy:
		return "https://pic1.zhimg.com/v2-040de5cee2d7b673acf4d9db8fe95548.gif"

	}
	return ""
}

func (f *FillResponseLogic) selectFeedImage(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	if version.Compare(requestCtx.GetBizContext().ClientVersion, "8.42") &&
		plutusModel.GetIndexCreative(ctx, item).GetTemplateName() == creativedb.TemplateAnswerRecommendAppCardSmallImage &&
		len(assetV2.GetFeedGalleries()) > 0 {
		for _, v := range assetV2.GetFeedGalleries() {
			if v.GetImageRatio() != nil {
				return []string{v.GetImage()}, typeconv.ToPointer(int64(1)), v.GetImageRatio()
			}
		}
	}
	return assetV2.Imgs, assetV2.ImgSize, assetV2.ImageRatioExtra
}

func (f *FillResponseLogic) selectLaunchImage(
	ctx context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	if creativedb.IsMultiLaunch(plutusModel.GetIndexCreative(ctx, item).GetTemplateName()) {
		return f.selectMultiLaunchImage(ctx, requestCtx, item, assetV2)
	}

	if len(assetV2.Imgs) < 3 || assetV2.ImgSize == nil || *assetV2.ImgSize != 3 {
		return assetV2.Imgs, assetV2.ImgSize, assetV2.ImageRatioExtra
	}

	if len(assetV2.GetLaunchGalleries()) < newLaunchImgsCount {
		return assetV2.Imgs[:1], typeconv.ToPointer(int64(1)), assetV2.ImageRatioExtra
	}

	w, h := f.getNewLaunchImgSize(ctx, requestCtx, user)
	for _, imageInfo := range assetV2.GetLaunchGalleries() {
		if imageInfo.GetImageRatio() != nil &&
			imageInfo.GetImageRatio().GetWidth() == w &&
			imageInfo.GetImageRatio().GetHeight() == h {
			return []string{imageInfo.GetImage()}, typeconv.ToPointer(int64(1)), imageInfo.GetImageRatio()
		}
	}
	return assetV2.Imgs[:1], typeconv.ToPointer(int64(1)), assetV2.ImageRatioExtra
}

func (f *FillResponseLogic) selectMultiLaunchImage(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	w, _ := f.size(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FullSize)
	widthKind := f.widthKind(w)

	var adaptRate float64
	switch {
	case creativedb.IsFullScreenLaunch(plutusModel.GetIndexCreative(ctx, item).GetTemplateName()):
		adaptRate = f.adaptRate(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FullSize)
	case plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NonFullSize != "":
		adaptRate = f.adaptRate(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).NonFullSize)
	default:
		return f.defaultChoose(widthKind, assetV2)
	}

	idx := 0
	var minDiff float64 = 1
	for index, gallery := range assetV2.GetLaunchGalleries() {
		if gallery.ImageRatio.Width == 0 || gallery.ImageRatio.Height == 0 {
			continue
		}
		if widthKind != f.widthKind(gallery.ImageRatio.Width) {
			continue
		}
		tmpDiff := math.Abs(float64(gallery.ImageRatio.Width)/float64(gallery.ImageRatio.Height) - adaptRate)
		if tmpDiff < minDiff {
			minDiff = tmpDiff
			idx = index
		}
	}

	info := assetV2.GetLaunchGalleries()[idx]
	return []string{info.GetImage()}, typeconv.ToPointer(int64(1)), info.GetImageRatio()
}

func (f *FillResponseLogic) size(size string) (int64, int64) {
	imageSizes := strings.FieldsFunc(size, f.splitImageSize)
	if len(imageSizes) != imageSizeSliLen {
		return 0, 0
	}

	w, _ := strconv.ParseInt(imageSizes[0], 10, 64)
	h, _ := strconv.ParseInt(imageSizes[1], 10, 64)
	return w, h
}

func (f *FillResponseLogic) widthKind(width int64) bool {
	return width > width1080
}

func (f *FillResponseLogic) adaptRate(size string) float64 {
	w, h := f.size(size)
	if w > 0 && h > 0 {
		return float64(w) / float64(h)
	}
	return 0
}

func (f *FillResponseLogic) defaultChoose(widthKind bool, assetV2 *ad_v2.Asset) ([]string, *int64, *ad_v2.ImageRatio) {

	idx := 0
	for index, gallery := range assetV2.GetLaunchGalleries() {
		if (widthKind && gallery.ImageRatio.Width == 1440 && gallery.ImageRatio.Height == 2928) ||
			(!widthKind && gallery.ImageRatio.Width == 1080 && gallery.ImageRatio.Height == 2148) {
			idx = index
			break
		}
	}

	info := assetV2.GetLaunchGalleries()[idx]
	return []string{info.GetImage()}, typeconv.ToPointer(int64(1)), info.GetImageRatio()
}

func (f *FillResponseLogic) getNewLaunchImgSize(
	ctx context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
) (int64, int64) {
	width := user.GetBizUser().DeviceInfo.ScreenWidth
	height := user.GetBizUser().DeviceInfo.ScreenHeight
	if width == "" || height == "" {
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}

	w, werr := strconv.ParseInt(width, 10, 64)
	if werr != nil {
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}

	h, herr := strconv.ParseInt(height, 10, 64)
	if herr != nil {
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}

	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeAndroid:
		return f.getNewLaunchImgSizeAndroid(w, h)
	case modelContext.PlatformTypeIOS:
		return f.getNewLaunchImgSizeIOS(w)
	default:
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}
}

func (f *FillResponseLogic) getNewLaunchImgSizeAndroid(width, height int64) (int64, int64) {
	logoHeight := int64(logoBaseHeight)

	switch {
	case width <= width720:
		logoHeight *= 2
	case width > width720 && width <= width1080:
		logoHeight *= 3
	default:
		logoHeight *= 4
	}

	height -= logoHeight
	if height <= 0 {
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}
	ratio := float64(width) / float64(height)
	if ratio >= ratio667 {
		return newLaunchWidthRatio2, newLaunchHeightRatio3
	} else if ratio < ratio667 && ratio >= ratio563 {
		return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
	}
	return newLaunchWidthRatio6, newLaunchHeightRatio13
}

func (f *FillResponseLogic) getNewLaunchImgSizeIOS(width int64) (int64, int64) {
	if width <= width640 {
		return newLaunchWidthRatio2, newLaunchHeightRatio3
	}
	return newLaunchDefaultWidthRatio, newLaunchDefaultHeightRatio
}

func (f *FillResponseLogic) cutLaunchImgs(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	assetV2 *ad_v2.Asset,
) ([]string, *int64, *ad_v2.ImageRatio) {
	ret := make([]string, 0, len(assetV2.Imgs))
	for _, img := range assetV2.Imgs {
		if image := f.getImageWithSuffix(ctx, requestCtx, img); len(image) != 0 {
			ret = append(ret, image)
		}
	}
	return ret, assetV2.ImgSize, assetV2.ImageRatioExtra
}

func (f *FillResponseLogic) getAdV2Title(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	title string,
) string {
	if title == "" {
		return title
	}

	if plutusModel.GetUserID(ctx, item) != 0 {
		title = f.replace(ctx, requestCtx, user, title, plutusModel.GetSkuObj(ctx, item))
	}

	if f.isNeedRed(ctx, requestCtx) {
		title = f.doRed(ctx, requestCtx, title)
	}

	return title
}

func (f *FillResponseLogic) getAdV2Desc(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
	desc string,
) *string {
	if len(desc) == 0 {
		return nil
	}

	if plutusModel.GetUserID(ctx, item) != 0 {
		desc = f.replace(ctx, requestCtx, user, desc, plutusModel.GetSkuObj(ctx, item))
	}

	if f.isNeedRed(ctx, requestCtx) {
		desc = f.doRed(ctx, requestCtx, desc)
	}
	return typeconv.ToPointer(desc)
}

func (f *FillResponseLogic) getAdV2AppInfo(
	ctx context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) *ad_v2.AppInfo {
	switch plutusModel.GetIndexAd(ctx, item).GetTargetType() {
	case creativedb.TargetTypeAndroid:

		return f.getAndroidAdV2AppInfo(ctx, item)
	case creativedb.TargetTypeIOS:

		return f.getIOSAdV2AppInfo(ctx, requestCtx, user, item, assetV2)
	default:

		return nil
	}
}

func (f *FillResponseLogic) getAndroidAdV2AppInfo(ctx context.Context, item *model.FrameItem) *ad_v2.AppInfo {
	appInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).AndroidAppInfo
	if appInfo == nil {
		return nil
	}

	return &ad_v2.AppInfo{
		DownNum: appInfo.DownloadNum,
		Score:   f.getAppScore(appInfo.Score, maxAndroidAppScore),
		ApkSize: appInfo.ApkSize,
	}
}

func (f *FillResponseLogic) getIOSAdV2AppInfo(
	ctx context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem,
	assetV2 *ad_v2.Asset,
) *ad_v2.AppInfo {

	isVideoMiddle := user.GetBizUser().DeviceInfo.OsVersion != "" &&
		version.Compare(user.GetBizUser().DeviceInfo.OsVersion, videoMiddleIOSVersion) &&
		creativedb.NewTemplateIsVideo(plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_())
	appInfo := plutusModel.GetIOSAppInfo(ctx, item)

	if appInfo == nil {
		if !isVideoMiddle {
			return nil
		}
		ret := &ad_v2.AppInfo{
			Desc: assetV2.Desc,
		}
		if assetV2.BrandName != "" {
			ret.TrackName = &assetV2.BrandName
		}
		if assetV2.BrandLogo != "" {
			ret.ArtworkUrl60 = &assetV2.BrandLogo
		}
		return ret
	}

	ret := &ad_v2.AppInfo{
		Score: f.getAppScore(appInfo.Score, maxIOSAppScore),
	}
	if !isVideoMiddle || assetV2.AppInfo == nil {
		return ret
	}

	ret.Desc = assetV2.AppInfo.Desc
	ret.TrackName = assetV2.AppInfo.TrackName
	ret.ArtworkUrl60 = assetV2.AppInfo.ArtworkUrl60
	ret.Genres = assetV2.AppInfo.Genres
	ret.ScreenshotUrls = assetV2.AppInfo.ScreenshotUrls
	if ret.GetDesc() == "" {
		ret.Desc = assetV2.Desc
	}
	if ret.GetTrackName() == "" && assetV2.BrandName != "" {
		ret.TrackName = &assetV2.BrandName
	}
	if ret.GetArtworkUrl60() == "" && assetV2.BrandLogo != "" {
		ret.ArtworkUrl60 = &assetV2.BrandLogo
	}
	return ret
}

func (f *FillResponseLogic) getAdV2NativeAsset(nativeAsset *ad_v2.ProtogenousAsset) *ad_v2.ProtogenousAsset {
	if nativeAsset == nil {
		nativeAsset = ad_v2.NewProtogenousAsset()
	}
	return nativeAsset
}

func (f *FillResponseLogic) getAdV2PackageName(item *model.FrameItem, packageName string, platform int64) *string {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	targetType := pandoraItem.IndexAd.GetTargetType()
	switch targetType {
	case creativedb.TargetTypeQuickApp, creativedb.TargetTypeDeeplink:
		if pkg := pandoraItem.CreativeInfo.GetPackageName(platform); len(pkg) > 0 {
			return typeconv.ToPointer(pkg)
		}

	case creativedb.TargetTypeAndroid:
		if len(packageName) > 0 {
			return typeconv.ToPointer(packageName)
		}
	}
	return nil
}

func (f *FillResponseLogic) constructAdV2Cta(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, cta *string) *string {

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() != creativedb.TargetTypeAndroid {
		return cta
	}

	if version.Compare(requestCtx.GetBizContext().ClientVersion, "9.25") {
		return cta
	}
	if version.Compare(requestCtx.GetBizContext().ClientVersion, "7.8") {
		return nil
	}

	return cta
}

func (f *FillResponseLogic) getDynamicEffect(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) *int32 {
	if dp := tokendb.GetLaunchUp(f.Ray, ctx, plutusModel.GetCreativeID(ctx, item)); dp != "" &&
		requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		return typeconv.ToPointer(int32(dynamicEffectFlip))
	}
	return nil
}

func rightSlideAnimateStyleConfig(selected rightslideconfig.Value) *AnimateStyleConfig {
	params := selected.Params
	return &AnimateStyleConfig{
		SwitchTag:        params.SwitchTag,
		Type:             params.Type,
		ImageFile:        params.ImageFile,
		VideoFile:        params.VideoFile,
		Duration:         params.Duration,
		Tips:             params.Tips,
		Distance:         params.Distance,
		Delay:            params.Delay,
		Rate:             selected.Rate,
		PlatformZoneRate: selected.PlatformZoneRate,
		ZoneIDs:          selected.ZoneIDs,
	}
}

func (f *FillResponseLogic) getZhihuAnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AnimateStyleConfig {
	if f.AnimateStyle.ZhihuConfig == nil {
		return nil
	}
	zhihuConfig := f.AnimateStyle.ZhihuConfig
	deviceBrand := user.GetBizUser().DeviceInfo.Brand

	if len(zhihuConfig.BlackBrand) > 0 && slices.Contains(zhihuConfig.BlackBrand, strings.ToLower(deviceBrand)) {
		statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.black_brand", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}

	switch plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ExpAnimateStyleType {
	case 3:
		versionCode := requestCtx.GetBizContext().Headers["versioncode"]

		if versionCode == "29007" || versionCode == "29009" {
			statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.version_code", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.90.0") {
			statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.client_version", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		if f.RightSlideConfigKV == nil {
			return zhihuConfig.RightSlide
		}
		selected, err := f.RightSlideConfigKV.Get(ctx, rightslideconfig.Key{
			Platform:   requestCtx.GetBizContext().PlatformType,
			AppVersion: requestCtx.GetBizContext().ClientVersion,
		})
		if err != nil {
			statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.right_slide_config.zone.%d.app.%d.fallback", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return zhihuConfig.RightSlide
		}
		statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.right_slide_config.zone.%d.app.%d.%s", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType, selected.VersionGroup))
		return rightSlideAnimateStyleConfig(selected)
	case 1:
		if version.Compare(requestCtx.GetBizContext().ClientVersion, disableInteractiveStyleVersion) {
			statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.high_version", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
			return nil
		}
		return zhihuConfig.WipeStyle
	default:
		return nil
	}
}

func (f *FillResponseLogic) getPlatformZoneRate(requestCtx *model.FrameRequestContext, ani *AnimateStyleConfig) int {
	if ani == nil {
		return 0
	}
	if !slices.Contains(ani.ZoneIDs, requestCtx.GetBizContext().ZoneID) {
		statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.zone_id", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return 0
	}
	if len(ani.PlatformZoneRate) == 0 || len(ani.PlatformZoneRate[requestCtx.GetBizContext().PlatformType]) == 0 {
		return ani.Rate
	}
	zoneRate, ok := ani.PlatformZoneRate[requestCtx.GetBizContext().PlatformType][requestCtx.GetBizContext().ZoneID]
	if !ok {
		return ani.Rate
	}
	return zoneRate
}

func (f *FillResponseLogic) getAnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) *AnimateStyleConfig {
	if f.AnimateStyle == nil {
		statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.apollo_empty", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}
	var ani *AnimateStyleConfig
	switch requestCtx.GetBizContext().AppType {
	case modelContext.APPTypeLite, modelContext.APPTypeYanYan:
		ani = f.AnimateStyle.YanXuanConfig
	default:
		ani = f.getZhihuAnimateStyle(ctx, requestCtx, user)
		if ani == nil {
			return nil
		}
	}
	rate := f.getPlatformZoneRate(requestCtx, ani)
	if rate == 0 || rand.Intn(text.N100) > rate {
		return nil
	}
	return ani
}

func (f *FillResponseLogic) getAdV2AnimateStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) *ad_v2.AnimateStyleConfig {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).IsMaxAnimateStyleFreq {
		statsd.Increment(fmt.Sprintf("plutus-adserver.animate_style.filter.zone.%d.app.%d.max_freq", requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().AppType))
		return nil
	}
	ani := f.getAnimateStyle(ctx, requestCtx, user)
	if ani == nil {
		return nil
	}
	asc := &ad_v2.AnimateStyleConfig{
		SwitchTag: typeconv.ToPointer(ani.SwitchTag),
		Type:      typeconv.ToPointer(ani.Type),
		File:      typeconv.ToPointer(ani.ImageFile),
		Duration:  typeconv.ToPointer(ani.Duration),
		Tips:      typeconv.ToPointer(ani.Tips),
		Distance:  typeconv.ToPointer(ani.Distance),
		Delay:     typeconv.ToPointer(ani.Delay),
	}

	if creativedb.NewTemplateIsVideo(plutusModel.GetIndexCreative(ctx, item).GetNewTemplateName_()) {
		asc.File = typeconv.ToPointer(ani.VideoFile)
	}
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	switch ani.Type {
	case 1:
		pandoraItem.AnimateStyleType = 1
	case 3:
		pandoraItem.AnimateStyleType = 3
	}
	return asc
}

func (f *FillResponseLogic) getLandingURL(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, landingURL string, canvas map[string]string) string {
	zoneID := requestCtx.GetBizContext().ZoneID
	canvasRefType := plutusModel.GetCreativeInfo(ctx, item).CanvasRefType
	if zoneID != modelZone.AdZoneZhiMengFeed && !zone.IsMIconZone(requestCtx.GetBizContext().ZoneID) && !modelZone.IsRewardZone(zoneID) && canvasRefType == creativedb.CreativeLandingTypeOnlyCanvas {
		landingURL = ""
	}

	if ((landingURL == "" && len(canvas) != 0) || strings.Contains(landingURL, "zhihu.com")) &&
		plutusModel.GetCreativeInfo(ctx, item).DeepURL != "" && requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeIOS &&
		IsCanvasDeepURLVersion(requestCtx.GetBizContext().ClientVersion) {
		landingURL = plutusModel.GetCreativeInfo(ctx, item).DeepURL
	}
	if sku := plutusModel.GetSkuObj(ctx, item); sku != nil {
		landingURLPtr := f.replace(ctx, requestCtx, user, landingURL, sku)
		return f.TrackGenerator.LandingURL(ctx, requestCtx, user, item, landingURLPtr)
	}

	platform := requestCtx.GetBizContext().PlatformType
	pc := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if pc.CanvasVersion542 == 1 && zoneID == modelZone.AdZoneHotSearch && landingURL == "" && canvasRefType == creativedb.CreativeLandingTypeOnlyCanvas && platform == modelContext.PlatformTypeAndroid {
		landingURL = "https://www.zhihu.com/ad/canvas/542"
	}

	return f.TrackGenerator.LandingURL(ctx, requestCtx, user, item, landingURL)
}

func (f *FillResponseLogic) getDeepURL(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, deepURL *string) *string {

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.Retention.Mark && pandoraItem.Retention.Config != nil && pandoraItem.Retention.Config.DeepLink != "" {
		deepURL = &pandoraItem.Retention.Config.DeepLink
	}

	if pandoraItem.NewInstallRetarget.Mark && pandoraItem.NewInstallRetarget.Config != nil && pandoraItem.NewInstallRetarget.Config.DeepLink != "" {
		deepURL = &pandoraItem.NewInstallRetarget.Config.DeepLink
	}

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppLaunch {
		if url := tokendb.GetLaunchUp(f.Ray, ctx, plutusModel.GetCreativeID(ctx, item)); url != "" {
			deepURL = &url
		}
	}

	if deepURL == nil || *deepURL == "" {
		return nil
	}
	if sku := plutusModel.GetSkuObj(ctx, item); sku != nil {
		deepURLPtr := f.replace(ctx, requestCtx, user, *deepURL, sku)
		deepURLPtr = f.TrackGenerator.DeepURL(ctx, requestCtx, user, item, deepURLPtr)
		return &deepURLPtr
	}
	deepURLPtr := f.TrackGenerator.DeepURL(ctx, requestCtx, user, item, *deepURL)
	return &deepURLPtr
}

func (f *FillResponseLogic) constructSearchLogo(requestCtx *model.FrameRequestContext) *ad_v2.SearchLogo {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneHotSearch {
		return nil
	}

	return &ad_v2.SearchLogo{
		IconURL:      "https://picx.zhimg.com/v2-41a9e6ee65acaebdc9fd71c7304b7b28.png",
		IconNightURL: typeconv.ToPointer("https://picx.zhimg.com/v2-5357fe0d38f7cf2b24a1437fd09f8cf7.png"),
		Height:       14,
		Width:        26,
	}
}
