package creativedb

import (
	"context"
	"net/url"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/track"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

const (
	ContentTypeArticle = "article"
	ContentTypeAnswer  = "answer"
	ContentTypeLive    = "live"
	ContentTypeAlbum   = "album"
)

const (
	CreativeLandingTypeOnlyURL         = 0
	CreativeLandingTypeOnlyCanvas      = 1
	CreativeLandingTypeURLAndCanvas    = 2
	CreativeLandingTypeCanvasANDCanvas = 3
)

const (
	CanvasTypeLanding = 0
	CanvasTypePopping = 1
)

const (
	cdnClientTypeAndroid int64 = 1
	cdnClientTypeIos     int64 = 2
)

const (
	LandingTypeH5       string = "h5"
	LandingTypeDeepLink string = "deep_link"
)

type AdCreativeInfo struct {
	CreativeID                  int64  `json:"creative_id" db:"creative_id,primary"`
	AdID                        int64  `json:"ad_id" db:"ad_id"`
	CampaignID                  int64  `json:"campaign_id" db:"campaign_id"`
	UserID                      int64  `json:"user_id" db:"user_id"`
	Asset                       string `json:"asset" db:"asset"`
	LandingURL                  string `json:"landing_url" db:"url,optional"`
	ImpressionTracksJSON        string `json:"imptrackers" db:"imptrackers,optional"`
	ClickTracksJSON             string `json:"clicktrackers" db:"clicktrackers,optional"`
	FooterType                  int64  `json:"footer_type" db:"footer_type,optional"`
	TraceMethod                 string `json:"trace_method" db:"trace_method,optional"`
	AppPromotionURL             string `json:"app_promotion_url" db:"app_promotion_url,optional"`
	DeepURL                     string `json:"deep_url" db:"deep_url,optional"`
	ZoneStyle                   string `json:"zone_style" db:"zone_style,optional"`
	ApkName                     string `json:"apk_name" db:"apk_name,optional"`
	BundleID                    string `json:"bundle_id" db:"bundle_id,optional"`
	TargetType                  string `json:"target_type" db:"target_type,optional"`
	UID                         int64  `json:"uid" db:"uid,optional"`
	FcBy                        int64  `json:"fc_by" db:"fc_by,optional"`
	EntityID                    int64  `json:"entity_id" db:"entity_id,optional"`
	CdnMap                      string `json:"cdn_map" db:"cdn_map,optional"`
	CanvasContent               string `json:"canvas_content" db:"canvas_content,optional"`
	ConversionTrackJS           string `json:"conversion_track_js" db:"conversion_track_js,optional"`
	NewZoneStyle                string `json:"new_zone_style" db:"new_zone_style,optional"`
	NewAsset                    string `json:"new_asset" db:"new_asset,optional"`
	CanvasRefType               int64  `json:"canvas_ref_type" db:"canvas_ref_type,optional"`
	AdSign                      int64  `json:"ad_sign" db:"ad_sign,optional"`
	ParentID                    int64  `json:"parent_id" db:"parent_id,optional"`
	CreativeCreateTime          int64  `json:"creative_create_time" db:"creative_create_time,optional"`
	AuthorMemberID              int64  `json:"author_member_id" db:"author_member_id,optional"`
	IsApkMarketDirect           int64  `json:"is_apk_market_direct" db:"is_apk_market_direct,optional"`
	ApkSize                     int64  `json:"apk_size" db:"apk_size,optional"`
	ContentUID                  int64  `json:"content_uid" db:"content_uid,optional"`
	FlowAttributionRatio        int64  `json:"flow_attribution_ratio" db:"flow_attribution_ratio"`
	FlowAttributionStatus       int64  `json:"flow_attribution_status" db:"flow_attribution_status"`
	ExpansionCollisionFlowRatio int64  `json:"expansion_collision_flow_ratio" db:"expansion_collision_flow_ratio"`
	ExpansionCollisionStatus    int64  `json:"expansion_collision_status" db:"expansion_collision_status"`
	ZMLandingURL                string `json:"zm_landing_url" db:"zm_landing_url"`
	IsCreateChild               int64  `json:"is_create_child" db:"is_create_child"`
	MLandingURL                 string `json:"m_landing_url" db:"m_landing_url"`
	AndroidPackageName          string `json:"android_package_name" db:"android_package_name,optional"`
	IOSBundleID                 string `json:"ios_bundle_id" db:"ios_bundle_id,optional"`
	APPInfoJSON                 string `json:"app_info" db:"app_info"`

	MessageID      int64  `json:"msg_id"`
	MessageVersion int64  `json:"msg_version" db:"version,optional"`
	MessageType    string `json:"msg_type"`
	MessageTime    int64  `json:"msg_time"`

	AssetStruct      AssetInfo
	NewAssetStruct   *ad_v2.Asset
	ConversionScript *Script
	CdnURLMapAndroid map[string]string
	CdnURLMapIos     map[string]string
	Style            *styles
	StyleCacheMap    map[int64]string
	CanvasData       *CanvasData
	ContentType      string
	VideoIDInt64     int64
	ImpressionTracks []string
	ClickTracks      []string
	CarouselType     *string
	Deeplink         string
	C2SImpTracks     []string
	S2SImpTracks     []string
	C2SClickTracks   []string
	S2SClickTracks   []string
	APPInfoStruct    *APPInfo
}

func (ac *AdCreativeInfo) Parse(ctx context.Context) bool {

	if !ac.parseAsset(ctx) {
		return false
	}
	if !ac.parseNewAsset(ctx) {
		return false
	}
	ac.parseCdnMap(ctx)
	ac.parseConversionScript(ctx)
	ac.parseCanvasInfo(ctx)
	ac.parseStyle(ctx)
	ac.parseNewStyle(ctx)
	ac.parseContentType(ctx)
	ac.parseVideoID()
	ac.parseTrack(ctx)
	ac.parseAppInfo(ctx)

	return ac.checkLanding()
}

func (ac *AdCreativeInfo) parseAsset(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ac.Asset), &ac.AssetStruct); e != nil {
		log.Errorf(ctx, "cache: creative info parse asset error [%d][%s]%s", ac.CreativeID, e.Error(), ac.Asset)
		return false
	}
	return true
}

