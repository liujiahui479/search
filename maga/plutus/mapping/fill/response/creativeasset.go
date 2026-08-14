package response

import (
	"context"
	"math/rand"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/gaindb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/skudb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
)

const (
	wordPackageStart = '{'
	wordPackageEnd   = '}'
)

const (
	subCategory            = "subCategory"
	thirdCategory          = "thirdCategory"
	brandName              = "brandName"
	h5SkuURL               = "h5SkuUrl"
	huiMaiH5               = "huimaiH5Url"
	reH5SkuURL             = "reh5SkuUrl"
	thirdCategoryURL       = "thirdCategoryUrl"
	mobileThirdCategoryURL = "mobileThirdCategoryUrl"
	deepLinkSkuURL         = "deeplinkSkuUrl"
	huiMaiDeepLink         = "huimaiDeeplink"
	reDeepLinkSkuURL       = "redeeplinkSkuUrl"
	imgURL                 = "largeImg"
	imgURL1                = "imgIndex1"
	imgURL2                = "imgIndex2"
	imgURL3                = "imgIndex3"
)

const (
	imageSizeSliLen = 2
	hdpi            = 540
	xdpi            = 720
)

const (
	width       = 1280
	height      = 720
	widthRatio  = 16
	heightRatio = 9
)

const (
	watchNumBase = 8000
	randUpper    = 1000
)

const (
	maxAndroidAppScore = 5
	maxIOSAppScore     = 5
)

func (f *FillResponseLogic) getImageURL(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) *string {
	sku := plutusModel.GetSkuObj(ctx, item)
	if sku != nil {
		imageStr := f.replace(ctx, requestCtx, user, plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Main.URL, sku)
		return typeconv.ToPointer(f.getImageWithSuffix(ctx, requestCtx, imageStr))
	}
	return typeconv.ToPointer(f.getImageWithSuffix(ctx, requestCtx, plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Main.URL))
}

func (f *FillResponseLogic) getImageWithSuffix(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	src string,
) string {
	if src == "" || requestCtx.GetBizContext().ZoneID != modelZone.AdZoneAppLaunch {
		return src
	}

	imgSize := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).FullSize
	if imgSize == "" {
		imgSize = "1080x1920"
	}

	suffix := f.getSuffix(imgSize)
	if suffix == "" {
		log.Errorf(ctx, "get suffix fail, img size: %s", imgSize)
		return src
	}

	if dot := strings.LastIndex(src, "."); dot != -1 {
		return src[0:dot] + suffix + src[dot:]
	}
	return src
}

func (f *FillResponseLogic) getSuffix(imgSize string) string {
	imgSizes := strings.FieldsFunc(imgSize, f.splitImageSize)
	if len(imgSizes) != imageSizeSliLen {
		return ""
	}

	size, err := strconv.ParseInt(imgSizes[0], 10, 64)
	if err != nil {
		return ""
	}
	if size <= hdpi {
		return "_hdpi"
	}
	if size <= xdpi {
		return "_xdpi"
	}
	return "_xxdpi"
}

func (f *FillResponseLogic) splitImageSize(s rune) bool {
	if s == '*' || s == 'x' || s == 'X' {
		return true
	}
	return false
}

func (f *FillResponseLogic) getVideoID(ctx context.Context, item *model.FrameItem) *int64 {
	if videoID := plutusModel.GetVideoID(ctx, item); videoID > 0 {
		return typeconv.ToPointer(videoID)
	}
	return nil
}

func (f *FillResponseLogic) getTitle(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) *string {
	if plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Title.Value == "" {
		return nil
	}

	var ret string

	if plutusModel.GetUserID(ctx, item) != 0 {
		ret = f.replace(ctx, requestCtx, user, plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Title.Value, plutusModel.GetSkuObj(ctx, item))
	}

	if f.isNeedRed(ctx, requestCtx) {
		ret = f.doRed(ctx, requestCtx, ret)
	}
	return typeconv.ToPointer(ret)
}

func (f *FillResponseLogic) getDescription(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) *string {
	if plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Desc.Value == "" {
		return nil
	}

	var ret string

	if plutusModel.GetUserID(ctx, item) != 0 {
		ret = f.replace(ctx, requestCtx, user, plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Desc.Value, plutusModel.GetSkuObj(ctx, item))
	}

	if f.isNeedRed(ctx, requestCtx) {
		ret = f.doRed(ctx, requestCtx, ret)
	}

	return typeconv.ToPointer(ret)
}

func (f *FillResponseLogic) getFooter() *assigner_engine_thrift.Element {
	ele := assigner_engine_thrift.NewElement()
	return ele
}

