package track

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	tr "net/url"
	"strconv"
	"strings"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/tokendb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

func (g *Generator) replaceThirdTrack(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, url string, rt ReplaceType) string {
	if url == "" {
		return ""
	}

	if strings.Contains(url, "tanx.com") {
		return g.replaceWithDongfeng(ctx, requestCtx, user, item, url)
	}

	if strings.Contains(url, "miaozhen.com") {
		return g.replaceWithMiaozhen(ctx, requestCtx, user, item, url)
	}

	if strings.Contains(url, "openapp.jdmobile://") {
		return g.replaceWithJingdong(requestCtx, user, url)
	}
	return g.replaceWithDefault(ctx, requestCtx, user, item, url, rt)
}

func (g *Generator) replaceWithDongfeng(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser,
	item *model.FrameItem, url string) string {
	if idfa := user.GetBizUser().DeviceInfo.IDFA; idfa != "" && g.needReplaceIDFA(ctx, requestCtx, item) {
		url = strings.ReplaceAll(url, TanxIDFA, idfa)
	}

	if imei := user.GetBizUser().DeviceInfo.IMEI; imei != "" {
		url = strings.ReplaceAll(url, TanxIMEI, imei)
	}
	url = g.replaceCAIDs(requestCtx, user, url)
	return url
}

func (g *Generator) replaceWithJingdong(requestCtx *model.FrameRequestContext, user *model.FrameUser, url string) string {
	return g.replaceCAIDs(requestCtx, user, url)
}

func (g *Generator) replaceCAIDs(requestCtx *model.FrameRequestContext, user *model.FrameUser, url string) string {
	if requestCtx.GetBizContext().PlatformType == modelContext.PlatformTypeIOS && len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		caidStrings := make([]string, 0, len(user.GetBizUser().DeviceInfo.CAIDs))
		for _, caid := range user.GetBizUser().DeviceInfo.CAIDs {
			caidStrings = append(caidStrings, caid.StringToVersion())
		}
		url = strings.ReplaceAll(url, DefaultCAID, tr.QueryEscape(strings.Join(caidStrings, ",")))
		return url
	}
	return url
}

func (g *Generator) replaceWithMiaozhen(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, url string) string {
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeIOS:
		url = strings.ReplaceAll(url, MiaoZhenOS, "1")
	case modelContext.PlatformTypeAndroid:
		url = strings.ReplaceAll(url, MiaoZhenOS, "0")
	default:
		url = strings.ReplaceAll(url, MiaoZhenOS, "3")
	}

	if ip := requestCtx.GetBizContext().UserIP; ip != "" {
		url = strings.ReplaceAll(url, MiaoZhenIP, ip)
	}

	if idfa := user.GetBizUser().DeviceInfo.IDFA; idfa != "" && g.needReplaceIDFA(ctx, requestCtx, item) {
		url = strings.ReplaceAll(url, MiaoZhenIDFA, idfa)
	}

	if imei := user.GetBizUser().DeviceInfo.IMEI; imei != "" {
		url = strings.ReplaceAll(url, MiaoZhenIMEI, g.md5([]byte(strings.ToLower(imei))))
	}

	if len(user.GetBizUser().DeviceInfo.CAIDs) > 0 {
		ret, _ := json.Marshal(user.GetBizUser().DeviceInfo.CAIDs)
		url = strings.ReplaceAll(url, MiaoZhenCAID, tr.QueryEscape(string(ret)))
	}

	return url
}