func (ac *AdCreativeInfo) parseNewAsset(ctx context.Context) bool {
	if e := json.Unmarshal([]byte(ac.NewAsset), &ac.NewAssetStruct); e != nil {
		log.Errorf(ctx, "cache: creative info parse new asset error [%d][%s]%s", ac.CreativeID, e.Error(), ac.NewAsset)
		return false
	}
	if ac.NewAssetStruct != nil {
		ac.Deeplink = ac.NewAssetStruct.GetDeepURL()
	}
	return true
}

func (ac *AdCreativeInfo) parseCdnMap(ctx context.Context) {
	if ac.CdnMap == "" {
		return
	}

	var cdnList []*CdnJSON
	if e := json.Unmarshal([]byte(ac.CdnMap), &cdnList); e != nil {
		log.Errorf(ctx, "cache: creative info parse cdn error [%s]%s", e.Error(), ac.CdnMap)
	} else {
		for _, cdn := range cdnList {
			switch cdn.ClientType {
			case cdnClientTypeAndroid:
				ac.CdnURLMapAndroid = cdn.URLMap
			case cdnClientTypeIos:
				ac.CdnURLMapIos = cdn.URLMap
			default:
				log.Errorf(ctx, "cache: creative info parse cdn unknown client type:[%d]", cdn.ClientType)
			}
		}
	}
}

func (ac *AdCreativeInfo) parseConversionScript(ctx context.Context) {
	if ac.ConversionTrackJS != "" {
		ac.ConversionScript = &Script{}
		if e := json.Unmarshal([]byte(ac.ConversionTrackJS), ac.ConversionScript); e != nil {
			log.Errorf(ctx, "cache: creative info parse ConversionTrackJS error [%s]%s", e.Error(), ac.ConversionTrackJS)
		}
	}
}

func (ac *AdCreativeInfo) parseCanvasInfo(ctx context.Context) {
	if ac.CanvasContent == "" {
		return
	}

	var canvasJSON []*CanvasInfo
	if e := json.Unmarshal([]byte(ac.CanvasContent), &canvasJSON); e != nil {
		log.Errorf(ctx, "cache: creative info parse CanvasContent error [%s]%s", e.Error(), ac.CanvasContent)
		return
	}
	ac.CanvasData = newCanvasData(canvasJSON)
}

func (ac *AdCreativeInfo) parseStyle(ctx context.Context) {
	if ac.ZoneStyle == "" {
		return
	}
	ac.StyleCacheMap = make(map[int64]string)
	if e := json.Unmarshal([]byte(ac.ZoneStyle), &ac.StyleCacheMap); e != nil {
		log.Errorf(ctx, "cache: parse style [%d][%s]%s", ac.CreativeID, ac.ZoneStyle, e.Error())
	}
}

func (ac *AdCreativeInfo) parseNewStyle(ctx context.Context) {
	if ac.NewZoneStyle == "" {
		return
	}
	if ac.Style = newStyles(ac.NewZoneStyle); ac.Style == nil {
		log.Errorf(ctx, "cache: creative [%d] new_zone_style[%s] Unmarshal fail", ac.CreativeID, ac.NewZoneStyle)
	}
}

