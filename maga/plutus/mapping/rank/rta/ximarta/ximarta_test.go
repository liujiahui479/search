package ximarta

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	xima_proto "git.in.zhihu.com/ad-engine/tower/maga/gen-go/xima"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

func md5Hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

func newUserWithDevice(info *modelUser.DeviceInfo) *model.FrameUser {
	u := model.NewFrameUserData()
	u.SetBizUser(&modelUser.User{DeviceInfo: info})
	return u
}

func TestSign(t *testing.T) {
	id := "test-pvid-123"
	requestTime := int64(1700000000000)
	channel := "zhihu"
	secretKey := "mysecret"

	raw := fmt.Sprintf("%s%d%s%s", id, requestTime, channel, secretKey)
	want := md5Hex(raw)
	got := sign(id, requestTime, channel, secretKey)
	if got != want {
		t.Errorf("sign() = %v, want %v", got, want)
	}
}

func TestConstructOsType(t *testing.T) {
	tests := []struct {
		platformType int64
		want         xima_proto.OsType
	}{
		{modelContext.PlatformTypeIOS, xima_proto.OsType_IOS},
		{modelContext.PlatformTypeAndroid, xima_proto.OsType_ANDROID},
		{0, xima_proto.OsType_UNKNOWN_OS},
		{99, xima_proto.OsType_UNKNOWN_OS},
	}
	for _, tc := range tests {
		got := constructOsType(tc.platformType)
		if got != tc.want {
			t.Errorf("constructOsType(%d) = %v, want %v", tc.platformType, got, tc.want)
		}
	}
}

func TestConstructDeviceFields_AllFields(t *testing.T) {
	imei := "123456789012345"
	oaid := "oaid-value-xyz"
	idfa := "ABCD-EF12-3456-DEAD-BEEF"

	user := newUserWithDevice(&modelUser.DeviceInfo{
		IMEI: imei,
		OAID: oaid,
		IDFA: idfa,
		CAIDs: []*modelUser.CaidInfo{
			{Caid: "caid-current", Version: "1"},
			{Caid: "caid-last", Version: "2"},
		},
		Brand: "Apple",
	})

	req := &xima_proto.Req{}
	constructDeviceFields(user, req)

	if want := md5Hex(strings.ToLower(imei)); req.ImeiMd5 != want {
		t.Errorf("ImeiMd5 = %v, want %v", req.ImeiMd5, want)
	}
	if want := md5Hex(oaid); req.OaidMd5 != want {
		t.Errorf("OaidMd5 = %v, want %v", req.OaidMd5, want)
	}
	if want := md5Hex(strings.ToUpper(idfa)); req.IdfaMd5 != want {
		t.Errorf("IdfaMd5 = %v, want %v", req.IdfaMd5, want)
	}
	if req.CurrentCaid != "caid-current" {
		t.Errorf("CurrentCaid = %v, want caid-current", req.CurrentCaid)
	}
	if req.LastCaid != "caid-last" {
		t.Errorf("LastCaid = %v, want caid-last", req.LastCaid)
	}
	if req.Brand != "Apple" {
		t.Errorf("Brand = %v, want Apple", req.Brand)
	}
}

func TestConstructDeviceFields_PreferPrecomputedMd5(t *testing.T) {
	user := newUserWithDevice(&modelUser.DeviceInfo{
		IMEI:    "should-not-be-used",
		IMEIMd5: "precomputed-imei-md5",
		OAID:    "should-not-be-used",
		OAIDMd5: "precomputed-oaid-md5",
		IDFA:    "should-not-be-used",
		IDFAMd5: "precomputed-idfa-md5",
	})

	req := &xima_proto.Req{}
	constructDeviceFields(user, req)

	if req.ImeiMd5 != "precomputed-imei-md5" {
		t.Errorf("ImeiMd5 = %v, want precomputed-imei-md5", req.ImeiMd5)
	}
	if req.OaidMd5 != "precomputed-oaid-md5" {
		t.Errorf("OaidMd5 = %v, want precomputed-oaid-md5", req.OaidMd5)
	}
	if req.IdfaMd5 != "precomputed-idfa-md5" {
		t.Errorf("IdfaMd5 = %v, want precomputed-idfa-md5", req.IdfaMd5)
	}
}