func (g *Generator) replaceWithDefault(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, url string, rt ReplaceType) string {
	original := strings.Contains(url, DefaultOriginal)

	callBack := tr.QueryEscape(strings.ReplaceAll(g.callbackURL(ctx, requestCtx, user, item), DefaultSessionID, plutusModel.GetDeliverID(ctx, item)))
	if rt == ReplaceTypeDeepURL && strings.HasPrefix(url, WechatSmallRoutinePrefix) {
		callBack = tr.QueryEscape(callBack)
	}

	url = strings.ReplaceAll(url, DefaultCallBack, callBack)

	url = g.replaceLanding(ctx, item, url)

	url = g.replaceMemberHashID(ctx, user, url)

	url = g.replaceOSDefault(requestCtx, url)

	url = g.replaceIMEIDefault(user, url, original)

	url = g.replaceAndroidIDDefault(user, url, original)

	url = g.replaceIDFADefault(ctx, requestCtx, user, item, url, original)

	if len(requestCtx.GetBizContext().UserIPV4) > 0 && len(requestCtx.GetBizContext().UserIP) > 0 {

		url = g.stringNotEmptyReplace(url, DefaultIP, requestCtx.GetBizContext().UserIPV4)

		url = g.stringNotEmptyReplace(url, DefaultIPV6, requestCtx.GetBizContext().UserIP)
	} else if len(requestCtx.GetBizContext().UserIPV4) > 0 {

		url = g.stringNotEmptyReplace(url, DefaultIP, requestCtx.GetBizContext().UserIPV4)

		url = g.stringNotEmptyReplace(url, DefaultIPV6, requestCtx.GetBizContext().UserIPV4)

	} else if len(requestCtx.GetBizContext().UserIP) > 0 {

		url = g.stringNotEmptyReplace(url, DefaultIP, requestCtx.GetBizContext().UserIP)

		url = g.stringNotEmptyReplace(url, DefaultIPV6, requestCtx.GetBizContext().UserIP)
	}

	url = g.stringNotEmptyReplace(url, DefaultUA, tr.QueryEscape(requestCtx.GetBizContext().UserAgent))

	url = strings.ReplaceAll(url, DefaultSessionID, plutusModel.GetDeliverID(ctx, item))

	url = strings.ReplaceAll(url, DefaultRequestID, requestCtx.GetBizContext().PVID)

	url = g.replaceWIKIDefault(user, url)

	url = strings.ReplaceAll(url, DefaultCreative, cast.ToString(g.getReplaceCreativeID(ctx, item)))

	url = strings.ReplaceAll(url, DefaultZhihuCreative, cast.ToString(plutusModel.GetCreativeID(ctx, item)))

	url = strings.ReplaceAll(url, DefaultZhihuAD, cast.ToString(plutusModel.GetAdID(ctx, item)))

	url = strings.ReplaceAll(url, DefaultCampaign, cast.ToString(plutusModel.GetCampaignID(ctx, item)))

	url = strings.ReplaceAll(url, DefaultAdZone, cast.ToString(requestCtx.GetBizContext().ZoneID))

	if rt != ReplaceTypeDeepURL {
		url = g.replaceDeepURL(ctx, requestCtx, user, item, url, plutusModel.GetCreativeInfo(ctx, item).DeepURL)
	}

	url = g.stringNotEmptyReplace(url, DefaultOAID, user.GetBizUser().DeviceInfo.OAID)

	url = g.replaceOaidMD5(url, user.GetBizUser().DeviceInfo.OAID, user.GetBizUser().DeviceInfo.OAIDMd5)

	url = g.stringNotEmptyReplace(url, DefaultCAID, requestCtx.GetBizContext().Headers["caid"])

	caid1, caid2 := modelUser.CaidsString(user.GetBizUser().DeviceInfo.CAIDs)

	url = g.stringNotEmptyReplace(url, DefaultCAIDVersion1, caid1)

	url = g.stringNotEmptyReplace(url, DefaultCAIDVersion2, caid2)

	url = strings.ReplaceAll(url, DefaultAdID, strconv.FormatInt(g.getReplaceAdID(ctx, item), 10))

	url = strings.ReplaceAll(url, DefaultAdvertiser, cast.ToString(plutusModel.GetUserID(ctx, item)))

	if deviceModel := user.GetBizUser().DeviceInfo.Model; deviceModel != "" {
		url = g.stringNotEmptyReplace(url, DefaultModel, tr.QueryEscape(deviceModel))
	}

	if release := user.GetBizUser().DeviceInfo.OsVersion; release != "" {
		url = g.stringNotEmptyReplace(url, DefaultOSVersion, tr.QueryEscape(release))
	}

	return url
}

func (g *Generator) replaceDeepURL(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, url string, deep string) string {
	if deep == "" {
		return url
	}
	if deep = g.DeepURL(ctx, requestCtx, user, item, deep); deep == "" {
		return url
	}
	return g.stringNotEmptyReplace(url, DefaultDeepLink, tr.QueryEscape(deep))
}

func (g *Generator) replaceOSDefault(requestCtx *model.FrameRequestContext, url string) string {
	switch requestCtx.GetBizContext().PlatformType {
	case modelContext.PlatformTypeIOS:
		url = strings.ReplaceAll(url, DefaultOS, "1")
	case modelContext.PlatformTypeAndroid:
		url = strings.ReplaceAll(url, DefaultOS, "0")
	case modelContext.PlatformHarmonyApp:
		url = strings.ReplaceAll(url, DefaultOS, "2")
	default:
		url = strings.ReplaceAll(url, DefaultOS, "3")
	}
	return url
}

