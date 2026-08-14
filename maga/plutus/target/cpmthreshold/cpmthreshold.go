package cpmthreshold

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	recommendCPMThreshold = 220
)

// @TYPE: feature
type CPMthresholdLogic struct {
	*target.Logger
}

func (c *CPMthresholdLogic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.calculate
	return c, nil
}

func (c *CPMthresholdLogic) parseBrushBidFloorConfig(value string) (map[string][]*brushBidFloorConfig, error) {
	var data map[string][]*brushBidFloorConfig
	err := json.Unmarshal([]byte(value), &data)
	return data, err
}

func (c *CPMthresholdLogic) calculate(_ context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	ctxPandora := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)
	if zoneID == modelZone.AdZoneAppFeed {
		ctxPandora.CPMThreshold = recommendCPMThreshold
	}
	statsd.Increment(fmt.Sprintf(zoneCPMThreshold, zae.Service(), zoneID, int64(ctxPandora.CPMThreshold)))
	return nil
}