func TestConstructDeviceFields_NilUser(t *testing.T) {
	req := &xima_proto.Req{}
	constructDeviceFields(nil, req)

	if req.ImeiMd5 != "" || req.OaidMd5 != "" || req.IdfaMd5 != "" {
		t.Errorf("expected all empty device fields with nil user")
	}
}

func makeTokenItem() *plutusContext.TokenItem {
	return &plutusContext.TokenItem{
		Info: &rtadb.RTAInfo{Token: "test-token", BidURL: "https://example.com/rta"},
		UserCampaigns: map[int64]map[int64]*plutusContext.BidStrategy{
			100: {1001: nil, 1002: nil},
			200: {2001: nil},
		},
	}
}

func makeCfg() *XimaRtaConfig {
	return &XimaRtaConfig{
		Channel:   "zhihu",
		SecretKey: "secret",
		AdvertiserRtaIDs: map[string][]string{
			"100": {"rta-a", "rta-b"},
			"200": {"rta-c"},
		},
	}
}

func TestConstructBidCampaigns_ALL(t *testing.T) {
	tokenItem := makeTokenItem()
	resp := &xima_proto.Resp{
		ResultType: xima_proto.Resp_ALL,
		Result: []*xima_proto.RtaResult{
			{RtaId: "rta-a", UserWeightFactor: 2.0},
		},
	}

	result := constructBidCampaigns(makeCfg(), resp, tokenItem)

	if len(result) != len(tokenItem.UserCampaigns) {
		t.Errorf("ALL: expected %d advertisers, got %d", len(tokenItem.UserCampaigns), len(result))
	}

	for _, strategy := range result[100] {
		if strategy == nil || strategy.BidWeight != 2.0 {
			t.Errorf("ALL: advertiser 100 BidWeight = %v, want 2.0", strategy)
		}
	}

	for _, strategy := range result[200] {
		if strategy == nil || strategy.BidWeight != 1.0 {
			t.Errorf("ALL: advertiser 200 BidWeight = %v, want 1.0 (default)", strategy)
		}
	}
}

func TestConstructBidCampaigns_NONE(t *testing.T) {
	tokenItem := makeTokenItem()
	resp := &xima_proto.Resp{ResultType: xima_proto.Resp_NONE}

	result := constructBidCampaigns(makeCfg(), resp, tokenItem)
	if result != nil {
		t.Errorf("NONE: expected nil, got %v", result)
	}
}

func TestConstructBidCampaigns_PART_Hit(t *testing.T) {
	tokenItem := makeTokenItem()
	cfg := makeCfg()
	resp := &xima_proto.Resp{
		ResultType: xima_proto.Resp_PART,
		Result: []*xima_proto.RtaResult{
			{RtaId: "rta-a", UserWeightFactor: 1.5},
		},
	}

	result := constructBidCampaigns(cfg, resp, tokenItem)
	if _, ok := result[100]; !ok {
		t.Errorf("PART: advertiser 100 should be in result")
	}
	if _, ok := result[200]; ok {
		t.Errorf("PART: advertiser 200 should NOT be in result")
	}
	for _, strategy := range result[100] {
		if strategy.BidWeight != 1.5 {
			t.Errorf("PART: BidWeight = %v, want 1.5", strategy.BidWeight)
		}
	}
}

func TestConstructBidCampaigns_PART_NoHit(t *testing.T) {
	tokenItem := makeTokenItem()
	resp := &xima_proto.Resp{
		ResultType: xima_proto.Resp_PART,
		Result:     []*xima_proto.RtaResult{{RtaId: "rta-unknown"}},
	}

	result := constructBidCampaigns(makeCfg(), resp, tokenItem)
	if result != nil {
		t.Errorf("PART no hit: expected nil, got %v", result)
	}
}

func TestRespCodeToInternal(t *testing.T) {
	tests := []struct {
		resp *xima_proto.Resp
		want int64
	}{
		{&xima_proto.Resp{ResultType: xima_proto.Resp_ALL}, plutusContext.ResponseCodeAll},
		{&xima_proto.Resp{ResultType: xima_proto.Resp_NONE}, plutusContext.ResponseCodeNone},
		{&xima_proto.Resp{ResultType: xima_proto.Resp_PART}, plutusContext.ResponseCodePart},
		{&xima_proto.Resp{Code: 1, ResultType: xima_proto.Resp_ALL}, plutusContext.ResponseCodeOtherError},
	}
	for _, tc := range tests {
		got := respCodeToInternal(tc.resp)
		if got != tc.want {
			t.Errorf("respCodeToInternal(%+v) = %v, want %v", tc.resp, got, tc.want)
		}
	}
}

