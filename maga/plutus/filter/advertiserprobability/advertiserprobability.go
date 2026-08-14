package advertiserprobability

import (
	"context"
	"math/rand"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/filter"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
)

const ProbabilityBase int = 100

// @TYPE: filter
type AdvertiserProbabilityFilter struct {
	*filter.TelemetryFilter
	FlowExcludeKV db.KV[int64, *plutusModel.FlowExclude] `inject:"flowExcludeKV"`
}

type advertiserProbabilityUser struct {
	ret bool
}

func (ap *AdvertiserProbabilityFilter) InitLogic(name string, config map[string]string) (any, error) {
	ap.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	ap.TelemetryFilterFunc = ap.Filter
	return ap, nil
}

type advertiserProbabilityParam struct {
	zoneID         int64
	brushNum       int64
	registeredTime int64
	timestamp      int64
	cityCode       int64
	homePageType   string
}

func (ap *AdvertiserProbabilityFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}
	cache := make(map[int64]*advertiserProbabilityUser)
	param := &advertiserProbabilityParam{
		zoneID:         requestCtx.GetBizContext().ZoneID,
		brushNum:       requestCtx.GetBizContext().UserBrushNum,
		registeredTime: plutusModel.GetUserDMPRegisteredTime(ctx, user),
		timestamp:      requestCtx.GetBizContext().Timestamp.Unix(),
		cityCode:       requestCtx.GetBizContext().CityCode,
		homePageType:   plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).HomePageType,
	}
	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		if ap.check(ctx, item, param, cache) {
			results = append(results, item)
		}
	}
	return results, nil
}

func (ap *AdvertiserProbabilityFilter) check(
	ctx context.Context,
	item *model.FrameItem,
	param *advertiserProbabilityParam,
	cache map[int64]*advertiserProbabilityUser,
) bool {
	advertiserID := plutusModel.GetUserID(ctx, item)
	v, ok := cache[advertiserID]
	if ok {
		return v.ret
	}
	ret := ap.probability(int(plutusModel.GetIndexAd(ctx, item).GetProbability())) && ap.flowExclude(ctx, param, advertiserID)
	cache[advertiserID] = &advertiserProbabilityUser{ret: ret}
	return ret
}

func (ap *AdvertiserProbabilityFilter) probability(prob int) bool {
	return rand.Intn(ProbabilityBase) < prob
}

func (ap *AdvertiserProbabilityFilter) flowExclude(ctx context.Context, param *advertiserProbabilityParam, userID int64) bool {
	fe, _ := ap.FlowExcludeKV.Get(ctx, userID)
	if fe == nil {
		return true
	}
	if !ap.checkNewMember(param, fe.UserType) {
		return false
	}
	if !ap.checkBrushNum(param, fe.RefreshType) {
		return false
	}
	return true
}

func (ap *AdvertiserProbabilityFilter) checkBrushNum(param *advertiserProbabilityParam, refreshType int64) bool {
	if param.zoneID != modelZone.AdZoneAppFeed || refreshType == plutusModel.RefreshTypeNone {
		return true
	}
	var current int64
	if param.brushNum > 0 {
		current = param.brushNum
	} else {
		return true
	}
	switch refreshType {
	case plutusModel.RefreshTypeTop1:
		return current > plutusModel.BrushNumTop1
	case plutusModel.RefreshTypeTop3:
		return current > plutusModel.BrushNumTop3
	case plutusModel.RefreshTypeTop10:
		return current > plutusModel.BrushNumTop10
	}
	return true
}

func (ap *AdvertiserProbabilityFilter) checkNewMember(param *advertiserProbabilityParam, memberType int64) bool {
	if param.registeredTime == 0 || memberType == plutusModel.MemberExcludeNone {
		return true
	}
	switch memberType {
	case plutusModel.MemberExclude1Month:
		return param.registeredTime+plutusModel.OneMonthSeconds < param.timestamp
	case plutusModel.MemberExclude3Month:
		return param.registeredTime+plutusModel.ThreeMonthSeconds < param.timestamp
	case plutusModel.MemberExclude6Month:
		return param.registeredTime+plutusModel.SixMonthSeconds < param.timestamp
	}
	return true
}
