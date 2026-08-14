package strategypredictor

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/quickappdb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/response/text"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	defaultCVR = 0.15
	defaultCTR = 0.1
)

type StrategyPredictor struct {
	cvrDB         db.KV[quickappdb.CVRKey, *quickappdb.CVRData]
	Ray           *tokendb.MysqlKV
	defaultConfig *Config
}

func NewStrategyPredictor(cvrDB db.KV[quickappdb.CVRKey, *quickappdb.CVRData], ray *tokendb.MysqlKV, defaultConfig *Config) *StrategyPredictor {
	return &StrategyPredictor{
		cvrDB:         cvrDB,
		Ray:           ray,
		defaultConfig: defaultConfig,
	}
}

func (p *StrategyPredictor) Predict(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem, predictFields []string) {
	if len(predictFields) == 0 {
		return
	}
	for _, item := range items {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPM {
			continue
		}

		p.fillValue(ctx, requestCtx, item, predictFields)
	}

	return
}

func (p *StrategyPredictor) fillValue(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, predictFields []string) {
	var ctr, cvr float64
	if p.defaultConfig != nil {
		fcvr, fctr := p.getCTRCVR(ctx, requestCtx, item, predictFields)
		statsd.Increment(fmt.Sprintf(qaHistory, zae.Service(), item.GetBizItem().CreativeID, "feature"))
		if fcvr > 0 {
			cvr = fcvr
		}
		if fctr > 0 {
			ctr = fctr
		}
	}

	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	for _, field := range predictFields {
		switch field {
		case "cvr":
			if cvr == 0 {
				cvr = defaultCVR
			}
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.quick_feature.user.%d.cvr", item.GetBizItem().UserID), cvr*text.N100W)
			pandoraItem.RankCVR = cvr
			pandoraItem.ModelCVR = cvr
		case "ctr":
			if ctr == 0 {
				ctr = defaultCTR
			}
			statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver.quick_feature.user.%d.ctr", item.GetBizItem().UserID), ctr*text.N100W)
			pandoraItem.Ctr = ctr
			pandoraItem.ModelCTR = ctr
		}
	}
}

func (p *StrategyPredictor) getDefaultData() (float64, float64) {
	if p.defaultConfig == nil {
		return 0, 0
	}
	return p.defaultConfig.CVR, p.defaultConfig.CTR
}

func (p *StrategyPredictor) getCTRCVR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, predictFields []string) (float64, float64) {
	var cvr, ctr float64
	rayCVR, rayCTR := p.getRayCVRCTR(requestCtx, item.GetBizItem().UserID)
	dCVR, dCTR := p.getDefaultCTRCVR(requestCtx, item)

	for _, field := range predictFields {
		switch field {
		case "cvr":
			cvr = p.predictCvr(ctx, requestCtx, item, rayCVR, dCVR)
		case "ctr":
			ctr = p.predictCtr(ctx, requestCtx, item, rayCTR, dCTR)
		}
	}
	return cvr, ctr
}

func (p *StrategyPredictor) predictCtr(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, rayCtr float64, defaultCtr float64) float64 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraItem.CtrQuickDefaultType = "default"
	if rayCtr > 0 {
		pandoraItem.CtrQuickDefaultType = "ray"
		return rayCtr
	}
	return p.getCTR(ctx, requestCtx, item, defaultCtr)
}

func (p *StrategyPredictor) predictCvr(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, rayCvr float64, defaultCvr float64) float64 {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	pandoraItem.CvrQuickDefaultType = "default"
	if rayCvr > 0 {
		pandoraItem.CvrQuickDefaultType = "ray"
		return rayCvr
	}
	return p.getCVR(ctx, requestCtx, item, defaultCvr)
}

func (p *StrategyPredictor) getDefaultCTRCVR(requestCtx *model.FrameRequestContext, item *model.FrameItem) (float64, float64) {

	rayPositionCVR, rayPositionCTR := p.getRayPositionCVRCTR(requestCtx, item.GetBizItem().UserID)
	if rayPositionCVR > 0 && rayPositionCTR > 0 {
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		pandoraItem.CvrQuickDefaultType = "default_position"
		pandoraItem.CtrQuickDefaultType = "default_position"
		return rayPositionCVR, rayPositionCTR
	}

	return p.getDefaultData()
}

func (p *StrategyPredictor) getCTR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, defaultCTR float64) float64 {
	var ctr float64

	ctr = p.getRealCTR(ctx, requestCtx, item)
	if ctr > 0 {
		return ctr
	}
	return defaultCTR
}

func (p *StrategyPredictor) getRealCTR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) float64 {
	ctrKeys := p.genFeatureKes(requestCtx, item, fmt.Sprintf("%d:ctr", p.defaultConfig.MinCtrView))
	bizCtx := requestCtx.GetBizContext()
	if bizCtx.BundleID != "" && bizCtx.ThirdZoneID != "" && plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).EcpmThresholdLevel == plutusContext.EcpmThresholdLevelHighValue {
		ctrKeys = append(ctrKeys, quickappdb.CVRKey{
			Key:      fmt.Sprintf("ad-effect:quick-app:%d:ctr:%d:%s:%s:%d", p.defaultConfig.MinCtrView, item.GetBizItem().UserID, bizCtx.BundleID, bizCtx.ThirdZoneID, plutusContext.EcpmThresholdLevelHighValue),
			Priority: 0,
			Type:     2,
		})
	}
	if len(ctrKeys) == 0 {
		return 0
	}
	results := p.getFeatureToDB(ctx, ctrKeys)
	if len(results) == 0 {
		return 0
	}
	p.sortFeatureCVR(results)

	var ctr float64
	for _, result := range results {
		if result == nil {
			continue
		}
		if result.View < p.defaultConfig.MinCtrView || result.Click < p.defaultConfig.MinCtrClick {
			continue
		}
		ctr = float64(result.Click) / float64(result.View)

		if ctr < p.defaultConfig.MinCtr {
			ctr = p.defaultConfig.MinCtr
		}
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		if result.Priority == 1 {
			pandoraItem.QuickPriceNeedExplore = true
		}
		pandoraItem.CtrQuickDefaultType = fmt.Sprintf("feature_%d", result.Priority)
		statsd.Increment(fmt.Sprintf("plutus-adserver.quick_feature_predicter.user.%d.priority.%d.ctr", item.GetBizItem().UserID, result.Priority))

		return ctr
	}
	return 0
}