func (f *FillResponseLogic) getCta(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *assigner_engine_thrift.Element {
	if plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Cta.Value == "" {
		return nil
	}

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeAndroid &&
		version.Compare(requestCtx.GetBizContext().ClientVersion, "7.8") &&
		requestCtx.GetBizContext().Timestamp.Unix() >= 1620230400 {
		return nil
	}
	ele := assigner_engine_thrift.NewElement()
	ele.Value = plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Cta.Value
	return ele
}

func (f *FillResponseLogic) getBrand(ctx context.Context, item *model.FrameItem) *assigner_engine_thrift.Brand {
	if plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Sponsored.Value == "" || plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Logo.URL == "" {
		return nil
	}

	return &assigner_engine_thrift.Brand{
		ID:   0,
		Name: plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Sponsored.Value,
		Logo: plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Logo.URL,
	}
}

func (f *FillResponseLogic) getButton(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *string {

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneFeed && plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Button != "" {
		return typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Button)
	}
	return nil
}

func (f *FillResponseLogic) getGallery(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	item *model.FrameItem,
) []*assigner_engine_thrift.ImageAsset {

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppAnswerRecommend &&
		plutusModel.GetIndexCreative(ctx, item).GetTemplateName() == creativedb.TemplateCardAppFeedWord {
		return nil
	}

	urls := f.gallery(ctx, item)
	sku := plutusModel.GetSkuObj(ctx, item)
	if sku != nil {
		for i, url := range urls {
			newURL := f.replace(ctx, requestCtx, user, url, sku)
			urls[i] = newURL
		}
	}

	if len(urls) > 0 {
		gallery := make([]*assigner_engine_thrift.ImageAsset, 0, len(urls))
		for _, url := range urls {
			gallery = append(gallery, &assigner_engine_thrift.ImageAsset{URL: url})
		}
		return gallery
	}
	return nil
}

func (f *FillResponseLogic) gallery(ctx context.Context, item *model.FrameItem) []string {
	imageVideos := plutusModel.GetCreativeInfo(ctx, item).AssetStruct.ImageVideos

	if len(imageVideos) != 0 {
		gallery := make([]string, 0, len(imageVideos))
		for _, imageVideo := range imageVideos {
			if imageVideo != nil {
				gallery = append(gallery, imageVideo.Render.URL)
			}
		}
		return gallery
	}

	assetGallery := plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Gallery
	gallery := make([]string, 0, len(assetGallery))
	for _, ag := range assetGallery {
		gallery = append(gallery, ag.URL)
	}
	return gallery
}

func (f *FillResponseLogic) getImageBottom(
	ctx context.Context,
	item *model.FrameItem,
) *string {
	render := plutusModel.GetRender(ctx, item)
	if render != nil && render.URL != "" {
		return &render.URL
	}
	return nil
}

func (f *FillResponseLogic) getImageRatio(ctx context.Context, item *model.FrameItem) *assigner_engine_thrift.ImageRatio {
	if plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Main.W == width && plutusModel.GetCreativeInfo(ctx, item).AssetStruct.Main.H == height {
		return &assigner_engine_thrift.ImageRatio{

			Width: widthRatio,

			Height: heightRatio,
		}
	}
	return nil
}

func (f *FillResponseLogic) getAppInfo(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *assigner_engine_thrift.AppInfo {

	switch plutusModel.GetIndexAd(ctx, item).GetTargetType() {
	case creativedb.TargetTypeAndroid:

		return f.getAndroidAppInfo(ctx, item)
	case creativedb.TargetTypeIOS:

		return f.getIOSAppInfo(ctx, item)
	default:

		return nil
	}
}

func (f *FillResponseLogic) getAndroidAppInfo(ctx context.Context, item *model.FrameItem) *assigner_engine_thrift.AppInfo {

	appInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).AndroidAppInfo
	if appInfo == nil {
		return nil
	}

	return &assigner_engine_thrift.AppInfo{
		DownNum: appInfo.DownloadNum,
		Score:   f.getAppScore(appInfo.Score, maxAndroidAppScore),
	}
}

func (f *FillResponseLogic) getIOSAppInfo(
	ctx context.Context,
	item *model.FrameItem,
) *assigner_engine_thrift.AppInfo {
	appInfo := plutusModel.GetIOSAppInfo(ctx, item)
	if appInfo == nil {
		return nil
	}

	return &assigner_engine_thrift.AppInfo{
		Score: f.getAppScore(appInfo.Score, maxIOSAppScore),
	}
}

func (f *FillResponseLogic) getVideoWatchNum(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) *int64 {

	if zone.IsNoVideoWatchNumZone(requestCtx.GetBizContext().ZoneID) {
		return nil
	}

	if view := plutusModel.GetCurDateView(ctx, item); view > 0 {
		num := watchNumBase + rand.New(rand.NewSource(plutusModel.GetCreativeID(ctx, item))).Int63n(randUpper)
		num += int64(view)
		return &num
	}
	return nil
}

func (f *FillResponseLogic) constructPackageName(ctx context.Context, item *model.FrameItem) *string {

	if plutusModel.GetIndexAd(ctx, item).GetTargetType() == creativedb.TargetTypeAndroid &&
		plutusModel.GetCreativeInfo(ctx, item).ApkName != "" {
		return typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).ApkName)
	}
	return nil
}

