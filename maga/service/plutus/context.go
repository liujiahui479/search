package service

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"github.com/spf13/cast"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/version"
)

func (s *PlutusService) constructBizContext(ctx context.Context, request *assigner_engine_thrift.Request, header map[string]string) *modelContext.Context {
	pandora := &plutusContext.Context{}
	bizCtx := &modelContext.Context{Pandora: pandora}

	bizCtx.Timestamp = time.Now()
	bizCtx.ZoneID = request.GetAdZoneID()
	bizCtx.UserIP = request.GetUserIP()
	bizCtx.UserAgent = request.UserAgent
	bizCtx.Scroll = request.GetScroll()
	bizCtx.ClientVersion = request.GetVersion()
	bizCtx.Sugar = request.GetSuger()
	bizCtx.AppZa = request.GetAppZa()
	bizCtx.Prefetch = request.GetPrefetch()
	bizCtx.IsDebug = request.GetIsDebug()
	bizCtx.Preview = s.getPreview(ctx, request.GetAdZoneID(), request.GetAdPreview())
	bizCtx.PVID = request.GetPvID()
	bizCtx.AppType = cast.ToInt(header["app_type"])

	bizCtx.Headers = header
	bizCtx.UserBrushNum = request.GetBrushNum()
	bizCtx.CityCode = s.getCityCode(header)
	bizCtx.PlatformType = int64(request.GetPlatformType())
	bizCtx.PVIDs = request.GetPvIds()
	bizCtx.ChannelID = request.GetChannelID()
	bizCtx.AdSlotPositions = request.GetAdSlotPositions()
	bizCtx.BundleID = request.GetBundleID()
	bizCtx.MediaSourceType = request.GetMediaSourceType()
	bizCtx.ThirdZoneID = header["zone_id"]
	bizCtx.BundleVersion = request.GetBundleVersion()
	bizCtx.UserIPV4 = header["x-ad-ipv4"]

	pandora.SearchWords = request.GetSearchWords()
	pandora.SearchQuery = request.GetQuery()
	pandora.QueryBertD64 = request.GetQueryBertD64()
	pandora.QueryBertD128 = request.GetQueryBertD128()
	pandora.TopicID = request.GetTopicID()
	pandora.MediaType = request.GetMediaType()

	pandora.ContextAnswerID = request.GetAnswerID()
	pandora.ContextArticleID = request.GetArticleID()
	pandora.ContextQuestionID = request.GetQuestionID()

	pandora.StartType = request.GetStartType()
	pandora.IsNewUser = request.GetIsNewUser()

	pandora.ZmSessionID = request.GetZmSessionID()
	pandora.ZmAge = s.getZMAge(request.Age)
	pandora.ZmCityCode = request.GetCityCode()
	pandora.ZMCrowdPackageIDs = s.getZMCrowdPackageIDs(header["crowd_package_ids"])
	pandora.ZMImageRatio = s.getZMImageRatio(header)

	pandora.OperatorType = header["operatortype"]
	pandora.DeviceID, pandora.DeviceIDType = s.getDevice(request.GetPlatformType(), header)

	pandora.PageIndex = s.getPageIndex(request.GetReferer())

	pandora.Latitude, pandora.Longitude = s.getCoordinate(ctx, header)
	pandora.Location = request.GetLocation()
	pandora.HomePageType = s.getHomePageType(request)
	pandora.FullSize = request.GetSize()
	pandora.NonFullSize = request.GetNonFullSize()

	pandora.ContentLength = request.GetContentLen()
	pandora.AdCount = s.getAdCount(request)

	pandora.XAdStyles = s.getAdStyle(header["x-ad-styles"])
	pandora.XAbParam = header["x-ab-param"]
	pandora.AdIndexAdjust = header["ad-index-adjust"]
	pandora.CoordLat = header["coord_lat"]
	pandora.CoordLng = header["coord_lng"]
	pandora.AdNativeType = header["ad_native_type"]
	pandora.UtmSource = header["utm_source"]
	pandora.StressTest = header["baggage-flow-tag"]
	pandora.LinkageExpInfo = s.getLinkExpValue(header["linkage-exp-info"])
	pandora.CanvasVersion = s.getCanvasVersion(request.GetAdZoneID(), request.GetVersion(), header)
	pandora.EcpmThresholdLevel = s.getEcpmThresholdLevel(request, header)
	pandora.RetentionData.NotOK = header["plutus_next_user"] != "1"
	pandora.NewInstallRetargetData.RequestNotOK = header["plutus_new_install"] != "1"

	pkgType, _ := strconv.ParseInt(header["channel_pos_package_type"], 10, 8)
	pandora.ChannelType = int(pkgType)
	return bizCtx
}