func TestToResult_IDMismatch(t *testing.T) {
	x := &XimaRta{}
	cfg := makeCfg()
	tokenItem := makeTokenItem()
	req := &xima_proto.Req{Id: "req-id-abc"}
	resp := &xima_proto.Resp{Id: "different-id", ResultType: xima_proto.Resp_NONE}

	result := x.toResult(cfg, req, resp, tokenItem, plutusContext.ResponseCodeNone)
	if len(result.BidCampaigns) != len(tokenItem.UserCampaigns) {
		t.Errorf("ID mismatch: expected fallback to all campaigns, got %d", len(result.BidCampaigns))
	}

	if result.Code != plutusContext.ResponseCodeOtherError {
		t.Errorf("ID mismatch: expected code OtherError(%d), got %d", plutusContext.ResponseCodeOtherError, result.Code)
	}
}

func TestCollectRtaIDs(t *testing.T) {
	cfg := makeCfg()
	tokenItem := makeTokenItem()

	rtaIDs := collectRtaIDs(cfg, tokenItem)
	idSet := make(map[string]struct{}, len(rtaIDs))
	for _, id := range rtaIDs {
		idSet[id] = struct{}{}
	}

	for _, expected := range []string{"rta-a", "rta-b", "rta-c"} {
		if _, ok := idSet[expected]; !ok {
			t.Errorf("expected rta_id %q in result", expected)
		}
	}
	if len(rtaIDs) != 3 {
		t.Errorf("expected 3 unique rta_ids, got %d", len(rtaIDs))
	}
}

