package sdk

import (
	"context"
	"encoding/json"
	"math/rand"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/adxdspdb"
	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxorder"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

// @TYPE: fill
type FillThirdSDK struct {
	*model.FrameMappingLogic

	AdxDsp                 *adxdspdb.MysqlKV `inject:"adx_dsp_kv"`
	launchConfig           *map[int64]map[int64][]map[string]string
	rewardVideoConfig      *map[string]map[int64]map[int64][]map[string]string
	rewardVideoMinVersions map[string]string
	trackEncryptKeys       []string
	feedConfig             *map[int64]map[int64]map[int64][]map[string]string
	pcFeedConfig           *map[int64]map[int64]map[int64][]map[string]string
	mFeedConfig            *map[int64]map[int64]map[int64][]map[string]string
}

func (f *FillThirdSDK) InitLogic(name string, config map[string]string) (any, error) {
	f.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	f.MappingFunc = f.fillThirdSDK
	f.trackEncryptKeys = []string{"cv", "ctid", "ctp", "ctk", "vt", "idfaimei", "oaid", "di", "tpid", "androidid", "nt", "clicd", "et", "cc", "ts", "si", "lu", "az", "ut", "pf", "za", "sdk", "dspi", "dn", "as", "oaidh"}
	if err := apollo.Monitoring("application", "sdk_launch", f.parseLaunchSDKConfig, &f.launchConfig); err != nil {
		log.Errorf(context.Background(), "monitoring sdk_launch_config: %s", err)
	}
	if err := apollo.Monitoring("application", "sdk_reward_video", f.parseRewardVideoConfig, &f.rewardVideoConfig); err != nil {
		log.Errorf(context.Background(), "monitoring sdk_reward_video_config: %s", err)
	}
	if err := apollo.Monitoring("application", "sdk_feed", f.parseFeedSDKConfig, &f.feedConfig); err != nil {
		log.Errorf(context.Background(), "monitoring sdk_feed: %s", err)
	}
	if err := apollo.Monitoring("application", "sdk_pc_feed", f.parseFeedSDKConfig, &f.pcFeedConfig); err != nil {
		log.Errorf(context.Background(), "monitoring pcFeedConfig: %s", err)
	}
	if err := apollo.Monitoring("application", "sdk_m_feed", f.parseFeedSDKConfig, &f.mFeedConfig); err != nil {
		log.Errorf(context.Background(), "monitoring mFeedConfig: %s", err)
	}
	f.rewardVideoMinVersions = map[string]string{
		"harmony_reward": "10.97.0",
	}
	return f, nil
}

func (f *FillThirdSDK) parseLaunchSDKConfig(value string) (map[int64]map[int64][]map[string]string, error) {
	var sdkConfig map[int64]map[int64][]map[string]string
	err := json.Unmarshal([]byte(value), &sdkConfig)
	return sdkConfig, err
}

func (f *FillThirdSDK) parseRewardVideoConfig(value string) (map[string]map[int64]map[int64][]map[string]string, error) {
	var sdkConfig map[string]map[int64]map[int64][]map[string]string
	err := json.Unmarshal([]byte(value), &sdkConfig)
	return sdkConfig, err
}

func (f *FillThirdSDK) parseFeedSDKConfig(value string) (map[int64]map[int64]map[int64][]map[string]string, error) {
	var sdkConfig map[int64]map[int64]map[int64][]map[string]string
	err := json.Unmarshal([]byte(value), &sdkConfig)
	return sdkConfig, err
}

func (f *FillThirdSDK) fillThirdSDK(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) error {
	if !f.isFillSDK(requestCtx, user) {
		return nil
	}
	thirdInfo := f.AdxDsp.GetSDK()
	if len(thirdInfo) == 0 {
		return nil
	}
	if !f.checkAd(items, requestCtx.GetBizContext().ZoneID) {
		return nil
	}
	adxContext.AdxContext(requestCtx.GetBizContext().Pandora).ThirdSDKInfo = f.constructSDKs(ctx, requestCtx, user, thirdInfo)
	return nil
}

func (f *FillThirdSDK) isFillSDK(requestCtx *model.FrameRequestContext, user *model.FrameUser) bool {
	pandoraCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	if pandoraCtx.PreFilterReason != "ok" {
		return false
	}

	if requestCtx.GetBizContext().Preview != nil {
		return false
	}

	if user.GetBizUser().VIPType != nil && *user.GetBizUser().VIPType == modelUser.VIPTypeSVIP {
		return false
	}

	if modelZone.IsPcSDKZone(requestCtx.GetBizContext().ZoneID) {
		return f.isPCSDK(requestCtx)
	} else if modelZone.IsMSDKZone(requestCtx.GetBizContext().ZoneID) {
		return f.isMSDK(requestCtx)
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS && requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid && requestCtx.GetBizContext().PlatformType != modelContext.PlatformHarmonyApp {
		return false
	}
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneAppLaunch:
		return f.isLaunchSDK(requestCtx)
	case modelZone.AdZoneAppRewardVideo:
		return f.isRewardVideo(requestCtx)
	case modelZone.AdZoneAppAnswerNewBig, modelZone.AdZoneArticleBottom, modelZone.AdZoneAppQuestionFeed, modelZone.AdZoneAppFollowFeed:
		return f.isFeedSDK(requestCtx)
	}
	return false
}

func (f *FillThirdSDK) isPCSDK(requestCtx *model.FrameRequestContext) bool {

	if f.pcFeedConfig == nil || len(*f.pcFeedConfig) == 0 {
		return false
	}
	return len((*f.pcFeedConfig)[requestCtx.GetBizContext().ZoneID]) > 0
}

func (f *FillThirdSDK) isMSDK(requestCtx *model.FrameRequestContext) bool {
	exp := requestCtx.GetCommonContext().AbMap()["recommend_bu_client_domain:ci_m_ad"]
	if exp != "1" {
		return false
	}

	if f.mFeedConfig == nil || len(*f.mFeedConfig) == 0 {
		return false
	}
	return len((*f.mFeedConfig)[requestCtx.GetBizContext().ZoneID]) > 0
}

func (f *FillThirdSDK) isRewardVideo(requestCtx *model.FrameRequestContext) bool {
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.69.0") {
		return false
	}
	sceneCode := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).SDKSceneCode
	if sceneCode == "" {
		return false
	}

	if f.rewardVideoConfig == nil || len(*f.rewardVideoConfig) == 0 || len((*f.rewardVideoConfig)[sceneCode]) == 0 {
		return false
	}

	if minVersion, ok := f.rewardVideoMinVersions[sceneCode]; ok {
		if !version.Compare(requestCtx.GetBizContext().ClientVersion, minVersion) {
			return false
		}
	}
	return true
}

