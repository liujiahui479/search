package dream

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/quickappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
)

type DreamPredictor struct {
	ray           *tokendb.MysqlKV
	defaultConfig *Config
	predictorDB   db.KV[quickappdb.CVRKey, *quickappdb.CVRData]
	fieldTargets  []string
}

func NewDreamPredictor(ray *tokendb.MysqlKV, predictorDB db.KV[quickappdb.CVRKey, *quickappdb.CVRData], fieldTargets []string) (*DreamPredictor, error) {
	dp := &DreamPredictor{
		ray:          ray,
		predictorDB:  predictorDB,
		fieldTargets: fieldTargets,
	}
	if err := apollo.Monitoring("application", "dream_predictor", apollo.ParseAsJSON[Config], &dp.defaultConfig); err != nil {
		return nil, err
	}
	return dp, nil
}

func (dp *DreamPredictor) Do(ctx context.Context, requestCtx *model.FrameRequestContext, items []*model.FrameItem) {
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.HasPredictorResult = true
		if !NeedPredict(item) {
			continue
		}
		dp.fillPredictor(ctx, requestCtx, item)
	}
}

func NeedPredict(item *model.FrameItem) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPM {
		return false
	}
	return true
}

func (dp *DreamPredictor) fillPredictor(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) {
	cvr, ctr := 0.01, 0.01
	cvrQuickDefaultType, ctrQuickDefaultType := "default", "default"
	if dp.defaultConfig != nil {
		defaultCVR, defaultCTR := dp.getDefaultCVRCTR(item)
		if defaultCVR > 0 && defaultCTR > 0 {
			cvr, ctr, cvrQuickDefaultType, ctrQuickDefaultType = dp.getCVRCTR(ctx, requestCtx, item, defaultCVR, defaultCTR)
		}
	}
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.dream_feature.user.%d.ctr", item.GetBizItem().UserID), ctr*text.N100W)
	statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.dream_feature.user.%d.cvr", item.GetBizItem().UserID), cvr*text.N100W)
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)

	costType := pandoraItem.IndexAd.GetBidType()

	switch costType {
	case plutusModel.BidTypeCPC, plutusModel.BidTypeOCPC, plutusModel.BidTypeOCPM:
		for _, target := range dp.fieldTargets {
			switch target {
			case "cvr":
				pandoraItem.RankCVR = cvr
				pandoraItem.ModelCVR = cvr
				pandoraItem.CvrQuickDefaultType = cvrQuickDefaultType
			case "ctr":
				pandoraItem.Ctr = ctr
				pandoraItem.ModelCTR = ctr
				pandoraItem.CtrQuickDefaultType = ctrQuickDefaultType
			}
		}
	}
}

func (dp *DreamPredictor) getDefaultCVRCTR(item *model.FrameItem) (float64, float64) {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	switch pandoraItem.IndexAd.GetTargetType() {
	case creativedb.TargetTypeAndroid, creativedb.TargetTypeIOS:
		if dp.defaultConfig.DownloadCVR > 0 && dp.defaultConfig.DownloadCTR > 0 {
			return dp.defaultConfig.DownloadCVR, dp.defaultConfig.DownloadCTR
		}
	case creativedb.TargetTypeDeeplink:
		if dp.defaultConfig.TuneupCVR > 0 && dp.defaultConfig.TuneupCTR > 0 {
			return dp.defaultConfig.TuneupCVR, dp.defaultConfig.TuneupCTR
		}
	}
	return dp.defaultConfig.CVR, dp.defaultConfig.CTR
}

func (dp *DreamPredictor) getCVRCTR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, defaultCVR, defaultCTR float64) (float64, float64, string, string) {
	rayCVR, rayCTR := dp.getRayCVRCTR(requestCtx, item.GetBizItem().UserID)
	cvrQuickDefaultType := "default"
	ctrQuickDefaultType := "default"

	if rayCTR > 0 && rayCVR > 0 {
		cvrQuickDefaultType = "ray"
		ctrQuickDefaultType = "ray"
		return rayCVR, rayCTR, cvrQuickDefaultType, ctrQuickDefaultType
	}
	cvr, cvrQuickDefaultType := dp.getRealCVR(ctx, requestCtx, item, defaultCVR)
	ctr, ctrQuickDefaultType := dp.getRealCTR(ctx, requestCtx, item, defaultCTR)
	return cvr, ctr, cvrQuickDefaultType, ctrQuickDefaultType
}

