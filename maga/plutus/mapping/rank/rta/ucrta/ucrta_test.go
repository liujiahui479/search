package ucrta

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

func md5Hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

func makeTokenItem() *plutusContext.TokenItem {
	return &plutusContext.TokenItem{
		Info: &rtadb.RTAInfo{Token: UCRtaToken, BidURL: "https://rta.uc.cn/rta/open"},
		UserCampaigns: map[int64]map[int64]*plutusContext.BidStrategy{
			100: {1001: nil, 1002: nil},
			200: {2001: nil},
		},
	}
}

func TestSign_Basic(t *testing.T) {
	secret := "mysecret"
	params := map[string]string{
		"oaid_md5":  "121",
		"timestamp": "1721118043",
	}

	keys := []string{"oaid_md5", "timestamp"}
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteString(secret)
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString(params[k])
	}
	sb.WriteString(secret)
	want := strings.ToLower(md5Hex(sb.String()))

	got := sign(params, secret)
	if got != want {
		t.Errorf("sign() = %v, want %v", got, want)
	}
	if len(got) != 32 {
		t.Errorf("sign() length = %d, want 32", len(got))
	}
}

func TestSign_SortedByASCII(t *testing.T) {

	params := map[string]string{
		"timestamp": "1000",
		"caid":      "abcdef",
	}
	secret := "sec"
	want := strings.ToLower(md5Hex(secret + "caid" + "abcdef" + "timestamp" + "1000" + secret))
	got := sign(params, secret)
	if got != want {
		t.Errorf("sign() = %v, want %v (caid should come before timestamp)", got, want)
	}
}

func TestSign_EmptySecret(t *testing.T) {
	params := map[string]string{"oaid_md5": "abc", "timestamp": "123"}
	got := sign(params, "")
	if len(got) != 32 {
		t.Errorf("sign() with empty secret length = %d, want 32", len(got))
	}
}

func TestBuildRequestURL(t *testing.T) {
	url := buildRequestURL("https://rta.uc.cn/rta/open", "mychannel", "oaid_md5", "deviceid123", "secret", 1721118043)

	if !strings.HasPrefix(url, "https://rta.uc.cn/rta/open/mychannel?") {
		t.Errorf("URL prefix wrong: %s", url)
	}
	if !strings.Contains(url, "oaid_md5=deviceid123") {
		t.Errorf("URL missing device param: %s", url)
	}
	if !strings.Contains(url, "timestamp=1721118043") {
		t.Errorf("URL missing timestamp: %s", url)
	}
	if !strings.Contains(url, "sign=") {
		t.Errorf("URL missing sign: %s", url)
	}
}

func TestDeviceIDParam_Android_OAIDMd5(t *testing.T) {
	deviceInfo := &modelUser.DeviceInfo{OAIDMd5: "precomputed-oaid-md5"}
	name, value := deviceIDParam(modelContext.PlatformTypeAndroid, 0, "", deviceInfo)
	if name != "oaid_md5" {
		t.Errorf("paramName = %v, want oaid_md5", name)
	}
	if value != "precomputed-oaid-md5" {
		t.Errorf("paramValue = %v, want precomputed-oaid-md5", value)
	}
}

func TestDeviceIDParam_Android_OAIDRaw(t *testing.T) {
	oaid := "raw-oaid-value"
	deviceInfo := &modelUser.DeviceInfo{OAID: oaid}
	name, value := deviceIDParam(modelContext.PlatformTypeAndroid, 0, "", deviceInfo)
	if name != "oaid_md5" {
		t.Errorf("paramName = %v, want oaid_md5", name)
	}
	want := strings.ToLower(md5Hex(oaid))
	if value != want {
		t.Errorf("paramValue = %v, want %v", value, want)
	}
}