func (f *FillThirdSDK) isFeedSDK(requestCtx *model.FrameRequestContext) bool {
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.100.0") {
		return false
	}
	if requestCtx.GetBizContext().ZoneID == modelZone.AdZoneAppFollowFeed && !version.Compare(requestCtx.GetBizContext().ClientVersion, "11.7.0") {
		return false
	}

	if f.feedConfig == nil || len(*f.feedConfig) == 0 {
		return false
	}
	return len((*f.feedConfig)[requestCtx.GetBizContext().ZoneID]) > 0
}

func (f *FillThirdSDK) isLaunchSDK(requestCtx *model.FrameRequestContext) bool {

	if requestCtx.GetBizContext().Prefetch {
		return false
	}

	if !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.68.0") {
		return false
	}

	if f.launchConfig == nil || len(*f.launchConfig) == 0 {
		return false
	}
	return true
}

func (f *FillThirdSDK) checkAd(items []*model.FrameItem, zoneID int64) bool {
	if len(items) == 0 {
		return true
	}
	for _, item := range items {
		pandoraItem := adxItem.AdxItem(item.GetBizItem().Pandora)

		if pandoraItem.PartyID == adxItem.PartyIDZplus && zoneID == modelZone.AdZoneAppFollowFeed {
			return false
		}

		if pandoraItem.AdxOrder != nil && pandoraItem.AdxOrder.GetSaleType() == adxorder.SaleTypeRTB {
			return true
		}

		if pandoraItem.PartyID == adxItem.PartyIDPlutus {
			return true
		}
	}
	return false
}