func (s *PlutusService) getCityCode(header map[string]string) int64 {
	strCityCode := header["ip_city_code"]
	if strCityCode == "" {
		strCityCode = header["lbs_city_code"]
	}
	if strCityCode == "" {
		return 0
	}
	return cast.ToInt64(strCityCode)
}

func (s *PlutusService) getHomePageType(request *assigner_engine_thrift.Request) string {
	if request.GetAdZoneID() != zone.AdZoneAppFeed {
		return ""
	} else {
		return request.GetLocation()
	}
}

func (s *PlutusService) getDevice(platformType assigner_engine_thrift.PlatformType, header map[string]string) (string, int64) {
	caids := s.getCAID(header)
	switch platformType {
	case assigner_engine_thrift.PlatformType_IOS:
		if idfa, ok := header["idfa"]; ok && idfa != "" {
			return idfa, plutusModel.DeviceIDTypeIDFA
		}
		if len(caids) > 0 {
			return caids[0].Caid, plutusModel.DeviceIDTypeCAID
		}
	case assigner_engine_thrift.PlatformType_ANDROID:
		if imei, ok := header["imei"]; ok && imei != "" {
			return imei, plutusModel.DeviceIDTypeIMEI
		}
		if oaid, ok := header["oaid"]; ok && oaid != "" {
			return oaid, plutusModel.DeviceIDTypeOAID
		}
		if androidID, ok := header["android_id"]; ok && androidID != "" {
			return androidID, plutusModel.DeviceIDTypeANDROIDID
		}
	}
	return "", plutusModel.DeviceIDTypeDefault
}

func (s *PlutusService) getCAID(info map[string]string) []*modelUser.CaidInfo {
	caid1 := info["caid1"]
	caidVersion1 := info["caid_version1"]
	caid2 := info["caid2"]
	caidVersion2 := info["caid_version2"]

	ret := make([]*modelUser.CaidInfo, 0, 2)
	if caid1 != "" && caidVersion1 != "" {
		ret = append(ret, &modelUser.CaidInfo{
			Version: caidVersion1,
			Caid:    caid1,
		})
	}
	if caid2 != "" && caidVersion2 != "" {
		ret = append(ret, &modelUser.CaidInfo{
			Version: caidVersion2,
			Caid:    caid2,
		})
	}
	return ret
}

func (s *PlutusService) getZMCrowdPackageIDs(str string) []string {
	if str == "" {
		return nil
	}
	temp := make([]int64, 0)
	if err := json.Unmarshal([]byte(str), &temp); err != nil {
		return nil
	}
	if len(temp) == 0 {
		return nil
	}
	ret := make([]string, 0, len(temp))
	for _, id := range temp {
		ret = append(ret, strconv.FormatInt(id, 10))
	}
	return ret
}

func (s *PlutusService) getCanvasVersion(zoneID int64, clientVersion string, info map[string]string) string {
	value := info["x-ad"]
	if value == "" {

		if zoneID == zone.AdZoneAppSearchPage && version.Compare(clientVersion, "6.14") {
			return "4.1"
		}
		return ""
	}

	headers := s.parseXAd(value)
	if len(headers) == 0 {
		return ""
	}

	if fields, ok := headers["canvas_version"]; ok && len(fields) > 0 {
		if val, ok := fields["v"]; ok && val != "" {
			return val
		}
	}
	return ""
}

func (s *PlutusService) parseXAd(str string) map[string]map[string]string {
	lines := strings.Split(str, ";")
	if len(lines) == 0 {
		return nil
	}
	ret := make(map[string]map[string]string, len(lines))
	for _, line := range lines {
		contents := strings.Split(line, ":")
		if len(contents) != 2 || contents[0] == "" || contents[1] == "" {
			continue
		}
		if pairs := s.parseXAdLine(contents[1]); len(pairs) > 0 {
			ret[contents[0]] = pairs
		}
	}
	if len(ret) > 0 {
		return ret
	}
	return nil
}