func TestDeviceIDParam_Android_DeviceIDType(t *testing.T) {
	deviceID := "oaid-from-context"
	name, value := deviceIDParam(modelContext.PlatformTypeAndroid, plutusModel.DeviceIDTypeOAID, deviceID, nil)
	if name != "oaid_md5" {
		t.Errorf("paramName = %v, want oaid_md5", name)
	}
	want := strings.ToLower(md5Hex(deviceID))
	if value != want {
		t.Errorf("paramValue = %v, want %v", value, want)
	}
}

func TestDeviceIDParam_Android_NoDevice(t *testing.T) {
	name, value := deviceIDParam(modelContext.PlatformTypeAndroid, 0, "", nil)
	if name != "" || value != "" {
		t.Errorf("expected empty, got name=%v value=%v", name, value)
	}
}

func TestDeviceIDParam_iOS_CAID(t *testing.T) {
	deviceInfo := &modelUser.DeviceInfo{
		CAIDs: []*modelUser.CaidInfo{{Caid: "caid-value-123", Version: "20230330"}},
	}
	name, value := deviceIDParam(modelContext.PlatformTypeIOS, 0, "", deviceInfo)
	if name != "caid" {
		t.Errorf("paramName = %v, want caid", name)
	}
	if value != "caid-value-123" {
		t.Errorf("paramValue = %v, want caid-value-123", value)
	}
}

func TestDeviceIDParam_iOS_IDFAMd5Precomputed(t *testing.T) {
	deviceInfo := &modelUser.DeviceInfo{IDFAMd5: "precomputed-idfa-md5"}
	name, value := deviceIDParam(modelContext.PlatformTypeIOS, 0, "", deviceInfo)
	if name != "idfa_md5" {
		t.Errorf("paramName = %v, want idfa_md5", name)
	}
	if value != "precomputed-idfa-md5" {
		t.Errorf("paramValue = %v, want precomputed-idfa-md5", value)
	}
}

func TestDeviceIDParam_iOS_IDFARaw(t *testing.T) {
	idfa := "ABCD-1234"
	deviceInfo := &modelUser.DeviceInfo{IDFA: idfa}
	name, value := deviceIDParam(modelContext.PlatformTypeIOS, 0, "", deviceInfo)
	if name != "idfa_md5" {
		t.Errorf("paramName = %v, want idfa_md5", name)
	}
	want := strings.ToLower(md5Hex(strings.ToUpper(idfa)))
	if value != want {
		t.Errorf("paramValue = %v, want %v", value, want)
	}
}

func TestDeviceIDParam_iOS_CAIDPreferredOverIDFA(t *testing.T) {
	deviceInfo := &modelUser.DeviceInfo{
		CAIDs: []*modelUser.CaidInfo{{Caid: "my-caid"}},
		IDFA:  "some-idfa",
	}
	name, _ := deviceIDParam(modelContext.PlatformTypeIOS, 0, "", deviceInfo)
	if name != "caid" {
		t.Errorf("iOS should prefer caid over idfa, got %v", name)
	}
}

func TestDeviceIDParam_Harmony_OAIDMd5(t *testing.T) {
	deviceInfo := &modelUser.DeviceInfo{OAIDMd5: "harmony-oaid-md5"}
	name, value := deviceIDParam(modelContext.PlatformHarmonyApp, 0, "", deviceInfo)
	if name != "oaid_md5" {
		t.Errorf("paramName = %v, want oaid_md5", name)
	}
	if value != "harmony-oaid-md5" {
		t.Errorf("paramValue = %v, want harmony-oaid-md5", value)
	}
}

func TestDeviceIDParam_UnknownPlatform(t *testing.T) {
	name, value := deviceIDParam(99, 0, "", nil)
	if name != "" || value != "" {
		t.Errorf("unknown platform should return empty, got name=%v value=%v", name, value)
	}
}