func (ac *AdCreativeInfo) parseContentType(ctx context.Context) {
	if ac.EntityID == 0 {
		return
	}
	if ac.TargetType != TargetTypeNative && ac.TargetType != TargetTypeArticle {
		return
	}
	url, err := url.Parse(ac.LandingURL)
	if err != nil {
		log.Error(ctx, "cache: parse landing url:", err)
		return
	}

	if strings.Contains(url.Hostname(), "zhuanlan") {
		ac.ContentType = ContentTypeArticle
		return
	}

	if strings.Contains(url.EscapedPath(), "answer") {
		ac.ContentType = ContentTypeAnswer
		return
	}

	if strings.Contains(url.EscapedPath(), "live") {
		ac.ContentType = ContentTypeLive
		return
	}

	if strings.Contains(url.EscapedPath(), "albums") {
		ac.ContentType = ContentTypeAlbum
		return
	}
}

func (ac *AdCreativeInfo) parseVideoID() {
	if ac.AssetStruct.Video.ID != "" {
		if videoID, e := strconv.ParseInt(ac.AssetStruct.Video.ID, 10, 64); e == nil {
			ac.VideoIDInt64 = videoID
		}
	}
}

func (ac *AdCreativeInfo) parseTrack(ctx context.Context) {
	ac.ImpressionTracks = ac.parseTrackJSON(ctx, ac.ImpressionTracksJSON)
	ac.ClickTracks = ac.parseTrackJSON(ctx, ac.ClickTracksJSON)

	ac.S2SImpTracks, ac.C2SImpTracks = ac.parseS2STrack(ctx, ac.ImpressionTracks)
	ac.S2SClickTracks, ac.C2SClickTracks = ac.parseS2STrack(ctx, ac.ClickTracks)
}

func (ac *AdCreativeInfo) parseAppInfo(ctx context.Context) {
	if ac.APPInfoJSON == "" {
		return
	}
	var appInfo APPInfo
	if e := json.Unmarshal([]byte(ac.APPInfoJSON), &appInfo); e != nil {
		log.Errorf(ctx, "cache: creative info parse app info error %d[%s]%s", ac.CreativeID, e.Error(), ac.APPInfoJSON)
		return
	}

	if appInfo.Name == "" ||
		appInfo.AppVersion == "" ||
		appInfo.Developer == "" ||
		appInfo.AppPrivacyURL == "" ||
		appInfo.AppPermissionsURL == "" {
		return
	}

	ac.APPInfoStruct = &appInfo
}

func (ac *AdCreativeInfo) parseS2STrack(ctx context.Context, tracks []string) (s2s, c2s []string) {
	if len(tracks) == 0 {
		return nil, nil
	}

	for _, tk := range tracks {
		if track.IsS2S(ctx, tk) {
			s2s = append(s2s, tk)
		} else {
			c2s = append(c2s, tk)
		}
	}
	return
}

func (ac *AdCreativeInfo) parseTrackJSON(ctx context.Context, str string) []string {
	if str == "" {
		return nil
	}
	var tracks []string
	if e := json.Unmarshal([]byte(str), &tracks); e != nil {
		log.Errorf(ctx, "cache: creative info parse track error [%d][%s]%s", ac.CreativeID, e.Error(), str)
		return nil
	}
	if len(tracks) == 0 {
		return nil
	}
	ret := make([]string, 0, len(tracks))
	for _, track := range tracks {
		if url := strings.TrimSpace(track); url != "" {
			ret = append(ret, url)
		}
	}
	return ret
}

func (ac *AdCreativeInfo) checkLanding() bool {
	switch ac.CanvasRefType {
	case CreativeLandingTypeOnlyURL:
		ac.CanvasData = nil
		return ac.LandingURL != ""
	case CreativeLandingTypeOnlyCanvas:
		if ac.CanvasData != nil {
			ac.CanvasData.CanvasPopping = nil
			return ac.CanvasData.CanvasLanding != nil
		}
		return false
	case CreativeLandingTypeURLAndCanvas:
		if ac.CanvasData != nil {
			ac.CanvasData.CanvasLanding = nil
			return ac.LandingURL != "" && ac.CanvasData.CanvasPopping != nil
		}
		return false
	case CreativeLandingTypeCanvasANDCanvas:
		if ac.CanvasData != nil {
			ac.LandingURL = ""
			return ac.CanvasData.CanvasLanding != nil && ac.CanvasData.CanvasPopping != nil
		}
		return false
	default:
		return false
	}
}

