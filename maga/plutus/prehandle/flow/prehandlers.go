package flow

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

type preHandler func(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string)

const (
	androidLeastVersion        = "5.0"
	shortContainerLeastVersion = "8.49"
	ios31NoAd1                 = "10.43.0"
	android51133               = "5.11"
	blackVideoLeastVersion     = "6.4"
	harmonyLeastVersion        = "10.96.2"
)

const (
	OK                        = "OK"
	LowClientVersion          = "LowClientVersion"
	CurrentClientVersionNoAds = "CurrentClientVersionNoAds"
	NoZoneID                  = "NoZoneID"
	NoSearchWords             = "NoSearchWords"
	WrongLocation             = "WrongLocation"
	NoMediaType               = "NoMediaType"
	HarmonyLowVersion         = "HarmonyLowVersion"
)

func preZone(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if requestCtx.GetBizContext().ZoneID <= 0 {
		return false, NoZoneID
	}
	return true, OK
}

func android5(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid || requestCtx.GetBizContext().ClientVersion == "" {
		return true, OK
	}
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, androidLeastVersion) {
		return false, LowClientVersion
	}
	return true, OK
}

func shortContainer(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, shortContainerLeastVersion) {
		return false, LowClientVersion
	}
	return true, OK
}

func ios4631(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, ios31NoAd1) {
		return false, CurrentClientVersionNoAds
	}
	return true, OK
}

func searchWord33(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).SearchWords) == 0 {
		return false, NoSearchWords
	}
	return true, OK
}

func searchAndroid511(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeAndroid && !version.Compare(requestCtx.GetBizContext().ClientVersion, android51133) {
		return false, LowClientVersion
	}
	return true, OK
}

func searchLocation10(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).Location == "10" {
		return false, WrongLocation
	}
	return true, OK
}

func blackVideo(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, blackVideoLeastVersion) {
		return false, LowClientVersion
	}
	return true, OK
}

func harmonyVersion(_ context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformHarmonyApp {
		return true, OK
	}
	if !version.Compare(requestCtx.GetBizContext().ClientVersion, harmonyLeastVersion) {
		return false, HarmonyLowVersion
	}
	return true, OK
}

func zmMediaType(ctx context.Context, requestCtx *model.FrameRequestContext) (bool, string) {
	if len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MediaType) == 0 {
		return false, NoMediaType
	}
	return true, OK
}