func TestConstructBidCampaigns_EmptyTasks(t *testing.T) {
	tokenItem := makeTokenItem()
	result := constructBidCampaigns(nil, []string{}, tokenItem)
	if result != nil {
		t.Errorf("empty tasks: expected nil BidCampaigns, got %v", result)
	}
}

func TestConstructBidCampaigns_NilTasks(t *testing.T) {
	tokenItem := makeTokenItem()
	result := constructBidCampaigns(nil, nil, tokenItem)
	if result != nil {
		t.Errorf("nil tasks: expected nil BidCampaigns, got %v", result)
	}
}

func TestConstructBidCampaigns_NilCfg_Fallback(t *testing.T) {
	tokenItem := makeTokenItem()
	result := constructBidCampaigns(nil, []string{TaskBroadReach}, tokenItem)
	if len(result) != len(tokenItem.UserCampaigns) {
		t.Errorf("nil cfg: expected all %d advertisers, got %d", len(tokenItem.UserCampaigns), len(result))
	}
}

func TestConstructBidCampaigns_EmptyCfgMapping_Fallback(t *testing.T) {
	tokenItem := makeTokenItem()
	cfg := &UCRtaConfig{Channel: "c", Secret: "s"}
	result := constructBidCampaigns(cfg, []string{TaskBroadReach}, tokenItem)
	if len(result) != len(tokenItem.UserCampaigns) {
		t.Errorf("empty mapping: expected all %d advertisers, got %d", len(tokenItem.UserCampaigns), len(result))
	}
}

func TestConstructBidCampaigns_PartialHit(t *testing.T) {
	tokenItem := makeTokenItem()
	cfg := &UCRtaConfig{
		AdvertiserTaskIDs: map[string][]string{
			"100": {TaskBroadReach},
			"200": {TaskTargetedReactivation},
		},
	}
	result := constructBidCampaigns(cfg, []string{TaskBroadReach}, tokenItem)
	if len(result) != 1 {
		t.Errorf("expected 1 advertiser (100), got %d: %v", len(result), result)
	}
	if _, ok := result[100]; !ok {
		t.Errorf("expected advertiser 100 in result")
	}
}

func TestConstructBidCampaigns_AllHit(t *testing.T) {
	tokenItem := makeTokenItem()
	cfg := &UCRtaConfig{
		AdvertiserTaskIDs: map[string][]string{
			"100": {TaskBroadReach},
			"200": {TaskTargetedReactivation},
		},
	}
	result := constructBidCampaigns(cfg, []string{TaskBroadReach, TaskTargetedReactivation}, tokenItem)
	if len(result) != 2 {
		t.Errorf("expected 2 advertisers, got %d", len(result))
	}
}

func TestConstructBidCampaigns_NoHit(t *testing.T) {
	tokenItem := makeTokenItem()
	cfg := &UCRtaConfig{
		AdvertiserTaskIDs: map[string][]string{
			"100": {TaskBroadReach},
			"200": {TaskTargetedReactivation},
		},
	}
	result := constructBidCampaigns(cfg, []string{"ty_zhihu_other_9999"}, tokenItem)
	if result != nil {
		t.Errorf("expected nil when no advertiser hits, got %v", result)
	}
}

func TestUnknownTasks_AllKnown(t *testing.T) {
	tasks := []string{TaskBroadReach, TaskTargetedReactivation}
	got := unknownTasks(tasks)
	if len(got) != 0 {
		t.Errorf("expected no unknown tasks, got %v", got)
	}
}

func TestUnknownTasks_HasUnknown(t *testing.T) {
	tasks := []string{TaskBroadReach, "ty_zhihu_unknown_9999"}
	got := unknownTasks(tasks)
	if len(got) != 1 || got[0] != "ty_zhihu_unknown_9999" {
		t.Errorf("expected [ty_zhihu_unknown_9999], got %v", got)
	}
}

