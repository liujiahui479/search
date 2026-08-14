package genfeature

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/util"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	feature_context "git.in.zhihu.com/pb-go/feature-schema-proto/feature/context"
	user1 "git.in.zhihu.com/pb-go/feature-schema-proto/feature/user"
)

type GenUserFeatureEffectLeague struct {
	*model.FrameUserLogic
}

func NewGenUserFeatureEffectLeague(name string, config map[string]string) *GenUserFeatureEffectLeague {
	l := &GenUserFeatureEffectLeague{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
	}
	l.UserFunc = l.userFunc
	return l
}

//nolint:misspell
func (m *GenUserFeatureEffectLeague) userFunc(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {

	contextInfo := &feature.ContextInfo{}

	contextInfo.EffectLeagueContext = &feature_context.EffectLeagueContext{}
	contextInfo.EffectLeagueContext.AppId = util.GetAppIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.BundleId = util.GetBundleIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.AppVersion = util.GetAppVersionString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.SlotId = util.GetSlotIdString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.SourceType = util.GetSourceTypeString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.RequestId = requestCtx.GetCommonContext().RequestId()
	contextInfo.EffectLeagueContext.OsVersion = util.GetOSReleaseString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Os = util.GetPlatformString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Ip = util.GetIPString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.NetworkType = util.GetNetworkTypeString(ctx, requestCtx)
	contextInfo.EffectLeagueContext.Carrier = util.GetCarrierString(ctx, requestCtx)

	requestCtx.DataMap().SetMap(ctx, plutusModel.Feature, contextInfo)
	util.SetContextInfo(ctx, requestCtx, contextInfo)

	effectLeagueUser := &user1.EffectLeagueUser{
		MemberId:    util.GetMemberIDInt64(ctx, user),
		Oaid:        util.GetOaidString(ctx, user),
		Imei:        util.GetImeiString(ctx, user),
		Idfa:        util.GetIdfaString(ctx, user),
		Caid1:       util.GetCaid1String(ctx, user),
		Caid2:       util.GetCaid2String(ctx, user),
		IdfaMd5:     util.GetIdfaMd5String(ctx, user),
		OaidMd5:     util.GetOaidMd5String(ctx, user),
		Brand:       util.GetManufacturerString(ctx, requestCtx),
		Model:       util.GetDeviceModelString(ctx, requestCtx),
		UserAgent:   util.GetUserAgentString(ctx, user),
		AppList:     util.GetAppList(ctx, user),
		CrowTagList: util.GetCrowTagList(ctx, user),
		OneId:       util.GetOneIdInt64(ctx, user),
	}

	newFeature := &feature.UserInfo{
		EffectLeagueUser: effectLeagueUser,
	}

	util.SetUserInfo(ctx, user, newFeature)

	return nil
}