func TestXimaRta_SendRealRequest(t *testing.T) {
	if os.Getenv("XIMA_RTA_INTEGRATION") != "1" {
		t.Skip("集成测试默认跳过，设置 XIMA_RTA_INTEGRATION=1 启用")
	}

	const (
		bidURL    = "https://growth.ximalaya.com/growth-ad-feeds-rta-web/rta/std/cxshuke"
		channel   = "cxshuke"
		aaa       = "pip9HKyrXoqK71w3jxPA"
		accountID = int64(12345678)
	)
	rtaIDs := []string{"101"}

	cases := []struct {
		name    string
		osType  xima_proto.OsType
		device  *modelUser.DeviceInfo
		wantBid bool
	}{

		{
			name:    "bid-android-oaid-1",
			osType:  xima_proto.OsType_ANDROID,
			device:  &modelUser.DeviceInfo{OAID: "d7eafe19-b8ef-f441-bf6c-f7ff77fd0028", Brand: "Xiaomi"},
			wantBid: true,
		},
		{
			name:    "bid-android-oaid-2",
			osType:  xima_proto.OsType_ANDROID,
			device:  &modelUser.DeviceInfo{OAID: "e78d3fff-eb9e-8799-ff79-ffbf9df2bbbf", Brand: "Xiaomi"},
			wantBid: true,
		},
		{
			name:    "bid-ios-idfa-1",
			osType:  xima_proto.OsType_IOS,
			device:  &modelUser.DeviceInfo{IDFA: "000066BC-11BF-4B4F-9003-2CDEE758E7C3", Brand: "Apple"},
			wantBid: true,
		},
		{
			name:    "bid-ios-idfa-2",
			osType:  xima_proto.OsType_IOS,
			device:  &modelUser.DeviceInfo{IDFA: "56F1E5B0-A6A4-45B7-BD8B-A575EC5CAD21", Brand: "Apple"},
			wantBid: true,
		},
		{
			name:   "bid-ios-caid-1",
			osType: xima_proto.OsType_IOS,
			device: &modelUser.DeviceInfo{
				CAIDs: []*modelUser.CaidInfo{{Caid: "eb23d64a0efbcb7c89113bf429ea31b6", Version: "20230330"}},
				Brand: "Apple",
			},
			wantBid: true,
		},
		{
			name:   "bid-ios-caid-2",
			osType: xima_proto.OsType_IOS,
			device: &modelUser.DeviceInfo{
				CAIDs: []*modelUser.CaidInfo{{Caid: "4f6720fcca3e5a366156f83dbc76280a", Version: "20230330"}},
				Brand: "Apple",
			},
			wantBid: true,
		},

		{
			name:   "nobid-ios-caid-1",
			osType: xima_proto.OsType_IOS,
			device: &modelUser.DeviceInfo{
				CAIDs: []*modelUser.CaidInfo{{Caid: "cc39f52f80838e9861a8ee16667ef47d", Version: "20230330"}},
				Brand: "Apple",
			},
			wantBid: false,
		},
		{
			name:   "nobid-ios-caid-2",
			osType: xima_proto.OsType_IOS,
			device: &modelUser.DeviceInfo{
				CAIDs: []*modelUser.CaidInfo{{Caid: "6c4b7af7ee624b02f6b4dd115d0a274a", Version: "20220111"}},
				Brand: "Apple",
			},
			wantBid: false,
		},
		{
			name:    "nobid-ios-idfa",
			osType:  xima_proto.OsType_IOS,
			device:  &modelUser.DeviceInfo{IDFA: "86D347EC-F332-4B3B-9394-DF8CE0EF8F0911111", Brand: "Apple"},
			wantBid: false,
		},
	}

	client := httpclient.NewClient(http.DefaultClient, 10*time.Second)
	cfg := &XimaRtaConfig{
		Channel:          channel,
		SecretKey:        aaa,
		AdvertiserRtaIDs: map[string][]string{fmt.Sprintf("%d", accountID): rtaIDs},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			pvid := fmt.Sprintf("xima-test-%s-%d", tc.name, time.Now().UnixNano())
			now := time.Now().UnixMilli()

			req := &xima_proto.Req{
				Id:          pvid,
				RequestTime: now,
				RtaIds:      rtaIDs,
				OsType:      tc.osType,
				Channel:     channel,
			}
			user := newUserWithDevice(tc.device)
			constructDeviceFields(user, req)
			req.Sign = sign(pvid, now, channel, aaa)

			reqJSON, _ := protojson.MarshalOptions{Multiline: true}.Marshal(req)
			fmt.Printf("\n[%s] === REQUEST ===\n%s\n", tc.name, string(reqJSON))

			reqBytes, err := proto.Marshal(req)
			if err != nil {
				t.Fatalf("proto marshal fail: %v", err)
			}
			resBytes, err := client.Post(context.Background(), bidURL, bytes.NewReader(reqBytes), constructHeader())
			if err != nil {
				t.Fatalf("[%s] http post fail: %v", tc.name, err)
			}

			resp := &xima_proto.Resp{}
			if err = proto.Unmarshal(resBytes, resp); err != nil {
				t.Fatalf("[%s] proto unmarshal fail: %v", tc.name, err)
			}
			respJSON, _ := protojson.MarshalOptions{Multiline: true}.Marshal(resp)
			fmt.Printf("[%s] === RESPONSE ===\n%s\n", tc.name, string(respJSON))

			tokenItem := &plutusContext.TokenItem{
				Info: &rtadb.RTAInfo{Token: XimaRtaTK, BidURL: bidURL},
				UserCampaigns: map[int64]map[int64]*plutusContext.BidStrategy{
					accountID: {1001: nil, 1002: nil},
				},
			}
			x := &XimaRta{}
			result := x.toResult(cfg, req, resp, tokenItem, respCodeToInternal(resp))

			codeDesc := map[int64]string{
				plutusContext.ResponseCodeNone:       "NONE(全不投)",
				plutusContext.ResponseCodeAll:        "ALL(全投)",
				plutusContext.ResponseCodePart:       "PART(部分投)",
				plutusContext.ResponseCodeOtherError: "ERROR",
			}
			fmt.Printf("[%s] wantBid=%v result_type=%s  bidCampaigns=%+v\n", tc.name, tc.wantBid, codeDesc[result.Code], result.BidCampaigns)

			if _, ok := codeDesc[result.Code]; !ok {
				t.Errorf("非预期响应码: %d", result.Code)
			}
			if tc.wantBid {
				if result.Code == plutusContext.ResponseCodeNone {
					t.Errorf("参竞设备期望 ALL/PART，实际 NONE")
				}
				if len(result.BidCampaigns) == 0 {
					t.Errorf("参竞设备期望 bidCampaigns 非空")
				}
			} else {
				if result.Code != plutusContext.ResponseCodeNone {
					t.Errorf("不参竞设备期望 NONE，实际 %s(%d)", codeDesc[result.Code], result.Code)
				}
			}
		})
	}
}
