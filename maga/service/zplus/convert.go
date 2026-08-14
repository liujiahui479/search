package zplus

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"

	api "git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"

	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

func ParseZone(zone api.Zone) int64 {
	switch zone {
	case api.Zone_TS6:
		return modelZone.AdZoneTopstory
	case api.Zone_ANSWER2:
		return modelZone.AdZoneAnswer
	case api.Zone_TS4:
		return modelZone.AdZoneAd8
	case api.Zone_ANSWERBOTTOM:
		return modelZone.AdZoneAd105
	case api.Zone_SEARCH:
		return modelZone.AdZoneSearch
	case api.Zone_QUESTION:
		return modelZone.AdZoneQuestion
	case api.Zone_RELATEDRECOMMEND:
		return modelZone.AdZoneRelatedRecommend
	case api.Zone_ZOCA:
		return modelZone.AdZoneZoca
	case api.Zone_ARTICLE:
		return modelZone.AdZoneArticle
	case api.Zone_BRAND:
		return modelZone.AdZoneBrand
	case api.Zone_Video:
		return modelZone.AdZoneVideo
	case api.Zone_BILLBOARD3:
		return modelZone.AdZoneBillboard3
	case api.Zone_BILLBOARD8:
		return modelZone.AdZoneBillboard8
	case api.Zone_BILLBOARD20:
		return modelZone.AdZoneBillboard20
	case api.Zone_BILLBOARD25:
		return modelZone.AdZoneBillboard25
	case api.Zone_SEARCHFIXED:
		return modelZone.AdZoneSearchZoneF
	case api.Zone_BILLBOARDHOT:
		return modelZone.AdZoneBillboardHot
	case api.Zone_BILLBOARDEVERYONESEEING:
		return modelZone.AdZoneBillboardEveryoneSeeing
	case api.Zone_ADQUESTION:
		return modelZone.AdZoneAd30
	case api.Zone_TSPC:
		return modelZone.AdZoneTopStoryPC
	case api.Zone_TSM:
		return modelZone.AdZoneTopStoryM
	case api.Zone_FOLLOW:
		return modelZone.AdZoneAppFollowFeed
	}
	return 0
}

func ParseQuery(value string, separator string) (values url.Values) {
	values = url.Values{}
	for _, kv := range strings.Split(value, separator) {
		if temp := strings.SplitN(kv, "=", 2); len(temp) == 2 {
			values.Set(strings.ToUpper(temp[0]), temp[1])
		}
	}
	return
}

func ParseXSuger(s string) *zplusContext.XSuger {
	if s == "" {
		return &zplusContext.XSuger{}
	}

	info, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(info) == 0 {
		return &zplusContext.XSuger{}
	}

	values := ParseQuery(string(info), ";")
	if values == nil {
		return &zplusContext.XSuger{}
	}

	xSuger := &zplusContext.XSuger{
		IMEI:       values.Get("IMEI"),
		OAID:       values.Get("OAID"),
		OAIDH:      values.Get("OAID_H"),
		IDFA:       values.Get("IDFA"),
		AAID:       values.Get("AAID"),
		AndroidID:  values.Get("ANDROID_ID"),
		LngLat:     values.Get("COORD_LNG") + "," + values.Get("COORD_LAT"),
		LngLatTime: values.Get("COORD_TIMESTAMP"),
		IdfaSrc:    values.Get("IDFA_SRC"),
		CAID:       values.Get("CAID"),
		IPV4:       values.Get("X-AD-IPV4"),
	}
	return xSuger
}

func ParseXAppZa(s string) *zplusContext.XAppZa {
	emptyAppZa := &zplusContext.XAppZa{}
	if len(s) == 0 {
		return emptyAppZa
	}
	vals, err := url.ParseQuery(s)
	if err != nil {
		return emptyAppZa
	}
	appZa := &zplusContext.XAppZa{}
	for k, v := range vals {
		switch k {
		case "OS":
			appZa.OS = v[0]
		case "Release":
			appZa.Release = v[0]
		case "Model":
			appZa.Model = v[0]
		case "VersionName":
			appZa.VersionName = v[0]
		case "VersionCode":
			appZa.VersionCode = v[0]
		case "Width":
			appZa.Width = v[0]
		case "Height":
			appZa.Height = v[0]
		case "Brand":
			appZa.Brand = v[0]
		case "DeviceType":
			appZa.DeviceType = v[0]
		case "Installer":
			appZa.Installer = v[0]
		case "OperatorType":
			appZa.OperatorType = v[0]
		case "Product":
			appZa.Product = v[0]
		}
	}
	return appZa
}

