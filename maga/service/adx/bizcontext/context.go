package bizcontext

import (
	"context"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
	uuid "github.com/satori/go.uuid"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/service/adx/parse"
)

func NewBizContext(ctx context.Context, request *assigner_thrift.Request, requestID string) *modelContext.Context {
	pvIDs := make([]string, 0, len(request.AdSlotPositions))
	for i := range request.GetAdSlotPositions() {
		if i == 0 {
			pvIDs = append(pvIDs, requestID)
		} else {
			pvIDs = append(pvIDs, uuid.NewV4().String())
		}
	}
	return &modelContext.Context{
		Headers:         request.GetInfo(),
		ContentMeta:     newContentMeta(ctx, request),
		Preview:         Preview(request.GetAdPreview(), int64(request.GetAdZoneID())),
		Search:          newCtxSearch(request),
		Timestamp:       time.Now(),
		PlatformType:    int64(request.GetPlatform()),
		ZoneID:          int64(request.AdZoneID),
		ClientVersion:   clientVersion(request),
		UserAgent:       request.GetUserAgent(),
		Referer:         request.GetReferer(),
		UserBrushNum:    request.GetBrushNum(),
		Prefetch:        request.GetPrefetch(),
		UserIP:          request.GetUserIP(),
		Sugar:           request.GetSuger(),
		AppZa:           request.GetAppZa(),
		Location:        request.GetLocation(),
		AdSlotPositions: request.GetAdSlotPositions(),
		PVIDs:           pvIDs,
		ChannelID:       request.GetChannelID(),
		IsDebug:         isDebug(request),
		LiveArea:        request.GetCityCode(),
		StartType:       modelContext.StartType(request.GetStartType()),
		IsBaggageFlow:   isBaggageFlow(request.GetInfo()),
		Scroll:          request.GetScroll(),
		BundleID:        request.GetBundleID(),
		MediaSourceType: request.GetMediaSourceType(),
		BundleVersion:   request.GetBundleVersion(),
		AppType:         appType(request.GetUserAgent()),
	}
}

func newCtxSearch(request *assigner_thrift.Request) *modelContext.SearchInfo {
	return &modelContext.SearchInfo{
		SearchWords:   request.GetSearchWords(),
		Query:         request.GetQuery(),
		QueryBertD64:  request.GetQueryBertD64(),
		QueryBertD128: request.GetQueryBertD128(),
		QueryProfile:  request.GetQueryProfile(),
		QueryTerm:     request.GetQueryTerm(),
		MainQueryTerm: request.GetMainQueryTerm(),
		SearchHashID:  request.GetSearchHashID(),
	}
}

func isBaggageFlow(requestHeader map[string]string) bool {
	v, ok := requestHeader["baggage-flow-tag"]
	if ok {
		return v == "1"
	}
	v, ok = requestHeader["Baggage-Flow-Tag"]
	if ok {
		return v == "1"
	}
	return false

}

func newContentMeta(ctx context.Context, request *assigner_thrift.Request) *modelContext.ContentMeta {
	cm := &modelContext.ContentMeta{
		QuestionID:       request.GetQuestionID(),
		QuestionTopics:   request.GetQuestionTopicIds(),
		AnswerID:         request.GetAnswerID(),
		AnswerToken:      request.GetAnswerToken(),
		ArticleID:        request.GetArticleID(),
		TopicToken:       request.TopicToken,
		TopicID:          request.GetTopicID(),
		RoundTableToken:  request.GetRoundtableToken(),
		NextContentTitle: request.GetNextContentTitle(),
		ContentLen:       request.GetContentLen(),
	}
	if request.GetQuestionToken() == "" {
		return cm
	}
	questionToken, err := strconv.ParseInt(request.GetQuestionToken(), 10, 64)
	if err != nil {
		log.Errorf(ctx, "questionToken: %v, err: %v", questionToken, err)
	}
	cm.QuestionToken = questionToken
	return cm
}

func clientVersion(request *assigner_thrift.Request) string {
	if request.GetVersion() != "" {
		return request.GetVersion()
	}
	return parse.ClientVersionFromUserAgent(request.GetUserAgent())
}

func isDebug(request *assigner_thrift.Request) bool {
	if len(request.GetInfo()) == 0 {
		return request.GetIsDebug()
	}
	trafficSource := request.GetInfo()["X-Traffic-Source"]
	if trafficSource == "" {
		return request.GetIsDebug()
	}
	if strings.ToLower(trafficSource) == "office" {
		return true
	}
	return request.GetIsDebug()
}

func Preview(previewStr string, zoneID int64) *modelContext.Preview {
	if previewStr == "" {
		return nil
	}
	p := &modelContext.Preview{}
	if err := modelContext.NewURL(previewStr).Unmarshal(p, ""); err != nil {
		return nil
	}
	if p.AdZoneID != zoneID {
		return nil
	}
	return p
}

func appType(userAgent string) int {
	lowerUA := strings.ToLower(userAgent)
	if strings.Contains(lowerUA, "zhihulite") || strings.Contains(lowerUA, "com.zhihu.ios.lite") || strings.Contains(lowerUA, "com.zhihu.android.lite") {
		return modelContext.APPTypeLite
	}
	return modelContext.APPTypeZhiHu
}
