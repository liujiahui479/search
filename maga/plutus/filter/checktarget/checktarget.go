package checktarget

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/base/zae"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
)

const (
	matchCheckError = "%s.match.check.%s.error"
)

// @TYPE: filter
type CheckTargetFilter struct {
	*filter.TelemetryFilter
}

func (p *CheckTargetFilter) InitLogic(name string, config map[string]string) (any, error) {
	p.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	p.TelemetryFilterFunc = p.Filter
	return p, nil
}

func (p *CheckTargetFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {

	if !p.checkTarget(requestCtx, user) {
		return nil, nil
	}
	return items, nil
}

func (p *CheckTargetFilter) checkTarget(requestCtx *model.FrameRequestContext, user *model.FrameUser) bool {
	zoneID := requestCtx.GetBizContext().ZoneID
	pandoraCtx := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	if user.MemberId() == 0 && user.GetBizUser().UserTrackID == "" {
		return true
	}

	if zone.IsNuwaFamily(requestCtx.GetBizContext().ZoneID) {
		return true
	}

	if zone.IsNegFeedbackZones(zoneID) && pandoraCtx.NegativeFeedbackProductClose == nil {
		statsd.Increment(fmt.Sprintf(matchCheckError, zae.Service(), "negfeedback_close"))
		return false
	} else if zone.IsProductCloseZones(zoneID) && pandoraCtx.ProductClose == nil {
		statsd.Increment(fmt.Sprintf(matchCheckError, zae.Service(), "close"))
		return false
	}

	if pandoraCtx.ProductUIDDeliverX == nil || pandoraCtx.CreativeIDDeliverX == nil {
		return false
	}

	return true
}
