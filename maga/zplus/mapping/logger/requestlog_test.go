package logger

import (
	"fmt"
	"os"
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/turbo/reflect_log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type BizContext struct {
	XSuger               XSugerInfo        `json:"XSuger"`
	XAppZa               XAppZaInfo        `json:"XAppZa"`
	RequestHeader        map[string]string `json:"RequestHeader"`
	XExternalSource      string            `json:"external_source"`
	UserAgent            string            `json:"ua"`
	RequestID            string            `json:"request_id"`
	RequestQuestionID    string            `json:"question_id"`
	RequestAnswerID      string            `json:"answer_id"`
	TopicIDs             []string          `json:"topic_list"`
	Timestamp            time.Time         `json:"time_stamp"`
	QueryInfo            QueryInfo         `json:"QueryInfo"`
	RequestStartIndex    int               `json:"start_index"`
	ZoneID               string            `json:"ad_zone_id"`
	ContentsStr          string            `json:"currency"`
	SearchWordBayesL1Str string            `json:"search_word_bayes_l1"`
	UUID                 string            `json:"uuid"`
	ActionType           string            `json:"action_type"`
	RequestType          string            `json:"request_type"`
}

type XSugerInfo struct {
	IDFA      string `json:"idfa"`
	IMEI      string `json:"imei"`
	OAID      string `json:"oaid"`
	AndroidID string `json:"android_id"`
	MAC       string `json:"mac"`
	IDFV      string `json:"idfv"`
	IdfaSrc   string `json:"idfa_source"`
}

type XAppZaInfo struct {
	DeviceType   string `json:"device_type"`
	OS           string `json:"os"`
	Release      string `json:"os_release"`
	Brand        string `json:"manufacturer"`
	Model        string `json:"device_model"`
	OperatorType string `json:"operator_type"`
	VersionCode  string `json:"client_code"`
}

type QueryInfo struct {
	Query string `json:"search_word"`
}

func initCtx() *BizContext {
	bizContext := BizContext{
		XSuger: XSugerInfo{
			IDFA:      "example_idfa",
			IMEI:      "example_imei",
			OAID:      "example_oaid",
			AndroidID: "example_android_id",
			MAC:       "example_mac",
			IDFV:      "example_idfv",
			IdfaSrc:   "example_idfa_source",
		},
		XAppZa: XAppZaInfo{
			DeviceType:   "example_device_type",
			OS:           "example_os",
			Release:      "example_os_release",
			Brand:        "example_brand",
			Model:        "example_model",
			OperatorType: "example_operator_type",
			VersionCode:  "example_version_code",
		},
		RequestHeader: map[string]string{
			"x-network-type":  "example_network_type",
			"x-app-version":   "example_client_version",
			"referer":         "example_refer",
			"x-za-request-id": "example_za_request_id",
			"search_source":   "example_internal_source",
		},
		XExternalSource:   "example_external_source",
		UserAgent:         "example_user_agent",
		RequestID:         "example_request_id",
		RequestQuestionID: "example_question_id",
		RequestAnswerID:   "example_answer_id",
		TopicIDs:          []string{"example_topic_1", "example_topic_2"},
		Timestamp:         time.Now(),
		QueryInfo: QueryInfo{
			Query: "example_search_word",
		},
		RequestStartIndex:    0,
		ZoneID:               "example_zone_id",
		ContentsStr:          "example_currency",
		SearchWordBayesL1Str: "example_search_word_bayes_l1",
		UUID:                 "example_uuid",
		ActionType:           "example_action_type",
	}
	return &bizContext

}

func TestNewRequestLogLogic(t *testing.T) {
	ctx := initCtx()

	userCache := reflect_log.NewReflectCache(ctx)

	bizContextStr, _ := os.ReadFile("config.json")
	var bizContextConfig map[string]string

	err := json.Unmarshal(bizContextStr, &bizContextConfig)
	if err != nil {
		return
	}

	logMsg := make(map[string]string)
	userCache.BuildString(bizContextConfig, logMsg)

	fmt.Println("Log Message:", logMsg)
}
