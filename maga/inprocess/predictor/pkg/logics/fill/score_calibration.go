package fill

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/db/calibrationdb"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"
	magacache "git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
)

type ScoreCalibration struct {
	*model.FrameMappingLogic
	redisClient redis.Client
	redisKV     db.KV[string, calibrationdb.PcocCal]
}

func NewScoreCalibration(name string, config map[string]string, redisClient redis.Client) *ScoreCalibration {
	caliMagaOpt := magacache.Cache{
		TTL:      1800,
		Capacity: 65535,
		Policy:   "lru",
		Smooth:   true,
		Name:     "cali",
	}

	l := &ScoreCalibration{
		FrameMappingLogic: model.NewFrameMappingLogic(name, config),
		redisClient:       redisClient,
	}
	var redisKVErr error
	l.redisKV, redisKVErr = magacache.NewCache[string, calibrationdb.PcocCal](caliMagaOpt, calibrationdb.NewCaliKV(l.redisClient))
	if redisKVErr != nil {
		log.Fatalf(context.Background(), "init score-calibration kv err:%v", redisKVErr)
	}

	l.MappingFunc = l.Process
	return l
}

func scoreCaliFun(inputScore float64, boundaryArr [][]float64, paramArr [][]float64) float64 {
	caliScore := inputScore
	for idx := range boundaryArr {
		param_a := paramArr[idx][0]
		param_b := paramArr[idx][1]
		if inputScore >= boundaryArr[idx][0] && inputScore < boundaryArr[idx][1] {
			caliScore = param_a*inputScore + param_b
		} else if idx == len(boundaryArr)-1 && inputScore >= boundaryArr[idx][1] {
			caliScore = param_a*inputScore + param_b
		}
	}
	return caliScore
}

func (m *ScoreCalibration) Process(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	key := "effect_opcm_active_pcoc_calibration_2026"
	res, err := m.redisKV.Get(ctx, key)
	boundary_arr := res.BoundaryArr
	param_arr := res.ParamArr
	if err != nil {
		log.Errorf(ctx, "OCPM Active Score Calibration get Redis  feature failed, err: %v", err)
		return nil
	}

	for _, item := range items {
		gf := util.GetGF(ctx, requestCtx)
		costType, _ := item.GetInt32(ctx, util.CostType)
		ocpxGoal, _ := item.GetInt32(ctx, util.OcpxGoal)
		zoneID, _ := requestCtx.DataMap().GetInt32(ctx, plutusModel.ZoneID)

		if costType == util.BidTypeOCPM && ocpxGoal == 1 {
			ctcvrMerge, _ := item.GetFloat64(ctx, util.CtcvrMerge)

			modelConvRateCali := float64(0)
			modelConvRateCali = scoreCaliFun(ctcvrMerge, boundary_arr, param_arr)
			if zoneID != 8 && zoneID != 542 {
				item.SetFloat64(ctx, util.CtcvrMerges, modelConvRateCali)
			} else {
				item.SetFloat64(ctx, util.CtcvrMerges, ctcvrMerge)
			}
			gf.EachCount(int64(modelConvRateCali*1000000), "plutus-predictor.score.ctcvrcali")
		} else {
			continue
		}
	}
	return nil
}
