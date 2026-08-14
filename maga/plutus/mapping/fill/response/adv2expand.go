package response

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/spf13/cast"
)

const (
	apkMarketDirectClose = 0
	apkMarketDirectOpen  = 1
)

func (f *FillResponseLogic) getAdV2Expand(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) *ad_v2.Expand {
	expand := ad_v2.NewExpand()
	expand.DisplayAdvertisingTag = typeconv.ToPointer(f.isDisplayAdvertisingTag(requestCtx.GetBizContext().ZoneID, plutusModel.GetCreativeInfo(ctx, item).AdSign))
	expand.LandPrefetch = false
	expand.DownloadSilent = typeconv.ToPointer(false)
	expand.IsNewWebview = typeconv.ToPointer(true)
	expand.IsCdnSpeeding = typeconv.ToPointer(false)
	expand.CdnMap = f.constructCdnMap(ctx, requestCtx, item)
	expand.IsApkMarketDirect = typeconv.ToPointer(plutusModel.GetCreativeInfo(ctx, item).IsApkMarketDirect == apkMarketDirectOpen)
	expand.MarketName, expand.MarketPrefix = f.constructMarket(ctx, requestCtx, user)
	expand.Interactive = f.constructInteractive(ctx, item)
	expand.Extra = f.constructExtra(ctx, requestCtx, item)
	expand.DownloadInfo = f.constructDownloadInfo(ctx, item)
	expand.AdLogoType = f.constructAdLogoType(plutusModel.GetCreativeInfo(ctx, item).AdSign)
	expand.Caid = f.constructCaid(ctx, requestCtx, user)
	expand.ApkMarketDirectLink = f.constructApkMarketDirectLink(ctx, expand.GetIsApkMarketDirect(), plutusModel.GetCreativeInfo(ctx, item).ApkName, user.GetBizUser().DeviceInfo.Brand)
	expand.MarketDeepLink = f.constructMarketDeepLink(ctx, expand.GetIsApkMarketDirect(), plutusModel.GetCreativeInfo(ctx, item).ApkName, user.GetBizUser().DeviceInfo.Brand)

	return expand
}

func (f *FillResponseLogic) constructMarket(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) (*string, *string) {
	if user.GetBizUser().DeviceInfo.Brand == "" {
		return nil, nil
	}

	name, prefix := GetMarketPacketAndPrefixByBrand(user.GetBizUser().DeviceInfo.Brand)
	if name != "" && prefix != "" {
		return &name, &prefix
	}
	return nil, nil
}

func (f *FillResponseLogic) constructInteractive(ctx context.Context, item *model.FrameItem) *ad_v2.Interactive {
	ret := ad_v2.NewInteractive()

	ret.DeliverTime = typeconv.ToPointer("25 分钟前")

	ret.SlideTimeOne, ret.SlideTimeTwo, ret.SlideEnd = f.getVideoComponent(ctx, plutusModel.GetCreativeID(ctx, item))
	ret.DeepLinkJumpTime = f.getDeepLinkJumpTime(ctx)

	var browse, comment, participate int64
	targetType := plutusModel.GetIndexAd(ctx, item).GetTargetType()
	if targetType != creativedb.TargetTypeArticle &&
		targetType != creativedb.TargetTypeNative {
		browse = int64(plutusModel.GetCurDateView(ctx, item))
		if targetType == creativedb.TargetTypeIOS {
			if appInfo := plutusModel.GetIOSAppInfo(ctx, item); appInfo != nil && appInfo.Comment != nil {
				comment = *appInfo.Comment
			}
		} else if targetType != creativedb.TargetTypeAndroid {
			participate = int64(plutusModel.GetCurDateClick(ctx, item))
		}
	}

	if browse <= 0 {
		return ret
	}

	ret.BrowseString = f.numberAbbreviation(browse)
	if participate > 0 {
		ret.ParticipateString = f.numberAbbreviation(participate)
	}
	if comment > 0 && comment < browse {
		ret.CommentString = f.numberAbbreviation(comment)
	}
	return ret
}

