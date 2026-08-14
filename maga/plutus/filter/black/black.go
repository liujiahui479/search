package black

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	excludeAdvertiserIDsKey = "excludeAdvertiserIDs"
	apolloSingleDates       = "single_dates"
)

const (
	metricBlackReason = "plutus-adserver-tower.black.zone.%s.user.%d.reason.%s.count"
)

// @TYPE: filter
type BlackFilterLogic struct {
	TokenKV  db.KV[tokendb.PlutusTokenKey, *tokendb.PlutusToken] `inject:"tokenKV"`
	XGConfig *xgconfig.XGConfig                                  `inject:"xg_config"`

	bPuMember               map[int64]struct{}
	zmNovelCreativeIDs      map[int64]struct{}
	zmNovelCrowdPackageIDs  []int64
	singleDates             *[]string
	qaChannel               *[]int64
	channelQa               *[]int64
	channelBlack            *map[int64][]int64
	channelTargetAdvertiser *map[string][]int64
}

func (b *BlackFilterLogic) Load(ctx context.Context, name string, config map[string]string) error {
	b.bPuMember = ParseBPU()
	b.zmNovelCreativeIDs = ZMNovelCreatives(ctx, config["ZM_NOVEL_CREATIVE"])
	b.zmNovelCrowdPackageIDs = ZMNovelCrowdPackageIDs(ctx, config["ZM_NOVEL_CROWD"])
	if err := apollo.Monitoring("application", apolloSingleDates, parseSingleDates, &b.singleDates); err != nil {
		log.Fatal(context.Background(), "monitoring single_dates: ", err)
	}
	if err := apollo.Monitoring("ssp_config", "qa_channel", apollo.ParseAsJSON[[]int64], &b.qaChannel); err != nil {
		log.Fatal(context.Background(), "monitoring qa_channel: ", err)
	}
	if err := apollo.Monitoring("ssp_config", "channel_black_user_id", apollo.ParseAsJSON[map[int64][]int64], &b.channelBlack); err != nil {
		log.Fatal(context.Background(), "monitoring channel_black: ", err)
	}
	if err := apollo.Monitoring("ssp_config", "channel_qa", apollo.ParseAsJSON[[]int64], &b.channelQa); err != nil {
		log.Fatal(context.Background(), "monitoring channel_qa: ", err)
	}
	if err := apollo.Monitoring("ssp_config", "channel_target_advertiser", apollo.ParseAsJSON[map[string][]int64], &b.channelTargetAdvertiser); err != nil {
		log.Fatal(context.Background(), "monitoring channelTargetAdvertiser: ", err)
	}
	return nil
}

