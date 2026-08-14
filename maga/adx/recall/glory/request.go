package glory

import (
	"strconv"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func (r *RecallGlory) buildRequestParam(reqContext *model.FrameRequestContext, user *model.FrameUser) *assigner_engine_thrift.Request {
	reqCtx := reqContext.GetBizContext()
	reqUser := user.GetBizUser()
	adxCtx := adxContext.AdxContext(reqCtx.Pandora)
	return &assigner_engine_thrift.Request{
		Network:             r.convertNetwork(reqUser.DeviceInfo.Network),
		PlatformType:        r.convertPlatform(reqCtx.PlatformType),
		Gender:              r.convertGender(reqUser.Gender),
		VipType:             r.convertVIPType(reqUser.VIPType),
		UserPrivacySettings: r.constructUserPrivacySettings(reqUser.PrivacySettings),
		PvIds:               reqCtx.PVIDs,
		UserIP:              reqCtx.UserIP,
		UserAgent:           reqCtx.UserAgent,
		AdIds:               adxCtx.AdIDs,
		Prefetch:            reqCtx.Prefetch,
		SearchWords:         reqCtx.Search.SearchWords,
		LogRequest:          adxCtx.LogRequest,
		IsDebug:             reqCtx.IsDebug,
		Info:                reqCtx.Headers,
		MediaType:           adxCtx.MediaType,
		AdSlotPositions:     reqCtx.AdSlotPositions,
		SubjectID:           adxCtx.SubjectID,
		TurnID:              adxCtx.TurnID,
		SkuID:               adxCtx.SkuID,
		ZvideoID:            adxCtx.ZVideoID,
		TopicToken:          reqCtx.ContentMeta.TopicToken,
		ZmSessionID:         adxCtx.ZMSessionID,
		IsRecommend:         adxCtx.IsRecommend,
		VideoNum:            adxCtx.VideoNum,
		NonFullSize:         adxCtx.NonFullSize,
		LaunchCostType:      adxCtx.LaunchCostType,
		LaunchScheduleID:    adxCtx.LaunchScheduleID,
		Size:                adxCtx.AdSize,
		Scroll:              r.newString(reqCtx.Scroll),
		FlowType:            r.newString(adxCtx.FlowType),
		Location:            r.newString(reqCtx.Location),
		AdPreview:           r.newString(adxCtx.AdPreview),
		Extension:           r.newString(adxCtx.Extension),
		Query:               r.newString(reqCtx.Search.Query),
		Version:             r.newString(reqCtx.ClientVersion),
		StartType:           r.newString(string(reqCtx.StartType)),
		ContentLen:          r.newInt64(reqCtx.ContentMeta.ContentLen),
		Resolution:          r.newString(reqUser.DeviceInfo.Resolution),
		RoundtableToken:     r.newString(reqCtx.ContentMeta.RoundTableToken),
		Age:                 r.newInt64(reqUser.Age),
		ChannelID:           r.newInt64(reqCtx.ChannelID),
		CityCode:            r.newInt64(reqCtx.LiveArea),
		BrushNum:            r.newInt64(reqCtx.UserBrushNum),
		ArticleID:           r.newInt64(reqCtx.ContentMeta.ArticleID),
		QuestionID:          r.newInt64(reqCtx.ContentMeta.QuestionID),
		AnswerID:            r.newInt64(reqCtx.ContentMeta.AnswerID),
		TopicID:             r.newInt64(reqCtx.ContentMeta.TopicID),
		PvID:                typeconv.ToPointer(reqContext.GetCommonContext().RequestId()),
		UserID:              typeconv.ToPointer(strconv.FormatInt(user.MemberId(), 10)),
		MemberHashID:        typeconv.ToPointer(user.MemberHashId()),
		UserTrackID:         typeconv.ToPointer(reqUser.UserTrackID),
		IsNewUser:           typeconv.ToPointer(reqUser.IsNewUser),
		AdZoneID:            typeconv.ToPointer(reqCtx.ZoneID),
		Referer:             typeconv.ToPointer(reqCtx.Referer),
		Suger:               typeconv.ToPointer(reqCtx.Sugar),
		AppZa:               typeconv.ToPointer(reqCtx.AppZa),
		QuestionToken:       r.newString(strconv.FormatInt(reqCtx.ContentMeta.QuestionToken, 10)),
		LastExposeRecords:   adxCtx.LastExposeRecords,
	}
}

func (r *RecallGlory) newString(str string) *string {
	if str == "" {
		return nil
	}
	return typeconv.ToPointer(str)
}

func (r *RecallGlory) newInt64(it int64) *int64 {
	if it == 0 {
		return nil
	}
	return typeconv.ToPointer(it)
}

func (r *RecallGlory) constructVideoInfo(creative *assigner_engine_thrift.Creative) *ad_v2.VideoSpec {
	if creative.GetVideoInfo() == nil {
		return nil
	}
	return &ad_v2.VideoSpec{
		PlayDuration: creative.GetVideoInfo().PlayDuration,
		FullScreen:   creative.GetVideoInfo().Fullscreen,
	}
}

func (r *RecallGlory) constructWindow(creative *assigner_engine_thrift.Creative) *assigner_thrift.Window {
	if !creative.IsSetWindow() {
		return nil
	}
	return &assigner_thrift.Window{
		URL:             creative.GetWindow().URL,
		Name:            creative.GetWindow().Name,
		SellPri:         creative.GetWindow().SellPri,
		OriPri:          creative.GetWindow().OriPri,
		SellerName:      creative.GetWindow().SellerName,
		SellerSite:      creative.GetWindow().SellerSite,
		SellerSiteTrack: creative.GetWindow().SellerSiteTrack,
		SellerDeeplink:  creative.GetWindow().SellerDeeplink,
	}
}

func (r *RecallGlory) constructImageRatioExtra(creative *assigner_engine_thrift.Creative) *assigner_thrift.ImageRatio {
	if creative.GetImageRatioExtra() == nil {
		return nil
	}
	return &assigner_thrift.ImageRatio{
		Width:  creative.ImageRatioExtra.GetWidth(),
		Height: creative.ImageRatioExtra.GetHeight(),
	}
}

func (r *RecallGlory) constructAppInfo(creative *assigner_engine_thrift.Creative) *assigner_thrift.AppInfo {
	if creative.GetAppInfo() == nil {
		return nil
	}
	return &assigner_thrift.AppInfo{
		Desc:     creative.GetAppInfo().Desc,
		DownNum:  creative.GetAppInfo().DownNum,
		Score:    creative.GetAppInfo().Score,
		VoterNum: creative.GetAppInfo().VoterNum,
	}
}

func (r *RecallGlory) constructShowNum(creative *assigner_engine_thrift.Creative) *assigner_thrift.ShowNum {
	if creative.GetShowNum() == nil {
		return nil
	}
	return &assigner_thrift.ShowNum{
		ViewNum:    creative.GetShowNum().ViewNum,
		FollowNum:  creative.GetShowNum().FollowNum,
		VoteupNum:  creative.GetShowNum().VoteupNum,
		CommentNum: creative.GetShowNum().CommentNum,
		AnswerNum:  creative.GetShowNum().AnswerNum,
	}
}

func (r *RecallGlory) constructActivity(creative *assigner_engine_thrift.Creative) *assigner_thrift.Activity {
	if creative.GetActivity() == nil {
		return nil
	}
	return &assigner_thrift.Activity{
		Logo:  creative.GetActivity().Logo,
		Title: creative.GetActivity().Title,
	}
}

func (r *RecallGlory) constructSponsor(creative *assigner_engine_thrift.Creative) *assigner_thrift.Sponsor {
	if creative.GetSponsor() == nil {
		return nil
	}
	return &assigner_thrift.Sponsor{
		Logo:     creative.GetSponsor().Logo,
		Brand:    creative.GetSponsor().Brand,
		Des:      creative.GetSponsor().Des,
		URLToken: creative.GetSponsor().URLToken,
	}
}

func (r *RecallGlory) constructRecommend(creative *assigner_engine_thrift.Creative) *assigner_thrift.Recommend {
	if creative.GetRecommend() == nil {
		return nil
	}
	return &assigner_thrift.Recommend{
		Title: creative.GetRecommend().Title,
		Image: creative.GetRecommend().Image,
		URL:   creative.GetRecommend().URL,
	}
}

func (r *RecallGlory) constructProtoInfo(creative *assigner_engine_thrift.Creative) *assigner_thrift.ProtoInfo {
	if creative.ContentType == nil {
		return nil
	}
	return &assigner_thrift.ProtoInfo{
		ContentType: creative.GetContentType(),
		TargetID:    creative.TargetID,
		TargetToken: creative.TargetToken,
	}
}

func (r *RecallGlory) constructResource(creative *assigner_engine_thrift.Creative) *assigner_thrift.Resource {
	if creative.GetResource() == nil {
		return nil
	}
	return &assigner_thrift.Resource{
		PullRefreshLoadingImage: creative.GetResource().PullRefreshLoadingImage,
		PullRefreshFallImage:    creative.GetResource().GetPullRefreshFallImage(),
		PullRefreshFloatImage:   creative.GetResource().PullRefreshFloatImage,
		PullRefreshText:         creative.GetResource().PullRefreshText,
		PullRefreshHarderText:   creative.GetResource().PullRefreshHarderText,
	}
}

func (r *RecallGlory) constructPrefetch(creative *assigner_engine_thrift.Creative) *assigner_thrift.Prefetch {
	if creative.GetPrefetch() == nil {
		return nil
	}
	return &assigner_thrift.Prefetch{
		StartTime:          creative.GetPrefetch().GetStartTime(),
		EndTime:            creative.GetPrefetch().GetEndTime(),
		MaxImpressionTimes: creative.GetPrefetch().GetMaxImpressionTimes(),
		ViewInterval:       creative.GetPrefetch().GetViewInterval(),
	}
}

func (r *RecallGlory) constructCta(creative *assigner_engine_thrift.Creative) *assigner_thrift.Element {
	if creative.GetCta() == nil {
		return nil
	}
	cta := &assigner_thrift.Element{
		Value: creative.GetCta().GetValue(),
	}
	if creative.GetCta().GetClickInfo() != nil {
		cta.ClickInfo = &assigner_thrift.ClickInfo{
			Type:        creative.GetCta().GetClickInfo().GetType(),
			ID:          creative.GetCta().GetClickInfo().ID,
			LandingURL:  creative.GetCta().GetClickInfo().LandingURL,
			ClickTracks: creative.GetCta().GetClickInfo().GetClickTracks(),
		}
	}
	return cta
}

func (r *RecallGlory) constructBrand(creative *assigner_engine_thrift.Creative) *adxItem.Brand {
	if creative.GetBrand() == nil {
		return nil
	}
	brand := &adxItem.Brand{
		ID:   creative.GetBrand().GetID(),
		Name: creative.GetBrand().GetName(),
		Logo: creative.GetBrand().GetLogo(),
	}
	if creative.GetBrand().GetClickInfo() != nil {
		brand.ClickInfo = &assigner_thrift.ClickInfo{
			Type:        creative.GetBrand().GetClickInfo().GetType(),
			ID:          creative.GetBrand().GetClickInfo().ID,
			LandingURL:  creative.GetBrand().GetClickInfo().LandingURL,
			ClickTracks: creative.GetBrand().GetClickInfo().GetClickTracks(),
		}
	}
	return brand
}

func (r *RecallGlory) constructFooter(creative *assigner_engine_thrift.Creative) *assigner_thrift.Element {
	if creative.GetFooter() == nil {
		return nil
	}
	footer := &assigner_thrift.Element{
		Value: creative.GetFooter().GetValue(),
	}
	if creative.GetFooter().GetClickInfo() != nil {
		footer.ClickInfo = &assigner_thrift.ClickInfo{
			Type:        creative.GetFooter().GetClickInfo().GetType(),
			ID:          creative.GetFooter().GetClickInfo().ID,
			LandingURL:  creative.GetFooter().GetClickInfo().LandingURL,
			ClickTracks: creative.GetFooter().GetClickInfo().GetClickTracks(),
		}
	}
	return footer
}

func (r *RecallGlory) constructGallery(creative *assigner_engine_thrift.Creative) []*assigner_thrift.ImageAsset {
	if len(creative.Gallery) == 0 {
		return nil
	}
	imageAssets := make([]*assigner_thrift.ImageAsset, 0, len(creative.Gallery))
	for _, g := range creative.Gallery {
		imageAssets = append(imageAssets, &assigner_thrift.ImageAsset{URL: g.URL, Description: g.Description})
	}
	return imageAssets
}

func (r *RecallGlory) convertPlatform(platformType int64) *assigner_engine_thrift.PlatformType {
	switch platformType {
	case modelContext.PlatformTypeAndroid:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_ANDROID)
	case modelContext.PlatformTypeIOS:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_IOS)
	case modelContext.PlatformTypeMacosx:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_MACOSX)
	case modelContext.PlatformTypeWindows:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_WINDOWS)
	case modelContext.PlatformHarmonyApp:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_HARMONY)

	default:
		return typeconv.ToPointer(assigner_engine_thrift.PlatformType_DEFAULT)
	}
}

