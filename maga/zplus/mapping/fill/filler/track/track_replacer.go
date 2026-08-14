package track

import (
	"context"
	"fmt"
	url2 "net/url"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/cafe/config"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/cryptor"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	model2 "git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping/fill/filler/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type callBackReplaceParams struct {
	SessionID       string
	Platform        int64
	ZoneID          int64
	AdID            int64
	CreativeID      string
	Scheme          string
	ED              string
	AdvertiserID    string
	ServiceProvider int
}

type callBack struct {
	URL              string
	Params           *callBackReplaceParams
	BootAdvertiserKV db.KV[string, *model2.BootAdvertisersConfig]
}

func (cb *callBack) generateCallBackURL(ctx context.Context) {
	cb.URL = fmt.Sprintf("%s?si=%s&zid=%s&aid=%s&cid=%s&event=%s&value=%s&ts=%s&ad_si=%s&cbed=%s&service_provider=%d",
		cb.Params.Scheme, CallBackSI, CallBackZID, CallBackAID,
		CallBackCID, CallBackEvent, CallBackValue, CallBackTS, CallBackSI, CallBackCBED, cb.Params.ServiceProvider)
	if cb.checkCanAddZPT(ctx) {
		cb.URL = fmt.Sprintf("%s&zpt=%s", cb.URL, MacroZPlusProductType)
	}
	cb.replaceSIDefault().replaceZoneIDDefault().replaceAdIDDefault().replaceCreativeIDDefault().replaceCBEDDefault()
}

func (cb *callBack) checkCanAddZPT(ctx context.Context) bool {
	advertiserCnf, err := cb.BootAdvertiserKV.Get(ctx, bootAdvertisersConfKey)
	if err != nil || advertiserCnf == nil {
		return false
	}
	return advertiserCnf.CanAddZPT(cb.Params.AdvertiserID)
}

func (cb *callBack) replaceSIDefault() *callBack {
	cb.URL = strings.ReplaceAll(cb.URL, CallBackSI, cb.Params.SessionID)
	return cb
}

func (cb *callBack) replaceZoneIDDefault() *callBack {
	cb.URL = strings.ReplaceAll(cb.URL, CallBackZID, strconv.FormatInt(cb.Params.ZoneID, 10))
	return cb
}

func (cb *callBack) replaceAdIDDefault() *callBack {
	if cb.Params.AdID == 0 {
		return cb
	}

	cb.URL = strings.ReplaceAll(cb.URL, CallBackAID, strconv.FormatInt(cb.Params.AdID, 10))
	return cb
}

func (cb *callBack) replaceCreativeIDDefault() *callBack {
	if cb.Params.CreativeID == "" {
		return cb
	}

	cb.URL = strings.ReplaceAll(cb.URL, CallBackCID, cb.Params.CreativeID)
	return cb
}

func (cb *callBack) replaceCBEDDefault() *callBack {
	if cb.Params.ED == "" {
		return cb
	}

	cb.URL = strings.ReplaceAll(cb.URL, CallBackCBED, cb.Params.ED)
	return cb
}

type trackReplacer struct {
	*BaseTrackParam
	ZoneID       int64
	SessionID    string
	CreativeID   string
	LandingURL   string
	CB           *callBack
	Typ          int
	AdID         string
	CampaignID   string
	AdvertiserID string
	IsPCRequest  bool
	ContentID    string
	ContentType  string
}