type AssetInfo struct {
	Logo          LogoInfo      `json:"logo"`
	Sponsored     Element       `json:"sponsored"`
	Title         Element       `json:"title"`
	Desc          Element       `json:"desc"`
	Footer        Element       `json:"footer"`
	Cta           Element       `json:"cta"`
	Main          LogoInfo      `json:"main"`
	Gallery       []LogoInfo    `json:"gallery"`
	Video         VideoInfo     `json:"video"`
	Windows       []Window      `json:"window"`
	Render        *LogoInfo     `json:"render,omitempty"`
	Button        string        `json:"button"`
	Tmall         *bool         `json:"tmallCompetition"`
	VerticalVideo *VideoInfo    `json:"verticalVideo"`
	ImageVideos   []*ImageVideo `json:"imageVideos,omitempty"`
}

type LogoInfo struct {
	W      int64  `json:"w"`
	H      int64  `json:"h"`
	Token  string `json:"token"`
	Format string `json:"format"`
	Path   string `json:"path"`
	URL    string `json:"url"`
}

type Element struct {
	Value string `json:"value"`
}

type VideoInfo struct {
	ID         string  `json:"id"`
	WatchNum   *int64  `json:"watchNum"`
	ThumbImage *string `json:"thumbImage,omitempty"`
}

type Window struct {
	Name           Element  `json:"name"`
	SellPri        Element  `json:"sellPri"`
	OriPri         Element  `json:"oriPri"`
	SellerName     Element  `json:"sellerName"`
	SellerSite     Element  `json:"sellerSite"`
	SellerDeepLink Element  `json:"sellerDeepLink"`
	Img            LogoInfo `json:"img"`
}

type ImageVideo struct {
	Render LogoInfo  `json:"render"`
	Video  VideoInfo `json:"video"`
}

type Script struct {
	Version1 string `json:"version1"`
	Version2 string `json:"version2"`
}

type Style struct {
	Recommend     string `json:"recommend"`
	Follow        string `json:"follow"`
	Default       string `json:"default_value"`
	VerticalValue string `json:"vertical_value"`
}

type styles struct {
	info map[int64]Style
}

func newStyles(st string) *styles {
	var target []struct {
		Zone  int64 `json:"zone_id"`
		Style Style `json:"style"`
	}
	if err := json.Unmarshal([]byte(st), &target); err != nil {
		return nil
	}

	styles := &styles{
		info: make(map[int64]Style, len(target)),
	}
	for _, style := range target {
		styles.info[style.Zone] = style.Style
	}

	return styles
}

func (s *styles) GetNewStyle(zone int64, location string) *string {
	if s == nil {
		return nil
	}
	if style := s.get(zone, location); style != "" {
		return &style
	}
	return nil
}

func (s *styles) GetCarouselStyle(zoneID int64) *string {
	if style, ok := s.info[zoneID]; ok {
		return typeconv.ToPointer(style.VerticalValue)
	}
	return nil
}

func (s *styles) get(zoneID int64, location string) string {
	if style, ok := s.info[zoneID]; ok {
		ret := style.Default
		if zoneID == modelZone.AdZoneAppFeed {
			if location == zone.HomePageFollow && style.Follow != "" {
				ret = style.Follow
			} else if location == zone.HomePageRecommend && style.Recommend != "" {
				ret = style.Recommend
			}
		}
		return ret
	}
	return ""
}

type CanvasData struct {
	CanvasLanding *CanvasInfo
	CanvasPopping *CanvasInfo
}

type CanvasInfo struct {
	ID          int64  `json:"form_id"`
	Version     string `json:"version"`
	Type        int64  `json:"type"`
	Content     string `json:"canvas_content"`
	FormToken   string `json:"form_token"`
	SubmitURL   string `json:"submit_url"`
	CanvasToken string `json:"canvas_token"`
}

func newCanvasData(canvas []*CanvasInfo) *CanvasData {
	var canvasLanding, canvasPopping *CanvasInfo
	for _, ca := range canvas {
		switch ca.Type {
		case CanvasTypeLanding:
			canvasLanding = ca
		case CanvasTypePopping:
			canvasPopping = ca
		}
	}
	return &CanvasData{
		CanvasLanding: canvasLanding,
		CanvasPopping: canvasPopping,
	}
}

type CdnJSON struct {
	ClientType int64             `json:"client_type"`
	URLMap     map[string]string `json:"url_map"`
}

func (ac *AdCreativeInfo) GetPackageName(platform int64) string {
	switch platform {
	case modelContext.PlatformTypeAndroid, modelContext.PlatformHarmonyApp:
		if ac.AndroidPackageName != "" {
			return ac.AndroidPackageName
		} else {
			return ac.ApkName
		}
	case modelContext.PlatformTypeIOS:
		return ac.IOSBundleID
	}
	return ""
}