func TestUnknownTasks_Empty(t *testing.T) {
	got := unknownTasks(nil)
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

func TestInternalCode(t *testing.T) {
	tests := []struct {
		resp *UCRtaResponse
		want int64
	}{
		{&UCRtaResponse{Code: 0, Tasks: []string{"task1"}}, plutusContext.ResponseCodeAll},
		{&UCRtaResponse{Code: 0, Tasks: []string{}}, plutusContext.ResponseCodeNone},
		{&UCRtaResponse{Code: 1, Tasks: []string{"task1"}}, plutusContext.ResponseCodeOtherError},
		{&UCRtaResponse{Code: 5}, plutusContext.ResponseCodeOtherError},
	}
	for _, tc := range tests {
		got := internalCode(tc.resp)
		if got != tc.want {
			t.Errorf("internalCode(%+v) = %v, want %v", tc.resp, got, tc.want)
		}
	}
}

func TestToResult_WithTasks(t *testing.T) {
	u := &UCRta{}
	tokenItem := makeTokenItem()
	resp := &UCRtaResponse{Code: 0, Tasks: []string{"task-launch"}}

	result := u.toResult(nil, resp, tokenItem, plutusContext.ResponseCodeAll)
	if result.Code != plutusContext.ResponseCodeAll {
		t.Errorf("Code = %v, want ResponseCodeAll", result.Code)
	}
	if len(result.BidCampaigns) == 0 {
		t.Errorf("BidCampaigns should be non-empty when tasks is non-empty")
	}
}

func TestToResult_EmptyTasks(t *testing.T) {
	u := &UCRta{}
	tokenItem := makeTokenItem()
	resp := &UCRtaResponse{Code: 0, Tasks: []string{}}

	result := u.toResult(nil, resp, tokenItem, plutusContext.ResponseCodeNone)
	if result.Code != plutusContext.ResponseCodeNone {
		t.Errorf("Code = %v, want ResponseCodeNone", result.Code)
	}
	if result.BidCampaigns != nil {
		t.Errorf("BidCampaigns should be nil when tasks is empty")
	}
}

func TestToResult_TasksHitButNoAdvertiserMatch(t *testing.T) {
	cfg := &UCRtaConfig{
		AdvertiserTaskIDs: map[string][]string{
			"100": {"ty_zhihu_other_9999"},
			"200": {"ty_zhihu_other_9999"},
		},
	}
	u := &UCRta{config: cfg}
	tokenItem := makeTokenItem()
	resp := &UCRtaResponse{Code: 0, Tasks: []string{TaskBroadReach}}

	result := u.toResult(cfg, resp, tokenItem, plutusContext.ResponseCodeAll)
	if result.Code != plutusContext.ResponseCodeNone {
		t.Errorf("Code = %v, want ResponseCodeNone when tasks hit but no advertiser matches", result.Code)
	}
	if result.BidCampaigns != nil {
		t.Errorf("BidCampaigns should be nil")
	}
}

func TestToResult_NilResp(t *testing.T) {
	u := &UCRta{}
	tokenItem := makeTokenItem()

	result := u.toResult(nil, nil, tokenItem, plutusContext.ResponseCodeOtherError)
	if result.Code != plutusContext.ResponseCodeOtherError {
		t.Errorf("Code = %v, want ResponseCodeOtherError", result.Code)
	}
	if result.BidCampaigns != nil {
		t.Errorf("BidCampaigns should be nil on error")
	}
}

func TestUCRta_MockHTTPServer(t *testing.T) {
	tests := []struct {
		name       string
		respBody   string
		wantCode   int64
		wantBidLen int
	}{
		{
			name:       "tasks_both_known",
			respBody:   `{"code":0,"requestId":"req-1","msg":"","tasks":["ty_zhihu_pl_1479","ty_zhihu_dx_1480"]}`,
			wantCode:   plutusContext.ResponseCodeAll,
			wantBidLen: 2,
		},
		{
			name:       "tasks_broad_reach_only",
			respBody:   `{"code":0,"requestId":"req-4","msg":"","tasks":["ty_zhihu_pl_1479"]}`,
			wantCode:   plutusContext.ResponseCodeAll,
			wantBidLen: 2,
		},
		{
			name:       "tasks_empty",
			respBody:   `{"code":0,"requestId":"req-2","msg":"","tasks":[]}`,
			wantCode:   plutusContext.ResponseCodeNone,
			wantBidLen: 0,
		},
		{
			name:       "error_code_sign",
			respBody:   `{"code":5,"requestId":"req-3","msg":"sign error","tasks":[]}`,
			wantCode:   plutusContext.ResponseCodeOtherError,
			wantBidLen: 0,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tc.respBody))
			}))
			defer srv.Close()

			client := httpclient.NewClient(http.DefaultClient, 5*time.Second)
			u := &UCRta{
				httpClient: client,
				config:     &UCRtaConfig{Channel: "test-channel", Secret: "test-secret"},
			}
			tokenItem := makeTokenItem()

			resp, code := u.get(context.Background(), srv.URL+"?oaid_md5=abc&timestamp=123&sign=sig")
			result := u.toResult(u.config, resp, tokenItem, code)

			if result.Code != tc.wantCode {
				t.Errorf("Code = %v, want %v", result.Code, tc.wantCode)
			}
			if len(result.BidCampaigns) != tc.wantBidLen {
				t.Errorf("BidCampaigns len = %v, want %v", len(result.BidCampaigns), tc.wantBidLen)
			}
		})
	}
}