func (f *FillThirdSDK) constructSDKs(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, dsps []*adxdsp.AdxDsp) []*ad_v2.ThirdSDKInfo {
	sdks := make([]*ad_v2.ThirdSDKInfo, 0, len(dsps))
	sceneCode := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).SDKSceneCode
	zoneBidFloor := f.getBidFloor(requestCtx)
	adSDKConfig := f.getSDKConfig(requestCtx, sceneCode)
	if len(adSDKConfig) == 0 {
		return sdks
	}
	exp := requestCtx.GetCommonContext().AbMap()["recommend_bu_client_domain:ci_m_ad"]
	for _, dsp := range dsps {
		sdkConfig, ok := adSDKConfig[dsp.ID]
		if !ok {
			continue
		}
		sdkPlatformConfig, ok := sdkConfig[requestCtx.GetBizContext().PlatformType]
		if !ok {
			continue
		}
		for _, sdk := range sdkPlatformConfig {
			positionID := sdk["position_id"]
			appID := sdk["app_id"]
			deliverRate, ok := sdk["deliver_rate"]
			if ok && deliverRate == "0" {
				continue
			}
			if ok && rand.Intn(100) > cast.ToInt(deliverRate) {
				continue
			}

			if dsp.ID == adxdsp.DspIDBaiduSDK && user.GetBizUser().DeviceInfo.OsVersion == "16" {
				continue
			}

			if dsp.ID == adxdsp.DspIDKuaishouSDK && !version.Compare(requestCtx.GetBizContext().ClientVersion, "10.103.0") {
				continue
			}

			if dsp.ID == adxdsp.DspIDBaiduSDK && (modelZone.IsMSDKZone(requestCtx.GetBizContext().ZoneID) || modelZone.IsPcSDKZone(requestCtx.GetBizContext().ZoneID)) {
				if exp != "1" {
					continue
				}
			}

			sdks = append(sdks, &ad_v2.ThirdSDKInfo{
				DspID:      dsp.ID,
				PositionID: positionID,
				AppID:      appID,
				Tracks:     f.constructTracks(ctx, requestCtx, user, dsp, positionID),
				BidFloor:   zoneBidFloor,
				SceneCode:  sceneCode,
				BrandName:  dsp.GetBrandName(),
				BrandLogo:  dsp.GetBrandLogo(),
			})
		}
	}
	return sdks
}

func (f *FillThirdSDK) getBidFloor(requestCtx *model.FrameRequestContext) int64 {
	pandoraCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	zoneBidFloor := pandoraCtx.AdxAdZone.GetBidFloorPrice(requestCtx.GetBizContext().PlatformType)
	zoneID := requestCtx.GetBizContext().ZoneID
	if zoneBidFloor == 0 && zoneID == modelZone.AdZoneAppLaunch {
		zoneBidFloor = 500
	}
	if zoneID == modelZone.AdZoneAppRewardVideo {
		return int64(config.GetInt("reward_video_bid_floor", 1000))
	}
	return zoneBidFloor
}

func (f *FillThirdSDK) getSDKConfig(requestCtx *model.FrameRequestContext, sceneCode string) map[int64]map[int64][]map[string]string {
	switch requestCtx.GetBizContext().ZoneID {
	case modelZone.AdZoneAppLaunch:
		return *f.launchConfig
	case modelZone.AdZoneAppRewardVideo:
		return (*f.rewardVideoConfig)[sceneCode]
	case modelZone.AdZoneAppAnswerNewBig, modelZone.AdZoneArticleBottom, modelZone.AdZoneAppQuestionFeed, modelZone.AdZoneAppFollowFeed:
		return (*f.feedConfig)[requestCtx.GetBizContext().ZoneID]
	}
	if modelZone.IsPcSDKZone(requestCtx.GetBizContext().ZoneID) {
		return (*f.pcFeedConfig)[requestCtx.GetBizContext().ZoneID]
	} else if modelZone.IsMSDKZone(requestCtx.GetBizContext().ZoneID) {
		return (*f.mFeedConfig)[requestCtx.GetBizContext().ZoneID]
	}
	return nil
}