func (f *FillResponseLogic) getVideoComponent(ctx context.Context, creativeID int64) (*int64, *int64, *bool) {

	if token, err := tokendb.GetVideoComponent(f.Ray, ctx, creativeID); err == nil && token != nil && token.Slide != nil {
		return &token.Slide.SlideTimeOne, &token.Slide.SlideTimeTwo, &token.Slide.SlideEnd
	}

	if token, err := tokendb.GetVideoComponentAll(f.Ray, ctx); err == nil && token != nil && token.Slide != nil {
		return &token.Slide.SlideTimeOne, &token.Slide.SlideTimeTwo, &token.Slide.SlideEnd
	}

	s1, s2, se := int64(-1), int64(-1), false
	return &s1, &s2, &se
}

func (f *FillResponseLogic) getDeepLinkJumpTime(ctx context.Context) *int64 {
	if value := tokendb.GetDeepLinkJumpTimeAll(f.Ray, ctx); value != 0 {
		return &value
	}
	return nil
}

//nolint:mnd
func (f *FillResponseLogic) numberAbbreviation(num int64) *string {
	scale := make([]float64, 0, 4)
	for i := 0; i < 4; i++ {
		scale = append(scale, math.Pow(10000, float64(i)))
	}
	names := []string{
		" ", " 万", " 亿", " 万亿",
	}

	for i := len(scale) - 1; i >= 0; i-- {
		target := float64(num) / scale[i]
		if target < 1 {
			continue
		}
		if target < 100 && int(target*10)%10 != 0 {
			tmp, _ := strconv.ParseFloat(fmt.Sprintf("%.1f", target), 64)
			if int(tmp*10)%10 != 0 {
				return typeconv.ToPointer(fmt.Sprintf("%.1f%s", target, names[i]))
			}
		}
		return typeconv.ToPointer(fmt.Sprintf("%.0f%s", target, names[i]))
	}
	return typeconv.ToPointer("")
}

func (f *FillResponseLogic) constructExtra(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) map[string]string {
	extra := make(map[string]string)
	if modelZone.IsRewardZone(requestCtx.GetBizContext().ZoneID) {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		rewardCount, duration := f.calculateRewardCount(pandoraItem.Price, requestCtx.GetBizContext().ZoneID)
		if duration == 0 {
			duration = 5
		}
		pandoraItem.RewardCount = rewardCount
		extra["view_duration"] = cast.ToString(duration)
		extra["reward_count"] = cast.ToString(rewardCount)
	}
	advertiserID := plutusModel.GetUserID(ctx, item)
	if f.isXiaomiDeeplinkUser(ctx, advertiserID) {
		extra["deeplink_xiaomi_switch"] = "1"
	}
	extra["sign"] = plutusModel.GetDeliverID(ctx, item)
	extra["parameters"] = f.getParameters(ctx, requestCtx, item)

	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneZhiMengFeed {
		extra["advertiser_id"] = strconv.FormatInt(advertiserID, 10)
	}
	return extra
}

func (f *FillResponseLogic) calculateRewardCount(cost float64, zoneID int64) (int64, int64) {
	rewardRate, maxCount, duration := f.getRewardRate(zoneID)
	if rewardRate == 0 {
		log.Errorf(context.Background(), "rewardRate is 0 for zoneID: %d, cost: %v", zoneID, cost)
		return 0, duration
	}
	countFloat := cost / 100 * float64(rewardRate) * 100
	count := int64(math.Round(countFloat))

	if count < 1 {
		count = 1
	} else if count > maxCount {
		count = maxCount
	}
	return count, duration
}

func (f *FillResponseLogic) getRewardRate(zoneID int64) (int, int64, int64) {
	if f.RewardConfig == nil || *f.RewardConfig == nil {
		return 0, 0, 0
	}
	rcfg := (*f.RewardConfig)[zoneID]
	if rcfg == nil {
		return 0, 0, 0
	}
	return rcfg.Rate, rcfg.MaxCount, rcfg.Duration
}

func (f *FillResponseLogic) isXiaomiDeeplinkUser(ctx context.Context, advertiserID int64) bool {
	if tokenV, err := tokendb.GetXiaomiDeeplink(f.Ray, ctx, advertiserID); err == nil && tokenV != nil {
		return true
	}
	return false
}

func (f *FillResponseLogic) getParameters(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	item *model.FrameItem,
) string {
	rst := fmt.Sprintf(f.ParametersURL, plutusModel.GetCreativeID(ctx, item),
		plutusModel.GetCampaignID(ctx, item), plutusModel.GetAdID(ctx, item),
		requestCtx.GetBizContext().ZoneID, requestCtx.GetBizContext().PVID)
	rst = fmt.Sprintf("plugcb=%s", url.QueryEscape(rst))
	return rst
}