func (dp *DreamPredictor) getRealCVR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, defaultCVR float64) (float64, string) {
	cvrKeys := dp.genFeatureKeys(requestCtx, item, fmt.Sprintf("external-public:%d:cvr", dp.defaultConfig.MinClick))
	if len(cvrKeys) == 0 {
		return defaultCVR, "default"
	}
	results := dp.getPredictor(ctx, cvrKeys)
	if len(results) == 0 {
		return defaultCVR, "default"
	}
	for _, result := range results {
		if result == nil {
			continue
		}
		if result.Click < dp.defaultConfig.MinClick || result.Activate < dp.defaultConfig.MinActivate {
			continue
		}
		cvr := float64(result.Activate) / float64(result.Click)
		if cvr < dp.defaultConfig.MinCVR {
			cvr = dp.defaultConfig.MinCVR
		}
		if cvr > dp.defaultConfig.MaxCVR {
			cvr = dp.defaultConfig.MaxCVR
		}
		return cvr, fmt.Sprintf("feature_%d", result.Priority)
	}
	return defaultCVR, "default"
}

func (dp *DreamPredictor) getRealCTR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, defaultCTR float64) (float64, string) {
	ctrKeys := dp.genFeatureKeys(requestCtx, item, fmt.Sprintf("external-public:%d:ctr", dp.defaultConfig.MinCtrView))
	if len(ctrKeys) == 0 {
		return defaultCTR, "default"
	}
	results := dp.getPredictor(ctx, ctrKeys)
	if len(results) == 0 {
		return defaultCTR, "default"
	}
	var ctr float64
	for _, result := range results {
		if result == nil {
			continue
		}
		if result.View < dp.defaultConfig.MinCtrView || result.Click < dp.defaultConfig.MinCtrClick {
			continue
		}
		ctr = float64(result.Click) / float64(result.View)
		if ctr < dp.defaultConfig.MinCtr {
			ctr = dp.defaultConfig.MinCtr
		}
		if ctr > dp.defaultConfig.MaxCtr {
			ctr = dp.defaultConfig.MaxCtr
		}
		return ctr, fmt.Sprintf("feature_%d", result.Priority)
	}
	return defaultCTR, "default"
}

func (dp *DreamPredictor) getPredictor(ctx context.Context, keys []quickappdb.CVRKey) []*quickappdb.CVRData {
	results := make([]*quickappdb.CVRData, 0, len(keys))
	for _, key := range keys {
		cvrData, e := dp.predictorDB.Get(ctx, key)
		if e != nil || cvrData == nil {
			continue
		}
		results = append(results, cvrData)
	}
	return results
}

func (dp *DreamPredictor) genFeatureKeys(requestCtx *model.FrameRequestContext, item *model.FrameItem, key string) []quickappdb.CVRKey {
	keys := make([]quickappdb.CVRKey, 0)
	bizCtx := requestCtx.GetBizContext()

	if bizCtx.BundleID != "" && bizCtx.ThirdZoneID != "" {
		keys = append(keys, quickappdb.CVRKey{
			Key:      fmt.Sprintf("%s:%d:%s:%s", key, item.GetBizItem().UserID, bizCtx.BundleID, bizCtx.ThirdZoneID),
			Priority: 1,
			Type:     1,
		})
	}
	return keys
}

func (dp *DreamPredictor) getRayCVRCTR(requestCtx *model.FrameRequestContext, userID int64) (float64, float64) {
	bizCtx := requestCtx.GetBizContext()
	if bizCtx.BundleID == "" || bizCtx.ThirdZoneID == "" {
		return 0, 0
	}
	data := dp.ray.DreamPredictor(userID)
	if len(data) == 0 {
		return 0, 0
	}
	for _, info := range data {
		if info == nil {
			continue
		}
		if info.ModelCvr == 0 || info.ModelCtr == 0 {
			continue
		}
		if info.PackageName == bizCtx.BundleID && info.PosID == bizCtx.ThirdZoneID && info.Channel == bizCtx.ChannelID {
			return info.ModelCvr, info.ModelCtr
		}
	}
	return 0, 0
}
