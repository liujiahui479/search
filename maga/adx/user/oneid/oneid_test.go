package oneid

import (
	"context"
	"errors"
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-user_prod/user_prod_thrift/one_user_id"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
)

type fakeClient struct {
	calls int
	param *one_user_id.GetOneUserIDParam
	resp  *one_user_id.DeviceOneIDResp
	err   error
}

var _ one_user_id.OneUserIDService = (*fakeClient)(nil)

func (f *fakeClient) GetOrCreateDeviceOneID(_ context.Context, param *one_user_id.GetOneUserIDParam) (*one_user_id.DeviceOneIDResp, error) {
	f.calls++
	f.param = param
	return f.resp, f.err
}

func (f *fakeClient) GetOrCreateOneUserID(context.Context, *one_user_id.GetOneUserIDParam) (*one_user_id.OneUserIDResp, error) {
	return nil, nil
}

func (f *fakeClient) GetMemberIDByDevice(context.Context, *one_user_id.GetOneUserIDParam) (*one_user_id.MemberIDByDeviceResp, error) {
	return nil, nil
}

func TestProcessUser(t *testing.T) {
	tests := []struct {
		name      string
		zoneID    int64
		oneID     int64
		device    *modelUser.DeviceInfo
		resp      *one_user_id.DeviceOneIDResp
		err       error
		wantCalls int
		wantOneID int64
	}{
		{
			name:      "non 10005 zone stores one id",
			zoneID:    42,
			device:    &modelUser.DeviceInfo{OAID: "oaid"},
			resp:      &one_user_id.DeviceOneIDResp{DeviceOneID: 123},
			wantCalls: 1,
			wantOneID: 123,
		},
		{
			name:      "existing one id skips rpc",
			zoneID:    42,
			oneID:     123,
			device:    &modelUser.DeviceInfo{OAID: "oaid"},
			wantCalls: 0,
			wantOneID: 123,
		},
		{
			name:      "nil device skips rpc",
			zoneID:    42,
			wantCalls: 0,
		},
		{
			name:      "empty device identifiers skip rpc",
			zoneID:    42,
			device:    &modelUser.DeviceInfo{},
			wantCalls: 0,
		},
		{
			name:      "nil rpc response is ignored",
			zoneID:    42,
			device:    &modelUser.DeviceInfo{OAID: "oaid"},
			wantCalls: 1,
		},
		{
			name:      "rpc error degrades",
			zoneID:    42,
			device:    &modelUser.DeviceInfo{OAID: "oaid"},
			err:       errors.New("rpc failed"),
			wantCalls: 1,
		},
		{
			name:      "zero one id is ignored",
			zoneID:    42,
			device:    &modelUser.DeviceInfo{OAID: "oaid"},
			resp:      &one_user_id.DeviceOneIDResp{},
			wantCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeClient{resp: tt.resp, err: tt.err}
			logic := &OneID{OneUserID: fake}
			requestCtx := model.NewFrameRequestContext()
			requestCtx.SetBizContext(&modelContext.Context{ZoneID: tt.zoneID})
			frameUser := model.NewFrameUserData()
			frameUser.SetBizUser(&modelUser.User{DeviceInfo: tt.device, OneID: tt.oneID})

			if err := logic.ProcessUser(context.Background(), requestCtx, frameUser); err != nil {
				t.Fatalf("ProcessUser() error = %v", err)
			}
			if fake.calls != tt.wantCalls {
				t.Fatalf("rpc calls = %d, want %d", fake.calls, tt.wantCalls)
			}
			if got := frameUser.GetBizUser().OneID; got != tt.wantOneID {
				t.Fatalf("OneID = %d, want %d", got, tt.wantOneID)
			}
		})
	}
}

func TestBuildParam(t *testing.T) {
	device := &modelUser.DeviceInfo{
		IMEI:         "imei",
		IMEIMd5:      "imei-md5",
		OAID:         "oaid",
		OAIDMd5:      "oaid-md5",
		AndroidID:    "android-id",
		AndroidIDMd5: "android-id-md5",
		IDFA:         "idfa",
		IDFAMd5:      "idfa-md5",
		CAIDs:        []*modelUser.CaidInfo{{Caid: "caid"}},
	}

	param := buildParam(device, modelContext.PlatformTypeAndroid)
	if param.GetImei() != device.IMEI || param.GetImeiMd5() != device.IMEIMd5 ||
		param.GetOaid() != device.OAID ||
		param.GetAndroidID() != device.AndroidID || param.GetAndroidIDMd5() != device.AndroidIDMd5 ||
		param.GetIdfa() != device.IDFA || param.GetIdfaMd5() != device.IDFAMd5 ||
		param.GetCaid() != device.CAIDs[0].Caid {
		t.Fatalf("buildParam() did not copy device identifiers: %+v", param)
	}
	if param.IsSetOaidMd5() {
		t.Fatalf("OaidMd5 should not be set: %+v", param)
	}
}

func TestBuildParamGeneratesIOSCaidSource(t *testing.T) {
	device := &modelUser.DeviceInfo{
		BootTime:      "boot",
		DeviceNameMd5: "name",
		Memory:        "memory",
		Disk:          "disk",
		SysFileTime:   "update",
		HardwareModel: "hardware",
		CountryCode:   "country",
		Language:      "language",
		TimeZone:      "timezone",
		Model:         "model",
	}
	want := crypto.MD5([]byte("bootnamememorydiskupdatehardwarecountrylanguagetimezonemodel"))

	if got := buildParam(device, modelContext.PlatformTypeIOS).GetCaidSource(); got != want {
		t.Fatalf("CaidSource = %q, want %q", got, want)
	}
}