func (g *Generator) replaceLanding(ctx context.Context, item *model.FrameItem, url string) string {
	if plutusModel.GetCreativeInfo(ctx, item).LandingURL == "" {
		return url
	}
	landing := tr.QueryEscape(plutusModel.GetCreativeInfo(ctx, item).LandingURL)
	return strings.ReplaceAll(url, DefaultLanding, landing)
}

func (g *Generator) replaceMemberHashID(ctx context.Context, user *model.FrameUser, url string) string {
	if plutusModel.GetMemberHashID(ctx, user) == "" {
		return url
	}
	return strings.ReplaceAll(url, DefaultMemberHashID, plutusModel.GetMemberHashID(ctx, user))
}

func (g *Generator) replaceIMEIDefault(user *model.FrameUser, url string, original bool) string {
	if imei := user.GetBizUser().DeviceInfo.IMEI; imei != "" {
		if original {
			url = strings.ReplaceAll(url, DefaultIMEI, imei)
		} else {
			url = strings.ReplaceAll(url, DefaultIMEI, g.md5([]byte(strings.ToLower(imei))))
		}
	}
	return url
}

func (g *Generator) replaceIDFADefault(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, item *model.FrameItem, url string, original bool) string {
	if !g.needReplaceIDFA(ctx, requestCtx, item) {
		return url
	}
	idfa := user.GetBizUser().DeviceInfo.IDFA
	if idfa != "" {
		if original {
			return strings.ReplaceAll(url, DefaultIDFA, idfa)
		}
	}

	if original {
		return url
	}

	if idfa != "" {
		return strings.ReplaceAll(url, DefaultIDFA, g.md5([]byte(strings.ToUpper(idfa))))
	}

	if user.GetBizUser().DeviceInfo.IDFAMd5 != "" {
		return strings.ReplaceAll(url, DefaultIDFA, user.GetBizUser().DeviceInfo.IDFAMd5)
	}

	return url
}

func (g *Generator) replaceAndroidIDDefault(user *model.FrameUser, url string, original bool) string {
	if androidID := user.GetBizUser().DeviceInfo.AndroidID; androidID != "" {
		if original {
			url = strings.ReplaceAll(url, DefaultAndroid, androidID)
		} else {
			url = strings.ReplaceAll(url, DefaultAndroid, g.md5([]byte(strings.ToLower(androidID))))
		}
	}
	return url
}

func (g *Generator) md5(bytes []byte) string {
	md5str := md5.New()
	md5str.Write(bytes)
	return hex.EncodeToString(md5str.Sum(nil))
}

func (g *Generator) replaceWIKIDefault(user *model.FrameUser, url string) string {
	switch user.GetBizUser().DeviceInfo.Network {
	case modelContext.NetworkTypeWIFI:
		url = strings.ReplaceAll(url, DefaultWIKI, "1")
	case modelContext.NetworkType2G, modelContext.NetworkType3G, modelContext.NetworkType4G:
		url = strings.ReplaceAll(url, DefaultWIKI, "0")
	}
	return url
}

func (g *Generator) stringNotEmptyReplace(url string, macro string, value string) string {
	if value != "" {
		url = strings.ReplaceAll(url, macro, value)
	}
	return url
}

func (g *Generator) getReplaceCreativeID(ctx context.Context, item *model.FrameItem) int64 {
	creativeID := plutusModel.GetCreativeID(ctx, item)
	if plutusModel.GetCreativeInfo(ctx, item).ParentID > 0 {
		creativeID = plutusModel.GetCreativeInfo(ctx, item).ParentID
	}
	return creativeID
}

func (g *Generator) getReplaceAdID(ctx context.Context, item *model.FrameItem) int64 {
	adID := plutusModel.GetAdID(ctx, item)
	plutusModel.GetIndexAd(ctx, item).GetAdParentID()
	if plutusModel.GetIndexAd(ctx, item).GetAdParentID() > 0 {
		adID = plutusModel.GetIndexAd(ctx, item).GetAdParentID()
	}
	return adID
}

func (g *Generator) needReplaceIDFA(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) bool {

	if requestCtx.GetBizContext().Headers["idfa_src"] != "du" {
		return true
	}

	if token, err := tokendb.GetNoDigitalUnionIDFA(g.ray, ctx, plutusModel.GetUserID(ctx, item)); err != nil || token == nil {
		return true
	}
	return false
}

func (g *Generator) replaceOaidMD5(url string, oaid string, oaidMd5 string) string {
	if oaid != "" {
		return strings.ReplaceAll(url, DefaultOAIDMD5, g.md5([]byte(oaid)))
	}
	if oaidMd5 != "" {
		return strings.ReplaceAll(url, DefaultOAIDMD5, oaidMd5)
	}
	return url
}
