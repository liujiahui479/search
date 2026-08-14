package msgmodel

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type PromotionContentType int64

const (
	PromotioncontenttypeAnswer  PromotionContentType = 1
	PromotioncontenttypeArticle PromotionContentType = 2
	PromotioncontenttypeZvideo  PromotionContentType = 3
	PromotioncontenttypePin     PromotionContentType = 4
)

const (
	PrefixAnswerKey  string = "answer:%d"
	PrefixArticleKey string = "post:%d"
	PrefixVideoKey   string = "zvideo:%d"
	PrefixPinKey     string = "pin:%d"
)

const (
	AnswerType   string = "answer"
	PostType     string = "post"
	QuestionType string = "question"
	ZVideoType   string = "zvideo"
	PinType      string = "pin"
)

const (
	TS6      int = 9999
	Answer2  int = 8899
	Ad8      int = 8
	Ad105    int = 105
	Search   int = 10001
	Question int = 10002

	AnswerRecommend int = 10003
	Article         int = 10004
	ZOCA                = 10005
	Video           int = 10006
	Billboard3          = 1297
	Billboard8          = 1298
	Billboard20         = 1549
	Billboard25         = 1550
	BaiduApplet         = 10007
	SearchFixed         = 10008
	BillboardHot        = 10009
	EveryoneSeeing      = 10010
	QuestionNatural     = 10011
	AdQuestion          = 30
	TopStoryPC          = 10012
	TopStoryM           = 10013
	Increase            = 10014
	PcAnswerFeed        = 1628
	PcArticleBottom     = 1629
	Follow              = 1650
)

const (
	ServinglevelTwo        int64 = 2
	ServinglevelThree      int64 = 3
	ServinglevelNoflow     int64 = 4
	ZocaServinglevelNoflow int64 = 76

	BootID             int64 = 0
	BootInfoStateClose int64 = 0
)

type PromotionSource int64

const (
	PromotionsourceLlb           PromotionSource = 1
	PromotionsourceXg            PromotionSource = 2
	PromotionsourceSelfselection PromotionSource = 3
	PromotionsourceTS            PromotionSource = 4
)

const MaxMysqlTimeStamp int64 = 2145916800

func ConvertTimeToDateString(t time.Time) string {
	ft := t.Format("2006-01-02")
	return fmt.Sprintf("%v", ft)
}

func ConvertDateStringToTS(s string) int64 {
	layout := "2006-01-02 15:04:05"
	loc, _ := time.LoadLocation("Local")
	t, _ := time.ParseInLocation(layout, s, loc)
	ts := t.Unix()

	if ts > MaxMysqlTimeStamp {
		ts = MaxMysqlTimeStamp
	}
	return ts
}

func SliceToString[T int | int64](slice []T, separator string) string {
	stringSlice := make([]string, 0, len(slice))
	for _, value := range slice {
		stringSlice = append(stringSlice, strconv.FormatInt(int64(value), 10))
	}
	return strings.Join(stringSlice, separator)
}
