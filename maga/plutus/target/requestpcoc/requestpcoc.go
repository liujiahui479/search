package requestpcoc

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"github.com/chenyanchen/db"
)

const (
	RequestDayPcocDataRedisKeyFormat = "ad-effect:quick-app:%s:%s:%s:%s"

	CtrWholeDayPcocDataRedisKeyFormat = "ad-effect:quick-app:%s:%s"

	RequestHourPcocDataRedisKeyFormat = "ad-effect:quick-app:%s:%s:%s:%s"

	RedisFieldView           = "view"
	RedisFieldClick          = "click"
	RedisFieldPctrSum        = "rank_ctr"
	RedisFieldModelPctrSum   = "model_ctr"
	RedisFieldPctcvrSum      = "rank_conv_rate"
	RedisFieldModelPctcvrSum = "model_conv_rate"
	RedisFieldRequest        = "app_ar_request"
	RedisFieldConversionGmv  = "app_ar_income_amt"
	RedisFieldModelPcvrSum   = "model_cvr"
	RedisFieldPcvrSum        = "rank_cvr"
	RedisFieldCost           = "cost"
)

type RequestPcocLogic struct {
	AdidInfoKV db.KV[string, map[string]string] `inject:"adidInfoKV4"`
}

func (r *RequestPcocLogic) ProcessUser(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	expID := requestCtx.GetCommonContext().AbMap()["zhimeng_bu_client_offsite_all_domain:fe_q_ctr_model"]
	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID = expID

	bundleID := requestCtx.GetBizContext().BundleID
	thirdZoneID := requestCtx.GetBizContext().ThirdZoneID
	if bundleID == "" || thirdZoneID == "" {
		return nil
	}

	now := time.Now()

	ctrHourRedisKey := fmt.Sprintf(RequestHourPcocDataRedisKeyFormat, thirdZoneID, bundleID, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID, now.Format("010215"))
	ctrDayRedisKey := fmt.Sprintf(RequestDayPcocDataRedisKeyFormat, thirdZoneID, bundleID, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID, now.Format("20060102"))
	ctrWholeDayRedisKey := fmt.Sprintf(CtrWholeDayPcocDataRedisKeyFormat, plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).CtrPcocCalibationExpID, now.Format("20060102"))

	m1, err := r.AdidInfoKV.Get(ctx, ctrHourRedisKey)
	if (err == nil) && len(m1) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDHourClick = parseRedisInt(m1, RedisFieldClick)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDHourPctrSum = parseRedisFloat(m1, RedisFieldPctrSum)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDHourModelPctrSum = parseRedisFloat(m1, RedisFieldModelPctrSum)
	}

	m2, err := r.AdidInfoKV.Get(ctx, ctrDayRedisKey)
	if (err == nil) && len(m2) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDDayClick = parseRedisInt(m2, RedisFieldClick)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDDayPctrSum = parseRedisFloat(m2, RedisFieldPctrSum)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ThirdZoneIDBundleIDDayModelPctrSum = parseRedisFloat(m2, RedisFieldModelPctrSum)
	}

	m3, err := r.AdidInfoKV.Get(ctx, ctrWholeDayRedisKey)
	if (err == nil) && len(m3) > 0 {
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).WholeDayClick = parseRedisInt(m3, RedisFieldClick)
		plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).WholeDayPctrSum = parseRedisFloat(m3, RedisFieldPctrSum)
	}

	return nil
}

func parseRedisInt(values map[string]string, key string) int64 {
	value, err := strconv.ParseInt(values[key], 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func parseRedisFloat(values map[string]string, key string) float32 {
	value, err := strconv.ParseFloat(values[key], 64)
	if err != nil {
		return 0
	}
	return float32(value)
}