func (p *StrategyPredictor) getCVR(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem, defaultCVR float64) float64 {
	cvrKeys := p.genFeatureKes(requestCtx, item, fmt.Sprintf("%d:cvr", p.defaultConfig.MinClick))
	if len(cvrKeys) == 0 {
		return defaultCVR
	}
	results := p.getFeatureToDB(ctx, cvrKeys)
	if len(results) == 0 {
		return defaultCVR
	}
	p.sortFeatureCVR(results)
	for _, result := range results {
		if result == nil {
			continue
		}
		if result.Click < p.defaultConfig.MinClick || result.Activate < p.defaultConfig.MinActivate {
			continue
		}
		cvr := float64(result.Activate) / float64(result.Click)
		if cvr < p.defaultConfig.MinCVR {
			cvr = p.defaultConfig.MinCVR
		}
		if cvr > p.defaultConfig.MaxCVR {
			cvr = p.defaultConfig.MaxCVR
		}
		plutusItem.PlutusItem(item.GetBizItem().Pandora).CvrQuickDefaultType = fmt.Sprintf("feature_%d", result.Priority)
		statsd.Increment(fmt.Sprintf("plutus-adserver.quick_feature_predicter.user.%d.priority.%d.cvr", item.GetBizItem().UserID, result.Priority))
		return cvr
	}
	return defaultCVR
}

func (p *StrategyPredictor) sortFeatureCVR(results []*quickappdb.CVRData) {

	sort.Slice(results, func(i, j int) bool {
		if results[i] == nil || results[j] == nil {
			return false
		}
		return results[i].Priority < results[j].Priority
	})
}

func (p *StrategyPredictor) getFeatureToDB(ctx context.Context, keys []quickappdb.CVRKey) []*quickappdb.CVRData {
	results := make([]*quickappdb.CVRData, len(keys))
	wg := sync.WaitGroup{}
	for index, cvrKey := range keys {
		wg.Add(1)
		go func(index int, cvrKey quickappdb.CVRKey) {
			defer wg.Done()
			cvrData, e := p.cvrDB.Get(ctx, cvrKey)
			if e != nil || cvrData == nil {
				return
			}

			results[index] = cvrData
		}(index, cvrKey)
	}
	wg.Wait()
	return results
}

func (p *StrategyPredictor) getRayCVRCTR(requestCtx *model.FrameRequestContext, userID int64) (float64, float64) {
	bizCtx := requestCtx.GetBizContext()
	if bizCtx.BundleID == "" || bizCtx.ThirdZoneID == "" {
		return 0, 0
	}
	data := p.Ray.QuickPredictor(userID)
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
		if info.PackageName == bizCtx.BundleID && info.PosID == bizCtx.ThirdZoneID {
			return info.ModelCvr, info.ModelCtr
		}
	}
	return 0, 0
}

func (p *StrategyPredictor) getRayPositionCVRCTR(requestCtx *model.FrameRequestContext, userID int64) (float64, float64) {
	bizCtx := requestCtx.GetBizContext()
	if bizCtx.BundleID == "" || bizCtx.ThirdZoneID == "" {
		return 0, 0
	}
	data := p.Ray.QuickPredictorWithPosition(bizCtx.ThirdZoneID)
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
		if info.PackageName == bizCtx.BundleID {
			return info.ModelCvr, info.ModelCtr
		}
	}
	return 0, 0
}

func (p *StrategyPredictor) genFeatureKes(requestCtx *model.FrameRequestContext, item *model.FrameItem, key string) []quickappdb.CVRKey {
	keys := make([]quickappdb.CVRKey, 0, 4)
	bizCtx := requestCtx.GetBizContext()

	if bizCtx.BundleID != "" && bizCtx.ThirdZoneID != "" {
		keys = append(keys, quickappdb.CVRKey{
			Key:      fmt.Sprintf("ad-effect:quick-app:%s:%d:%s:%s", key, item.GetBizItem().UserID, bizCtx.BundleID, bizCtx.ThirdZoneID),
			Priority: 1,
			Type:     2,
		})
	}

	if bizCtx.BundleID != "" {
		keys = append(keys, quickappdb.CVRKey{
			Key:      fmt.Sprintf("ad-effect:quick-app:%s:%d:%s", key, item.GetBizItem().UserID, bizCtx.BundleID),
			Priority: 2,
			Type:     2,
		})
	}

	if bizCtx.BundleID != "" && bizCtx.ThirdZoneID != "" {
		keys = append(keys, quickappdb.CVRKey{
			Key:      fmt.Sprintf("ad-effect:quick-app:%s:%s:%s", key, bizCtx.BundleID, bizCtx.ThirdZoneID),
			Priority: 3,
			Type:     2,
		})
	}

	return keys
}