func (s *PlutusService) parseXAdLine(line string) map[string]string {
	kvs := strings.Split(line, ",")
	if len(kvs) == 0 {
		return nil
	}
	pairs := make(map[string]string, len(kvs))
	for _, kv := range kvs {
		pair := strings.Split(kv, "=")
		if len(pair) != 2 || pair[0] == "" || pair[1] == "" {
			continue
		}
		pairs[pair[0]] = pair[1]
	}
	return pairs
}

func (s *PlutusService) getAdCount(request *assigner_engine_thrift.Request) int {
	if count := len(request.GetAdSlotPositions()); count > 0 {
		return count
	}
	return 1
}

func (s *PlutusService) getAdStyle(str string) map[string]string {
	lines := strings.Split(str, ";")
	if len(lines) == 0 {
		return nil
	}
	ret := make(map[string]string, len(lines))
	for _, line := range lines {
		if kv := strings.Split(line, "="); len(kv) == 2 {
			ret[kv[0]] = kv[1]
		}
	}
	return ret
}

func (s *PlutusService) getZMImageRatio(info map[string]string) []string {
	v := info["zm_image_ratio"]
	if v == "" {
		return nil
	}

	temp := make([]string, 0)
	if err := json.Unmarshal([]byte(v), &temp); err != nil {
		return nil
	}

	if len(temp) == 0 {
		return nil
	}

	return temp
}

func (s *PlutusService) getPageIndex(referer string) string {
	if referer == "" {
		return ""
	}
	var query url.Values
	if refererURL, e := url.Parse(referer); e == nil && refererURL != nil {
		query, _ = url.ParseQuery(refererURL.RawQuery)
	}
	values, ok := query["page_index"]
	if !ok || len(values) == 0 {
		return ""
	}
	return values[0]
}

func (s *PlutusService) getLinkExpValue(content string) map[string]string {
	if content == "" {
		return nil
	}
	lines := strings.Split(content, ";")
	if len(lines) == 0 {
		return nil
	}
	ret := make(map[string]string, len(lines))
	for _, line := range lines {
		if kv := strings.Split(line, "="); len(kv) == 2 {
			ret[kv[0]] = kv[1]
		}
	}
	return ret
}

func (s *PlutusService) getZMAge(age *int64) int64 {
	if age == nil {
		return modelUser.AgeUnkonwn
	}
	return *age
}

func (s *PlutusService) getPreview(_ context.Context, requestZoneID int64, previewURL string) *modelContext.Preview {
	if previewURL == "" {
		return nil
	}
	preview := &modelContext.Preview{}
	if err := modelContext.NewURL(previewURL).Unmarshal(preview, modelContext.PreviewTag); err != nil {
		return nil
	}

	if preview.Expired < time.Now().Unix() {
		return nil
	}

	if requestZoneID != preview.AdZoneID {
		return nil
	}
	return preview
}

func (s *PlutusService) getCoordinate(ctx context.Context, info map[string]string) (lat, lon float64) {
	latPtr := info["coord_lat"]
	lonPtr := info["coord_lng"]
	if latPtr == "" || lonPtr == "" {
		return
	}

	lat, elt := strconv.ParseFloat(latPtr, 64)
	lon, elo := strconv.ParseFloat(lonPtr, 64)
	if elt != nil {
		log.Errorf(ctx, "process lat: %s parse fail", latPtr)
		return
	}
	if elo != nil {
		log.Errorf(ctx, "process lat: %s parse fail", lonPtr)
		return
	}

	return lat, lon
}

func (s *PlutusService) getEcpmThresholdLevel(request *assigner_engine_thrift.Request, header map[string]string) int {
	if request.GetChannelID() != 1460 {
		return plutusContext.EcpmThresholdLevelNone
	}
	hightCtrEcpmThr, ok := header["media_cpm_thr"]
	if !ok {
		return plutusContext.EcpmThresholdLevelNone
	}

	if cast.ToFloat64(hightCtrEcpmThr) > 0 {
		return plutusContext.EcpmThresholdLevelHighValue
	}
	return plutusContext.EcpmThresholdLevelNone
}
