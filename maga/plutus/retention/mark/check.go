package mark

import (
	"fmt"
	"slices"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"

	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const maxRetentionClick = 10

const retentionBucket = "plutus-adserver-service.retention.uuid.%d.%s.count"

type checkData struct {
	budget          int64
	nextRetainRatio float64
	retainCost      float64
	userCost        float64
}

func checkUUID(requestCtx *model.FrameRequestContext, uuid int64, cfg *xgconfig.DRetentionConfig, data *checkData) bool {
	if cfg == nil {
		return false
	}
	statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "check_uuid"))
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if cfg.CostBearer == xgconfig.CostBearerCustomer {

		if cfg.FollowUpCostRatio > 0 && data.userCost > 0 {
			if data.retainCost/data.userCost*100 > float64(cfg.FollowUpCostRatio) {
				statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "retain_cost"))
				return false
			}
		}
	} else {

		if data.budget <= 0 {
			statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "budget"))
			return false
		}

		if pandoraCtx.RetentionData.Cost[uuid] >= float64(data.budget) {
			statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "cost"))
			return false
		}
	}

	if pandoraCtx.RetentionData.Click[uuid] >= maxRetentionClick {
		statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "click"))
		return false
	}

	var install []string
	switch cfg.DeliveryPurpose {
	case xgconfig.DeliveryPurposeLaunch:
		switch cfg.N {
		case 1:
			install = pandoraCtx.RetentionData.Launch1
		case 3:
			install = pandoraCtx.RetentionData.Launch3
		case 7:
			install = pandoraCtx.RetentionData.Launch7
		}
	default:
		switch cfg.N {
		case 1:
			install = pandoraCtx.RetentionData.Install1
		case 3:
			install = pandoraCtx.RetentionData.Install3
		case 7:
			install = pandoraCtx.RetentionData.Install7
		}
	}

	if len(install) == 0 {
		statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "install"))
		return false
	}

	uuidStr := strconv.FormatInt(uuid, 10)

	if !slices.Contains(install, uuidStr) {
		statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "install"))
		return false
	}

	if slices.Contains(pandoraCtx.RetentionData.NextRetain, uuidStr) {
		statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "next_retain"))
		return false
	}

	if cfg.TargetNextDayRetentionRate > 0 && data.nextRetainRatio*100 >= float64(cfg.TargetNextDayRetentionRate) {
		statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "next_retain_rate"))
		return false
	}

	statsd.Increment(fmt.Sprintf(retentionBucket, uuid, "success"))
	return true
}
