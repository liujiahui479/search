package requestmodel

import (
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const quickappMetric = "plutus-adserver-service.quickapp.%s.%s.%s.return"

func IsFlowRequestModel(requestCtx *model.FrameRequestContext) bool {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ChannelType == plutusContext.ChannelTypeProbe {
		return false
	}
	return true
}

func IsCreativeRequestModel(item *model.FrameItem, limitUnix int64) bool {
	pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
	if pandoraItem.CreativeInfo.CreativeCreateTime > limitUnix {
		return false
	}
	return true
}

func MetricFrom(packageName string, defaultString string) string {
	metricPackageName := strings.ReplaceAll(packageName, ".", "_")
	if metricPackageName == "" {
		metricPackageName = defaultString
	}
	return metricPackageName
}

func LogQuickAppItemNum(quickAppItemCount int, requestCtx *model.FrameRequestContext, tag string) {
	metricPackageName := MetricFrom(requestCtx.GetBizContext().BundleID, "empty_package_name")
	metricThirdZoneID := MetricFrom(requestCtx.GetBizContext().ThirdZoneID, "empty_third_zone_id")
	statsd.TimeInMilliseconds(fmt.Sprintf(quickappMetric, tag, metricThirdZoneID, metricPackageName), float64(quickAppItemCount))
}