func TestUCRta_SendRealRequest(t *testing.T) {
	if os.Getenv("UC_RTA_INTEGRATION") != "1" {
		t.Skip("集成测试默认跳过，设置 UC_RTA_INTEGRATION=1 启用")
	}

	const (
		bidBaseURL = "https://rta.uc.cn/rta/open"
		channel    = "zhihu_dsp"
		secret     = "3590b59eb29a2385"
	)

	cases := []struct {
		name        string
		deviceType  string
		deviceValue string
	}{
		{
			name:        "android-oaid-md5",
			deviceType:  "oaid_md5",
			deviceValue: strings.ToLower(md5Hex("test-oaid-value")),
		},
		{
			name:        "ios-caid",
			deviceType:  "caid",
			deviceValue: "test-caid-value",
		},
	}

	client := httpclient.NewClient(http.DefaultClient, 10*time.Second)

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			timestamp := time.Now().Unix()
			params := map[string]string{
				tc.deviceType: tc.deviceValue,
				"timestamp":   fmt.Sprintf("%d", timestamp),
			}
			sig := sign(params, secret)
			reqURL := fmt.Sprintf("%s/%s?%s=%s&timestamp=%d&sign=%s",
				bidBaseURL, channel, tc.deviceType, tc.deviceValue, timestamp, sig)

			fmt.Printf("\n[%s] REQUEST URL: %s\n", tc.name, reqURL)

			resBytes, err := client.Get(context.Background(), reqURL, nil)
			if err != nil {
				t.Fatalf("[%s] http get fail: %v", tc.name, err)
			}

			resp := &UCRtaResponse{}
			if err = json.Unmarshal(resBytes, resp); err != nil {
				t.Fatalf("[%s] json unmarshal fail: %v, body=%s", tc.name, err, string(resBytes))
			}
			fmt.Printf("[%s] RESPONSE: code=%d requestId=%s tasks=%v\n", tc.name, resp.Code, resp.RequestID, resp.Tasks)

			code := internalCode(resp)
			codeDesc := map[int64]string{
				plutusContext.ResponseCodeNone:       "NONE(不投放)",
				plutusContext.ResponseCodeAll:        "ALL(全投)",
				plutusContext.ResponseCodeOtherError: "ERROR",
			}
			fmt.Printf("[%s] internalCode=%s\n", tc.name, codeDesc[code])
		})
	}
}