func (b *BlackFilterLogic) ProcessFilter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	if !b.checkContentClassify(requestCtx) {
		return nil, nil
	}
	bizContext := requestCtx.GetBizContext()
	plutusCtx := plutusContext.PlutusContext(bizContext.Pandora)
	brq := &BlackRequestParam{
		ZoneID:            requestCtx.GetBizContext().ZoneID,
		DeviceID:          plutusContext.PlutusContext(bizContext.Pandora).DeviceID,
		CityCode:          requestCtx.GetBizContext().CityCode,
		BrushNum:          bizContext.UserBrushNum,
		TimestampUnix:     requestCtx.GetBizContext().Timestamp.Unix(),
		UserType:          plutusModel.GetUserType(ctx, user),
		MemberID:          plutusModel.GetMemberID(ctx, user),
		AdvertiserBlack:   plutusCtx.AdvertiserBlack,
		ProductIDBlack:    plutusCtx.ProductIDBlack,
		ProductUIDBlack:   plutusCtx.ProductUIDBlack,
		IndustryBlack:     plutusCtx.IndustryBlack,
		SupportTargetType: plutusCtx.SupportTargetType,
	}
	channelID := requestCtx.GetBizContext().ChannelID
	thirdZoneID := requestCtx.GetBizContext().ThirdZoneID
	bundleID := requestCtx.GetBizContext().BundleID
	results := make([]*model.FrameItem, 0, len(items))
	statsZone := ""
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		statsZone = strconv.FormatInt(requestCtx.GetBizContext().ZoneID, 10)
	} else {
		if thirdZoneID != "" {
			statsZone = thirdZoneID
		} else {
			statsZone = strconv.FormatInt(requestCtx.GetBizContext().ZoneID, 10)
		}
	}

	for _, item := range items {
		if !b.checkAdvertiser(ctx, brq, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "advertiser")
			continue
		}
		if !b.checkProduct(ctx, brq, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "product_id")
			continue
		}
		if !b.checkIndustry(ctx, requestCtx, brq, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "iphone_it")
			continue
		}
		if !b.checkVideo(ctx, requestCtx, brq, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "pu_video")
			continue
		}
		if !b.checkEdu(ctx, brq, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "edu_rate")
			continue
		}
		if !b.checkFloatCorner(ctx, item, plutusCtx.ContextArticleID, plutusCtx.ContextAnswerID, brq.ZoneID) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "float_corner")
			continue
		}
		if !b.quickAPP(channelID, item, brq.ZoneID) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "quick_app")
			continue
		}
		if !b.channelBlackUserID(brq.ZoneID, channelID, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "channel_black_user_id")
			continue
		}
		if !b.dreamBlackPackageName(requestCtx, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "dream_black_package_name")
			continue
		}
		if !b.zonePackageWhite(brq.ZoneID, thirdZoneID, bundleID, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "dream_white_bundle_id")
			continue
		}
		if !b.zonePackageBlack(brq.ZoneID, thirdZoneID, bundleID, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "dream_black_bundle_id")
			continue
		}
		if !b.checkNewAPPList(requestCtx, user, item, brq.ZoneID) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "new_app_list")
			continue
		}
		if !b.checkPackageName(requestCtx, item, brq.ZoneID) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "live_app_name")
			continue
		}
		if !b.channelQuickAPP(channelID, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "quick_app_channel")
			continue
		}
		if !b.checkInstalledApp(channelID, requestCtx, user, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "installed_app")
			continue
		}
		if !b.channelTarget(channelID, brq.ZoneID, thirdZoneID, item) {
			b.stateBlackReason(statsZone, item.GetBizItem().UserID, "channel_target_advertiser")
			continue
		}
		results = append(results, item)
	}
	return results, nil
}

func (b *BlackFilterLogic) quickAPP(channelID int64, item *model.FrameItem, zoneID int64) bool {
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() != creativedb.TargetTypeQuickApp {
		return true
	}
	if zoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	qac := b.qaChannel
	if qac == nil {
		return false
	}
	return slices.Contains(*qac, channelID)
}

func (b *BlackFilterLogic) channelQuickAPP(channelID int64, item *model.FrameItem) bool {
	cqa := b.channelQa
	if cqa == nil || len(*cqa) == 0 {
		return true
	}
	if !slices.Contains(*cqa, channelID) {
		return true
	}
	return plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType() == creativedb.TargetTypeQuickApp
}

func (b *BlackFilterLogic) channelBlackUserID(zone int64, channelID int64, item *model.FrameItem) bool {
	blackUserID := b.channelBlack
	if blackUserID == nil || channelID == 0 {
		return true
	}
	qac, ok := (*blackUserID)[channelID]
	if !ok {
		return true
	}

	return !slices.Contains(qac, item.GetBizItem().UserID)
}