func (r *RecallGlory) convertNetwork(network int64) *assigner_engine_thrift.NetWork {
	switch network {
	case modelContext.NetworkTypeWIFI:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_WIFI)
	case modelContext.NetworkType2G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G2)
	case modelContext.NetworkType3G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G3)
	case modelContext.NetworkType4G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G4)
	case modelContext.NetworkType5G:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_G5)
	default:
		return typeconv.ToPointer(assigner_engine_thrift.NetWork_DEFAULT)
	}
}

func (r *RecallGlory) convertGender(gender modelUser.Gender) *assigner_engine_thrift.Gender {
	switch gender {
	case modelUser.GenderMale:
		return typeconv.ToPointer(assigner_engine_thrift.Gender_MALE)
	case modelUser.GenderFemale:
		return typeconv.ToPointer(assigner_engine_thrift.Gender_FEMALE)
	default:
		return nil
	}
}

func (r *RecallGlory) convertVIPType(vipType *modelUser.VIPType) *assigner_engine_thrift.VipType {
	if vipType == nil {
		return nil
	}
	switch typeconv.ToValue(vipType) {
	case modelUser.VIPTypeNormal:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_Normal)
	case modelUser.VIPTypeVIP:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_VIP)
	case modelUser.VIPTypeSVIP:
		return typeconv.ToPointer(assigner_engine_thrift.VipType_SVIP)
	default:
		return typeconv.ToPointer(assigner_engine_thrift.Request_VipType_DEFAULT)
	}
}

func (r *RecallGlory) constructUserPrivacySettings(privacySettings *modelUser.UserPrivacySettings) *assigner_engine_thrift.UserPrivacySettings {
	if privacySettings == nil {
		return nil
	}
	return &assigner_engine_thrift.UserPrivacySettings{
		PrivacyModel:               typeconv.ToPointer(assigner_engine_thrift.PrivacyModel(*privacySettings.PrivacyModel)),
		IsRecommendationAuthorized: privacySettings.IsRecommendationAuthorized,
	}
}