func newTrackReplacer(param *GenerateParam, edEncrypted string, callbackScheme string, trackType int) *trackReplacer {
	cb := &callBack{
		Params: &callBackReplaceParams{
			SessionID:       param.SessionID,
			Platform:        param.User.GetBizUser().DeviceInfo.PlatformOS,
			ZoneID:          param.RequestCtx.GetBizContext().ZoneID,
			AdID:            param.Item.Promotion.AdID,
			CreativeID:      strconv.FormatInt(param.Item.Creative.CreativeID, 10),
			Scheme:          callbackScheme,
			ED:              edEncrypted,
			AdvertiserID:    strconv.FormatInt(param.MagaItem.UserID, 10),
			ServiceProvider: param.Item.Promotion.ServiceProvider,
		},
		BootAdvertiserKV: param.BootAdvertisrKV,
	}

	return &trackReplacer{
		BaseTrackParam: param.BaseTrack,
		SessionID:      param.SessionID,
		CreativeID:     strconv.FormatInt(param.MagaItem.CreativeID, 10),
		LandingURL:     param.Item.Creative.LandingURL,
		CB:             cb,
		Typ:            trackType,
		AdID:           strconv.FormatInt(param.Item.Promotion.AdID, 10),
		CampaignID:     strconv.FormatInt(param.Item.Promotion.CampID, 10),
		AdvertiserID:   strconv.FormatInt(param.MagaItem.UserID, 10),
		ContentID:      strconv.FormatInt(param.Item.Creative.ContentID, 10),
		ContentType:    param.Item.Creative.ContentType,
		IsPCRequest:    param.User.GetBizUser().DeviceInfo.IsPcRequest(),
	}
}

func (tk *trackReplacer) ReplaceThirdTrack(ctx context.Context, url string, pi *promotion.Promotion) string {
	if url == "" {
		return ""
	}
	if strings.Contains(url, "tanx.com") {
		if pi != nil && pi.AgentID == aLiUdAgentID {
			url = tk.replaceOSALiUd(url)
		}
		return tk.replaceWithDongfeng(ctx, url)
	}

	if strings.Contains(url, "miaozhen.com") {
		return tk.replaceWithMiaozhen(ctx, url)
	}

	if strings.Contains(url, "alihealth.taobao.com") {
		return tk.replaceWithYuntaiCid(ctx, url)
	}

	return tk.replaceWithDefault(ctx, url)
}

func (tk *trackReplacer) replaceWithYuntaiCid(ctx context.Context, url string) string {

	if tk.IsPCRequest && tk.UserEquipmentInfo != nil {
		tk.AndroidID = tk.UserEquipmentInfo.AndroidID
		tk.OAID = tk.UserEquipmentInfo.Oaid
		tk.IDFA = tk.UserEquipmentInfo.Idfa
		tk.IMEI = tk.UserEquipmentInfo.Imei
		tk.CAID = tk.UserEquipmentInfo.Caid
		tk.CAID2 = tk.UserEquipmentInfo.Caid2
		if tk.UserEquipmentInfo.Os == modelContext.PlatformIOSStr {
			tk.Platform = zplusUser.OsIOS
		} else if tk.UserEquipmentInfo.Os == modelContext.PlatformAndroidStr {
			tk.Platform = zplusUser.OsAndroid
		} else {
			tk.Platform = zplusUser.OsUnset
		}
	}

	url = tk.replaceWithDefault(ctx, url)

	if tk.Platform == zplusUser.OsIOS {
		url = tk.stringNotEmptyReplace(url, DefaultCaidMix, url2.QueryEscape("[{\"version\":\""+tk.CAID+"\"},{\"version2\":\""+tk.CAID2+"\"}]"))
	}

	return url
}

func (tk *trackReplacer) replaceOSALiUd(url string) string {
	switch tk.Platform {
	case zplusUser.OsIOS:
		url = strings.ReplaceAll(url, DefaultOS, "1")
	case zplusUser.OsAndroid:
		url = strings.ReplaceAll(url, DefaultOS, "2")
	default:
		url = strings.ReplaceAll(url, DefaultOS, "3")
	}
	return url
}

