package zhihurta

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/chenyanchen/db"
	"google.golang.org/protobuf/encoding/protojson"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/rtadb"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/zonedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

type mockZoneKV struct {
	data map[int64]*zonedb.Zone
}

func newMockZoneKV(zones map[int64]*zonedb.Zone) *mockZoneKV {
	if zones == nil {
		zones = map[int64]*zonedb.Zone{}
	}
	return &mockZoneKV{data: zones}
}

func (m *mockZoneKV) Get(_ context.Context, key int64) (*zonedb.Zone, error) {
	v, ok := m.data[key]
	if !ok {
		return nil, db.ErrNotFound
	}
	return v, nil
}

func (m *mockZoneKV) Set(_ context.Context, key int64, val *zonedb.Zone) error {
	m.data[key] = val
	return nil
}

func (m *mockZoneKV) Del(_ context.Context, key int64) error {
	delete(m.data, key)
	return nil
}

func TestZhihuRta_SendRealRequest(t *testing.T) {
	if os.Getenv("RTA_INTEGRATION") != "1" {
		t.Skip("集成测试默认跳过，设置 RTA_INTEGRATION=1 启用")
	}

	const (
		bidURL    = "https://wutongzhitou.bigdata.10086.cn/rtaservice/zhihu?code=U2FsdGVkX18h7JK2s9F5g7H1k8L3p0Q4j6D7m2Z9x5B"
		token     = "U2FsdGVkX18h7JK2s9F5g7H1k8L3p0Q4j6D7m2Z9x5B"
		accountID = int64(719200)
	)

	cases := []struct {
		name     string
		deviceID string
	}{
		{"device-1", "5b6be2344ccf4ce698640fd1e2774659"},
		{"device-2", "494957aee0af4800b4ef7e7ab2d6e2c3"},
		{"device-3", "c0792fabbf7d4458bd870511358b5ea2"},
		{"device-4", "26f9dd3a4ff54df5bafdeb21069ca37b"},
	}

	client := httpclient.NewClient(http.DefaultClient, 5*time.Second)
	rta := NewZhihuRta(client, newMockZoneKV(nil))

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			pvid := fmt.Sprintf("test-pvid-%s", tc.name)

			reqCtx := model.NewFrameRequestContext()
			reqCtx.SetBizContext(&modelContext.Context{
				PVID:         pvid,
				PlatformType: modelContext.PlatformTypeIOS,
				Pandora: &plutusContext.Context{
					DeviceID:     tc.deviceID,
					DeviceIDType: plutusModel.DeviceIDTypeIDFA,
				},
			})

			user := model.NewFrameUserData()
			user.SetBizUser(&modelUser.User{
				DeviceInfo: &modelUser.DeviceInfo{},
			})

			tokenItem := &plutusContext.TokenItem{
				Info: &rtadb.RTAInfo{
					Token:  token,
					BidURL: bidURL,
				},
				UserCampaigns: map[int64]map[int64]*plutusContext.BidStrategy{
					accountID: {
						2697460: {},
						2693906: {},
						2710881: {},
						2697475: {},
						2660271: {},
					},
				},
			}

			protoReq := rta.constructRequest(context.Background(), reqCtx, user, tokenItem)

			protoReq.Did = tc.deviceID
			reqJSON, _ := protojson.MarshalOptions{Multiline: true}.Marshal(protoReq)
			fmt.Printf("[%s] deviceID=%s\n", tc.name, tc.deviceID)
			fmt.Printf("[%s] === REQUEST BODY ===\n%s\n", tc.name, string(reqJSON))

			protoResp, code := rta.post(context.Background(), protoReq, tokenItem)
			if protoResp != nil {
				respJSON, _ := protojson.MarshalOptions{Multiline: true}.Marshal(protoResp)
				fmt.Printf("[%s] === RESPONSE BODY ===\n%s\n", tc.name, string(respJSON))
			} else {
				fmt.Printf("[%s] === RESPONSE BODY === nil\n", tc.name)
			}

			rtaResult := rta.toResult(protoReq, protoResp, tokenItem, code)
			result, err := rtaResult, error(nil)

			fmt.Printf("[%s] err         : %v\n", tc.name, err)
			fmt.Printf("[%s] code        : %d  (0=全不投 1=全投 2=部分投 -1=请求错误)\n", tc.name, result.Code)
			fmt.Printf("[%s] bidCampaigns: %+v\n\n", tc.name, result.BidCampaigns)

			if result == nil {
				t.Fatal("result 为 nil")
			}

			validCodes := map[int64]bool{
				plutusContext.ResponseCodeNone:       true,
				plutusContext.ResponseCodeAll:        true,
				plutusContext.ResponseCodePart:       true,
				plutusContext.ResponseCodeOtherError: true,
			}
			if !validCodes[result.Code] {
				t.Errorf("非预期响应码: %d", result.Code)
			}
			if result.Code == plutusContext.ResponseCodeOtherError {
				t.Errorf("RTA 请求异常（code=-1），需排查网络或服务端")
			}
		})
	}
}