func (f *FillResponseLogic) replace(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	src string,
	sku *skudb.SkuInfo,
) string {
	if src == "" {
		return ""
	}

	i := strings.IndexByte(src, wordPackageStart)
	if i == -1 {
		return src
	}

	var builder strings.Builder
	if i > 0 {
		builder.WriteString(src[:i])
	}

	start := i + 1
	for ; i < len(src); i++ {
		switch src[i] {

		case wordPackageEnd:
			if start != -1 {
				str := f.getGain(ctx, requestCtx, user, src[start:i], sku)
				builder.WriteString(str)
				start = -1
			}

		case wordPackageStart:
			start = i + 1

		default:
			if start == -1 {
				builder.WriteByte(src[i])
			}
		}
	}
	return builder.String()
}

func (f *FillResponseLogic) getGain(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	wordPackage string,
	sku *skudb.SkuInfo,
) string {
	if sku != nil {
		return f.parseGainFromSku(wordPackage, sku)
	}
	return f.parseGainFromKV(ctx, requestCtx, user, wordPackage)
}

func (f *FillResponseLogic) parseGainFromSku(wordPackage string, sku *skudb.SkuInfo) string {
	if sku == nil {
		return ""
	}

	switch wordPackage {
	case subCategory:
		return sku.SubCategoryName
	case thirdCategory:
		return sku.ThirdCategoryName
	case brandName:
		return sku.BrandName
	case h5SkuURL:
		return sku.H5SkuURL
	case huiMaiH5:
		return sku.HuimaiH5URL
	case reH5SkuURL:
		return sku.Reh5SkuURL
	case thirdCategoryURL:
		return sku.ThirdCategoryURL
	case mobileThirdCategoryURL:
		return sku.MobileThirdCategoryURL
	case deepLinkSkuURL:
		return sku.DeepLinkSku
	case huiMaiDeepLink:
		return sku.HuimaiDeepLink
	case reDeepLinkSkuURL:
		return sku.ReDeepLink
	case imgURL:
		return sku.LargeImg
	case imgURL1:
		return sku.ImgIndex1
	case imgURL2:
		return sku.ImgIndex2
	case imgURL3:
		return sku.ImgIndex3
	}

	return ""
}

func (f *FillResponseLogic) parseGainFromKV(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	wordPackage string,
) string {
	switch wordPackage {
	case gaindb.CityName:
		return f.getGainFromKV(ctx, gaindb.CityName, requestCtx.GetBizContext().CityCode)
	case gaindb.ProvinceName:
		return f.getGainFromKV(ctx, gaindb.ProvinceName, requestCtx.GetBizContext().CityCode)
	case gaindb.DateName:
		return f.getGainFromKV(ctx, gaindb.DateName, requestCtx.GetBizContext().Timestamp.Unix())
	case gaindb.MonthName:
		return f.getGainFromKV(ctx, gaindb.MonthName, requestCtx.GetBizContext().Timestamp.Unix())
	case gaindb.WeekName:
		return f.getGainFromKV(ctx, gaindb.WeekName, requestCtx.GetBizContext().Timestamp.Unix())
	case gaindb.GenderName:
		return f.getGainFromKV(ctx, gaindb.GenderName, int64(user.GetBizUser().Gender))
	case gaindb.OSName:
		return f.getGainFromKV(ctx, gaindb.OSName, requestCtx.GetBizContext().PlatformType)
	}
	return ""
}

func (f *FillResponseLogic) getGainFromKV(
	ctx context.Context,
	wordPackageName string,
	wordPackageKey int64,
) string {
	if val, err := f.GainKV.Get(ctx, gaindb.Key{
		WordPackageName: wordPackageName,
		WordPackageKey:  wordPackageKey,
	}); err == nil {
		return val
	}
	return ""
}

func (f *FillResponseLogic) getAppScore(score *float64, max float64) *float64 {
	if score == nil || *score < max {
		return score
	}
	return &max
}