const (
	canvasLanding = "%s.fill.canvas_landing.%d.count"
	downloadEmpty = "%s.fill.download.empty.%d.count"
)

func (f *FillResponseLogic) constructDownloadInfo(ctx context.Context, item *model.FrameItem) *ad_v2.DownloadInfo {

	if f.isCanvasLandingURL(plutusModel.GetCreativeInfo(ctx, item).LandingURL) {
		statsd.Increment(fmt.Sprintf(canvasLanding, zae.Service(), plutusModel.GetCreativeID(ctx, item)))
		return nil
	}

	appInfo := plutusItem.PlutusItem(item.GetBizItem().Pandora).AndroidAppInfo
	if appInfo == nil {
		statsd.Increment(fmt.Sprintf(downloadEmpty, zae.Service(), plutusModel.GetCreativeID(ctx, item)))
		return nil
	}
	if len(appInfo.GetAppPrivacyURL()) == 0 || len(appInfo.GetAppPermissionsURL()) == 0 ||
		len(appInfo.GetAppVersion()) == 0 || len(appInfo.GetDeveloper()) == 0 || len(appInfo.GetAppName()) == 0 {
		statsd.Increment(fmt.Sprintf(downloadEmpty, zae.Service(), plutusModel.GetCreativeID(ctx, item)))
		return nil
	}

	return &ad_v2.DownloadInfo{
		AppPrivacyURL:     appInfo.AppPrivacyURL,
		AppPermissionsURL: appInfo.AppPermissionsURL,
		AppVersion:        appInfo.AppVersion,
		Developer:         appInfo.Developer,
		AppName:           appInfo.AppName,
		AppDesc:           appInfo.Description,
	}
}

func (f *FillResponseLogic) constructAdLogoType(adSign int64) *int64 {
	if adSign == zone.AdSignAdStory {
		return typeconv.ToPointer(int64(1))
	}
	return nil
}

func (f *FillResponseLogic) constructCaid(
	ctx context.Context,
	requestCtx *model.FrameRequestContext, user *model.FrameUser,
) *string {
	var buf bytes.Buffer

	caids := user.GetBizUser().DeviceInfo.CAIDs
	if len(caids) == 0 {
		return nil
	}

	buf.WriteString(caids[0].String())
	if buf.Len() > 0 {
		buf.WriteString("|")
	}

	if len(caids) == modelUser.CaidLen {
		buf.WriteString(caids[1].String())
	}
	if buf.Len() > 0 {
		return typeconv.ToPointer(buf.String())
	}
	return nil
}

func (f *FillResponseLogic) constructApkMarketDirectLink(ctx context.Context, isApkMarketDirect bool, apkName string, manufacturer string) *string {
	if !isApkMarketDirect || manufacturer == "" || len(apkName) == 0 || !f.MiGenerateMarketDirectLinkTools.IsMiBrand(manufacturer) {
		return nil
	}
	link, err := f.MiGenerateMarketDirectLinkTools.GenerateMarketDirectLink(apkName)
	if err != nil {
		log.Errorf(ctx, "GenerateMarketDirectLink error %s", err)
		return nil
	}

	return typeconv.ToPointer(link)
}

func (f *FillResponseLogic) constructMarketDeepLink(ctx context.Context, isApkMarketDirect bool, apkName string, manufacturer string) *string {
	if len(apkName) == 0 || manufacturer == "" || !isApkMarketDirect {
		return nil
	}
	brand := strings.ToLower(manufacturer)
	if brand == "xiaomi" || brand == "redmi" {
		link, err := f.MiGenerateMarketDirectLinkTools.GenerateMarketDirectLink(apkName)
		if err != nil {
			log.Errorf(ctx, "constructMarketDeepLink GenerateMarketDirectLink error %s", err)
			return nil
		}
		return typeconv.ToPointer(link)
	}
	var scheme string
	switch brand {
	case "oppo", "realme":
		scheme = "oppomarket"
	case "vivo":
		scheme = "vivomarket"
	default:
		scheme = "market"
	}
	return typeconv.ToPointer(fmt.Sprintf("%s://details?id=%s", scheme, apkName))
}
