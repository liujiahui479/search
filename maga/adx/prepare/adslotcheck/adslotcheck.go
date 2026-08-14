package adslotcheck

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ad_slot_check"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/apollo"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

const (
	okReason         = "ok"
	adSlotCheckBlock = "reserved_ad_slot_check"

	adSlotCheckFilterMetric = "ad-assigner-tower.ad_slot_check.filter.zone.%d.position.%d.reason.%s.count"

	adSlotCheckLockDurationKey = "ADX_AD_SLOT_CHECK_LOCK_DURATION"

	blockReasonNoPosition      = "no_position"
	blockReasonUnknownPosition = "unknown_position"
	blockReasonIOSLowVersion   = "ios_low_version"
	blockReasonSVIP            = "svip"
	blockReasonPosition        = "position"

	videoDrawInfoFlowIOS     int64 = 172104
	videoDrawInfoFlowAndroid int64 = 172105
	comicBlackFlowIOS        int64 = 172109
	comicBlackFlowAndroid    int64 = 172108
	comicIAPBlackFlowIOS     int64 = 172111
	comicIAPBlackFlowAndroid int64 = 172110

	minAllowedIOSClientVersion = "10.104.0"
	maxLockDurationSeconds     = 1<<31 - 1
)

// @TYPE: user
type AdSlotCheck struct {
	lockDurationSeconds *int
}

type adSlotFillDecision struct {
	filled          bool
	notFilledReason string
	lockDuration    *int32
}

func (a *AdSlotCheck) Load(ctx context.Context, _ string, _ map[string]string) error {
	if err := apollo.Monitoring(apollo.Application, adSlotCheckLockDurationKey, parseLockDuration, &a.lockDurationSeconds); err != nil {
		log.Errorf(ctx, "AdSlotCheck monitoring %s: %v", adSlotCheckLockDurationKey, err)
	}
	return nil
}

func (a *AdSlotCheck) NeedSignal() bool {
	return true
}

func (a *AdSlotCheck) ProcessUser(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizCtx := requestCtx.GetBizContext()
	adxCtx := adxContext.AdxContext(bizCtx.Pandora)
	decision := a.decideFill(requestCtx, user)

	bizCtx.Response = &ad_slot_check.CheckAdSlotResponse{
		IsFilled:     decision.filled,
		LockDuration: decision.lockDuration,
	}

	if decision.filled {
		adxCtx.PreFilterReason = okReason
		return nil
	}

	adxCtx.PreFilterReason = adSlotCheckBlock
	a.filterMetric(requestCtx, decision.notFilledReason)
	return nil
}

func (a *AdSlotCheck) decideFill(requestCtx *model.FrameRequestContext, user *model.FrameUser) adSlotFillDecision {
	positionID, ok := currentPositionID(requestCtx)
	if !ok {
		return notFilledDecision(blockReasonNoPosition)
	}
	if !knownPosition(positionID) {
		return notFilledDecision(blockReasonUnknownPosition)
	}
	if iosPosition(positionID) && !iosVersionAllowed(requestCtx.GetBizContext().ClientVersion) {
		return notFilledDecision(blockReasonIOSLowVersion)
	}
	if isSVIP(user) {
		return notFilledDecision(blockReasonSVIP)
	}
	if comicIAPBlackFlowPosition(positionID) {
		return notFilledDecision(blockReasonPosition)
	}
	if comicBlackFlowPosition(positionID) {
		return filledDecision(a.lockDuration())
	}
	return filledDecision(nil)
}

func currentPositionID(requestCtx *model.FrameRequestContext) (int64, bool) {
	modelCtx := requestCtx.GetBizContext()
	if len(modelCtx.AdSlotPositions) == 0 {
		return 0, false
	}
	return modelCtx.AdSlotPositions[0], true
}

func knownPosition(positionID int64) bool {
	switch positionID {
	case videoDrawInfoFlowIOS, videoDrawInfoFlowAndroid, comicBlackFlowIOS, comicBlackFlowAndroid, comicIAPBlackFlowIOS, comicIAPBlackFlowAndroid:
		return true
	}
	return false
}

func iosPosition(positionID int64) bool {
	switch positionID {
	case videoDrawInfoFlowIOS, comicBlackFlowIOS, comicIAPBlackFlowIOS:
		return true
	}
	return false
}

func comicIAPBlackFlowPosition(positionID int64) bool {
	switch positionID {
	case comicIAPBlackFlowIOS, comicIAPBlackFlowAndroid:
		return true
	}
	return false
}

func comicBlackFlowPosition(positionID int64) bool {
	switch positionID {
	case comicBlackFlowIOS, comicBlackFlowAndroid:
		return true
	}
	return false
}

func isSVIP(user *model.FrameUser) bool {
	vipType := user.GetBizUser().VIPType
	return vipType != nil && *vipType == modelUser.VIPTypeSVIP
}

func iosVersionAllowed(clientVersion string) bool {
	return version.Compare(clientVersion, minAllowedIOSClientVersion)
}

func (a *AdSlotCheck) filterMetric(requestCtx *model.FrameRequestContext, reason string) {
	positionID, _ := currentPositionID(requestCtx)
	modelCtx := requestCtx.GetBizContext()
	statsd.Increment(fmt.Sprintf(adSlotCheckFilterMetric, modelCtx.ZoneID, positionID, reason))
}

func (a *AdSlotCheck) lockDuration() *int32 {
	if a.lockDurationSeconds == nil || *a.lockDurationSeconds <= 0 {
		return nil
	}
	lockDuration := int32(*a.lockDurationSeconds)
	return &lockDuration
}

func parseLockDuration(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	duration, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	if duration > maxLockDurationSeconds {
		return 0, fmt.Errorf("lock duration %d exceeds max %d", duration, maxLockDurationSeconds)
	}
	return duration, nil
}

func filledDecision(lockDuration *int32) adSlotFillDecision {
	return adSlotFillDecision{
		filled:       true,
		lockDuration: lockDuration,
	}
}

func notFilledDecision(reason string) adSlotFillDecision {
	return adSlotFillDecision{
		notFilledReason: reason,
	}
}