func (tk *trackReplacer) replaceWithDongfeng(ctx context.Context, url string) string {
	if tk.IDFA != "" && tk.IsReplaceIDFA() {
		url = strings.ReplaceAll(url, TanxIDFA, tk.IDFA)
	}

	if tk.IMEI != "" {
		url = strings.ReplaceAll(url, TanxIMEI, tk.IMEI)
	}

	if tk.AdID != "" {
		url = strings.ReplaceAll(url, TanxAID, tk.AdID)
	}

	if tk.CampaignID != "" {
		url = strings.ReplaceAll(url, TanxCAMPAIGNID, tk.CampaignID)
	}

	if tk.CreativeID != "" {
		url = strings.ReplaceAll(url, TanxCID, tk.CreativeID)
	}

	if tk.SessionID != "" {
		url = strings.ReplaceAll(url, TanxREQUESTID, tk.SessionID)
	}

	if tk.AdvertiserID != "" {
		url = strings.ReplaceAll(url, TanxADVID, tk.AdvertiserID)
	}

	if tk.needReplaceCallBack() {
		url = tk.replaceCallBackDefault(ctx, url, TanxCallBack)
	}

	return url
}

func (tk *trackReplacer) IsReplaceIDFA() bool {

	var isShieldAdvertiserID bool
	shieldAdvertiserIDs := config.GetStringArray(apolloKeyShieldIdfaAdvertiserIDs, ",", []string{})
	if tk.AdvertiserID != "" && slices.Contains(shieldAdvertiserIDs, tk.AdvertiserID) {
		isShieldAdvertiserID = true
	}

	if tk.CB.Params.Platform == zplusUser.OsIOS && isShieldAdvertiserID && tk.BaseTrackParam.IsDuIDFA {

		return false
	}

	return true
}

func (tk *trackReplacer) needReplaceCallBack() bool {
	if tk.Typ == TrackTyeViewX || tk.Typ == TrackTyeClick {
		return true
	}

	return false
}

func (tk *trackReplacer) replaceCallBackDefault(ctx context.Context, url string, macro string) string {
	tk.CB.generateCallBackURL(ctx)
	cbURL := url2.QueryEscape(tk.CB.URL)
	url = strings.ReplaceAll(url, macro, cbURL)
	return url
}

func (tk *trackReplacer) replaceWithMiaozhen(ctx context.Context, url string) string {
	switch tk.Platform {
	case zplusUser.OsIOS:
		url = strings.ReplaceAll(url, MiaoZhenOS, "1")
	case zplusUser.OsAndroid:
		url = strings.ReplaceAll(url, MiaoZhenOS, "0")
	default:
		url = strings.ReplaceAll(url, MiaoZhenOS, "3")
	}

	if tk.UserIP != "" {
		url = strings.ReplaceAll(url, MiaoZhenIP, tk.UserIP)
	}

	if tk.IDFA != "" && tk.IsReplaceIDFA() {
		url = strings.ReplaceAll(url, MiaoZhenIDFA, tk.IDFA)
	}

	if tk.RequestID != "" {
		url = strings.ReplaceAll(url, MiaoZhenRequestID, tk.RequestID)
	}

	if tk.IMEI != "" {
		url = strings.ReplaceAll(url, MiaoZhenIMEI, cryptor.Md5String(strings.ToLower(tk.IMEI)))
	}

	if tk.needReplaceCallBack() {
		url = tk.replaceCallBackDefault(ctx, url, MiaoZhenCallBack)
	}

	return url
}