func ArrayInt64ToString(a []int64, sep string) string {
	result := make([]string, 0, len(a))
	for _, i := range a {
		result = append(result, strconv.FormatInt(i, 10))
	}
	return strings.Join(result, sep)
}

func convertContentType(contentType api.PromotionContentType) content.DocType_Type {
	var resType content.DocType_Type
	switch contentType {
	case api.PromotionContentType_UnKnownPromotionContentType:
		resType = content.DocType_Unknown
	case api.PromotionContentType_AnswerPromotionContentType:
		resType = content.DocType_Answer
	case api.PromotionContentType_PostPromotionContentType:
		resType = content.DocType_Article
	case api.PromotionContentType_QuestionPromotionContentType:
		resType = content.DocType_Question
	case api.PromotionContentType_ZVideoPromotionContentType:
		resType = content.DocType_Video
	case api.PromotionContentType_PinPromotionContentType:
		resType = content.DocType_Pin
	}
	return resType
}

const (
	BrandZoneID                   = "8998"
	TopstoryZoneID                = "9999"
	AnswerZoneID                  = "8899"
	Ad8ZoneID                     = "8"
	Ad30ZoneID                    = "30"
	Ad105ZoneID                   = "105"
	SearchZoneID                  = "10001"
	QuestionZoneID                = "10002"
	RelatedRecommendZoneID        = "10003"
	ArticleZoneID                 = "10004"
	ZocaZoneID                    = "10005"
	VideoZoneID                   = "10006"
	Billboard3ZoneID              = "1297"
	Billboard8ZoneID              = "1298"
	Billboard20ZoneID             = "1549"
	Billboard25ZoneID             = "1550"
	SearchZoneFixedID             = "10008"
	BillboardHotZoneID            = "10009"
	BillboardEveryoneSeeingZoneID = "10010"
	TopStoryPCZoneID              = "10012"
	TopStoryMZoneID               = "10013"
)

func zoneToString(zone api.Zone) string {
	switch zone {
	case api.Zone_TS6:
		return TopstoryZoneID
	case api.Zone_ANSWER2:
		return AnswerZoneID
	case api.Zone_TS4:
		return Ad8ZoneID
	case api.Zone_ANSWERBOTTOM:
		return Ad105ZoneID
	case api.Zone_SEARCH:
		return SearchZoneID
	case api.Zone_QUESTION:
		return QuestionZoneID
	case api.Zone_RELATEDRECOMMEND:
		return RelatedRecommendZoneID
	case api.Zone_ZOCA:
		return ZocaZoneID
	case api.Zone_ARTICLE:
		return ArticleZoneID
	case api.Zone_BRAND:
		return BrandZoneID
	case api.Zone_Video:
		return VideoZoneID
	case api.Zone_BILLBOARD3:
		return Billboard3ZoneID
	case api.Zone_BILLBOARD8:
		return Billboard8ZoneID
	case api.Zone_BILLBOARD20:
		return Billboard20ZoneID
	case api.Zone_BILLBOARD25:
		return Billboard25ZoneID
	case api.Zone_SEARCHFIXED:
		return SearchZoneFixedID
	case api.Zone_BILLBOARDHOT:
		return BillboardHotZoneID
	case api.Zone_BILLBOARDEVERYONESEEING:
		return BillboardEveryoneSeeingZoneID
	case api.Zone_ADQUESTION:
		return Ad30ZoneID
	case api.Zone_TSPC:
		return TopStoryPCZoneID
	case api.Zone_TSM:
		return TopStoryMZoneID
	}

	return zone.String()
}