func (b *BlackFilterLogic) dreamBlackPackageName(requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {

	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	blackPackages := requestCtx.GetBizContext().Headers["dream_black_packages"]
	if len(blackPackages) == 0 {
		return true
	}

	var apkName string
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.CreativeInfo != nil {
		apkName = pandoraItem.CreativeInfo.ApkName
	}
	if apkName == "" {
		return true
	}
	return !slices.Contains(strings.Split(blackPackages, ","), strings.ToLower(apkName))
}

func (b *BlackFilterLogic) zonePackageWhite(zone int64, thirdZoneID string, bundleID string, item *model.FrameItem) bool {
	if zone != modelZone.AdZoneZhiMengFeed || thirdZoneID == "" || b.XGConfig.UserZonePackageWhite() == nil {
		return true
	}
	white := b.XGConfig.UserZonePackageWhite()
	if len(white) == 0 || len(white[item.GetBizItem().UserID]) == 0 {
		return true
	}
	whitePKGs := white[item.GetBizItem().UserID][thirdZoneID]
	if len(whitePKGs) == 0 {
		return false
	}
	return slices.Contains(whitePKGs, bundleID)
}

func (b *BlackFilterLogic) zonePackageBlack(zone int64, thirdZoneID string, bundleID string, item *model.FrameItem) bool {
	if zone != modelZone.AdZoneZhiMengFeed || thirdZoneID == "" || bundleID == "" || b.XGConfig.UserZonePackageBlack() == nil {
		return true
	}
	black := b.XGConfig.UserZonePackageBlack()
	bundleBlack := black[item.GetBizItem().UserID][thirdZoneID]
	if len(bundleBlack) == 0 {
		return true
	}

	return !slices.Contains(bundleBlack, bundleID)
}

func (b *BlackFilterLogic) stateBlackReason(zone string, userID int64, reason string) {
	statsd.Increment(fmt.Sprintf(metricBlackReason, zone, userID, reason))
}

func (b *BlackFilterLogic) checkFloatCorner(ctx context.Context, item *model.FrameItem, articleID, answerID, zoneID int64) bool {
	if zoneID != modelZone.AdZoneFloatCorner {
		return true
	}
	ret := true
	if articleID > 0 {
		ret = tokendb.FloatCornerBlackContentID(ctx, b.TokenKV, item.GetBizItem().UserID, articleID, "article")
	} else if answerID > 0 {
		ret = tokendb.FloatCornerBlackContentID(ctx, b.TokenKV, item.GetBizItem().UserID, answerID, "answer")
	}
	return ret
}

func (b *BlackFilterLogic) checkPackageName(requestCtx *model.FrameRequestContext, item *model.FrameItem, zoneID int64) bool {
	if requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo == nil {
		return true
	}
	pkgName := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
	bundleID := requestCtx.GetBizContext().BundleID
	if pkgName == "" || bundleID == "" {
		return true
	}
	return pkgName != bundleID
}

func (b *BlackFilterLogic) checkInstalledApp(channelID int64, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem) bool {
	if channelID != 1968 && channelID != 2016 {
		return true
	}

	targetType := plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetTargetType()
	if targetType != creativedb.TargetTypeAndroid && targetType != creativedb.TargetTypeIOS {
		return true
	}

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.CreativeInfo == nil {
		return true
	}
	pkgName := pandoraItem.CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
	if pkgName == "" {
		return true
	}

	return !slices.Contains(user.GetBizUser().InstalledAPPList, pkgName)
}

func (b *BlackFilterLogic) checkNewAPPList(requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, zoneID int64) bool {
	channelID := requestCtx.GetBizContext().ChannelID
	if channelID != 1710 || requestCtx.GetBizContext().ZoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	if len(user.GetBizUser().NewInstalledAPPList) == 0 {
		return true
	}
	if plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo == nil {
		return false
	}
	pkgName := plutusItem.PlutusItem(item.GetBizItem().Pandora).CreativeInfo.GetPackageName(requestCtx.GetBizContext().PlatformType)
	return slices.Contains(user.GetBizUser().NewInstalledAPPList, pkgName)
}

func (b *BlackFilterLogic) channelTarget(channelID int64, zoneID int64, thirdZoneID string, item *model.FrameItem) bool {
	if zoneID != modelZone.AdZoneZhiMengFeed {
		return true
	}
	cfg := b.channelTargetAdvertiser
	if cfg == nil || len(*cfg) == 0 {
		return true
	}
	key := fmt.Sprintf("%d:%s", channelID, thirdZoneID)
	advertisers, ok := (*cfg)[key]
	if !ok || len(advertisers) == 0 {
		return true
	}
	return slices.Contains(advertisers, item.GetBizItem().UserID)
}

func ZMNovelCreatives(ctx context.Context, s string) map[int64]struct{} {
	if s == "" {
		return make(map[int64]struct{})
	}

	ret := make(map[int64]struct{})
	if err := json.Unmarshal([]byte(s), &ret); err != nil {
		log.Errorf(ctx, "ZMNovelCreatives Unmarshal s: %s, err: %s", s, err)
		return nil
	}
	return ret
}

func ZMNovelCrowdPackageIDs(ctx context.Context, s string) []int64 {
	if s == "" {
		return nil
	}

	ret := make([]int64, 0)
	if err := json.Unmarshal([]byte(s), &ret); err != nil {
		log.Errorf(ctx, "ZMNovelCrowdPackageIDs Unmarshal s: %s, err: %s", s, err)
		return nil
	}
	return ret
}

func parseSingleDates(str string) ([]string, error) {
	var ss []string
	e := json.Unmarshal([]byte(str), &ss)
	return ss, e
}