func (tk *trackReplacer) replaceWithDefault(ctx context.Context, url string) string {
	original := strings.Contains(url, DefaultOriginal)

	url = tk.replaceLanding(url)

	url = tk.replaceOSDefault(url)

	url = tk.replaceIMEIDefault(url, original)

	url = tk.replaceAndroidIDDefault(url, original)

	url = tk.replaceIDFADefault(url, original)

	url = tk.stringNotEmptyReplace(url, DefaultIP, tk.UserIP)

	url = tk.stringNotEmptyReplace(url, DefaultIPV4, tk.UserIPV4)

	url = tk.stringNotEmptyReplace(url, DefaultUA, url2.QueryEscape(tk.UserAgent))

	url = strings.ReplaceAll(url, DefaultSessionID, tk.SessionID)

	url = tk.replaceWIKIDefault(url)

	url = strings.ReplaceAll(url, DefaultCreative, tk.CreativeID)

	url = strings.ReplaceAll(url, DefaultZhihuCreative, tk.CreativeID)

	url = tk.stringNotEmptyReplace(url, DefaultOAID, tk.OAID)

	if !strings.Contains(url, CallBackDomain) {
		url = tk.replaceCallBackDefault(ctx, url, DefaultCallBack)
	}

	if tk.Platform == zplusUser.OsIOS {
		url = tk.stringNotEmptyReplace(url, DefaultCaid, tk.CAID)
		url = tk.stringNotEmptyReplace(url, DefaultCaid2, tk.CAID2)
	}

	if tk.AdvertiserID != "" {
		url = tk.stringNotEmptyReplace(url, DefaultAdvertiserID, tk.AdvertiserID)
	}

	if tk.ContentID != "" {
		url = tk.stringNotEmptyReplace(url, DefaultContentID, tk.ContentID)
	}

	if tk.ContentType != "" {
		url = tk.stringNotEmptyReplace(url, DefaultContentType, tk.ContentType)
	}

	return url
}

func (tk *trackReplacer) replaceLanding(url string) string {
	if tk.LandingURL == "" {
		return url
	}
	landing := url2.QueryEscape(tk.LandingURL)
	return strings.ReplaceAll(url, DefaultLanding, landing)
}

func (tk *trackReplacer) replaceIMEIDefault(url string, original bool) string {
	if tk.IMEI != "" {
		if original {
			url = strings.ReplaceAll(url, DefaultIMEI, tk.IMEI)
		} else {
			url = strings.ReplaceAll(url, DefaultIMEI, cryptor.Md5String(strings.ToLower(tk.IMEI)))
		}
	}
	return url
}

func (tk *trackReplacer) replaceIDFADefault(url string, original bool) string {
	if tk.IDFA != "" && tk.IsReplaceIDFA() {
		if original {
			url = strings.ReplaceAll(url, DefaultIDFA, tk.IDFA)
		} else {
			url = strings.ReplaceAll(url, DefaultIDFA, cryptor.Md5String(strings.ToUpper(tk.IDFA)))
		}
	}
	return url
}

func (tk *trackReplacer) replaceAndroidIDDefault(url string, original bool) string {
	if tk.AndroidID != "" {
		if original {
			url = strings.ReplaceAll(url, DefaultAndroid, tk.AndroidID)
		} else {
			url = strings.ReplaceAll(url, DefaultAndroid, cryptor.Md5String(strings.ToLower(tk.AndroidID)))
		}
	}
	return url
}

func (tk *trackReplacer) replaceOSDefault(url string) string {
	switch tk.Platform {
	case zplusUser.OsIOS:
		url = strings.ReplaceAll(url, DefaultOS, "1")
	case zplusUser.OsAndroid:
		url = strings.ReplaceAll(url, DefaultOS, "0")
	default:
		url = strings.ReplaceAll(url, DefaultOS, "3")
	}
	return url
}

func (tk *trackReplacer) stringNotEmptyReplace(url string, macro string, value string) string {
	if value != "" {
		url = strings.ReplaceAll(url, macro, value)
	}
	return url
}

func (tk *trackReplacer) replaceWIKIDefault(url string) string {
	switch tk.NetworkType {
	case NetworkTypeWIFI:
		url = strings.ReplaceAll(url, DefaultWIKI, "1")
	case NetworkType2G, NetworkType3G, NetworkType4G:
		url = strings.ReplaceAll(url, DefaultWIKI, "0")
	default:
		url = strings.ReplaceAll(url, DefaultWIKI, "0")
	}
	return url
}
