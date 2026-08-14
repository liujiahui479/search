package adslotcheck

import (
	"context"
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/ad_slot_check"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
)

func TestCheckAdSlotFillRules(t *testing.T) {
	tests := []struct {
		name             string
		positionID       int64
		clientVersion    string
		vipType          *modelUser.VIPType
		wantFilled       bool
		wantLockDuration *int32
	}{
		{
			name:          "video draw android normal user",
			positionID:    videoDrawInfoFlowAndroid,
			clientVersion: "10.10.0",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    true,
		},
		{
			name:          "video draw ios high version normal user",
			positionID:    videoDrawInfoFlowIOS,
			clientVersion: minAllowedIOSClientVersion,
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    true,
		},
		{
			name:          "super vip",
			positionID:    videoDrawInfoFlowAndroid,
			clientVersion: "10.10.0",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeSVIP),
			wantFilled:    false,
		},
		{
			name:             "comic black flow ios",
			positionID:       comicBlackFlowIOS,
			clientVersion:    "10.104.1",
			vipType:          typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:       true,
			wantLockDuration: typeconv.ToPointer(int32(300)),
		},
		{
			name:          "comic black flow ios lower version",
			positionID:    comicBlackFlowIOS,
			clientVersion: "10.103.9",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    false,
		},
		{
			name:             "comic black flow android",
			positionID:       comicBlackFlowAndroid,
			clientVersion:    "10.10.0",
			vipType:          typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:       true,
			wantLockDuration: typeconv.ToPointer(int32(300)),
		},
		{
			name:          "comic iap black flow ios",
			positionID:    comicIAPBlackFlowIOS,
			clientVersion: "10.10.0",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    false,
		},
		{
			name:          "comic iap black flow android",
			positionID:    comicIAPBlackFlowAndroid,
			clientVersion: "10.10.0",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    false,
		},
		{
			name:          "unknown position",
			positionID:    1,
			clientVersion: "10.10.0",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    false,
		},
		{
			name:          "ios min version is allowed",
			positionID:    videoDrawInfoFlowIOS,
			clientVersion: minAllowedIOSClientVersion,
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    true,
		},
		{
			name:          "ios lower version",
			positionID:    videoDrawInfoFlowIOS,
			clientVersion: "10.103.9",
			vipType:       typeconv.ToPointer(modelUser.VIPTypeNormal),
			wantFilled:    false,
		},
		{
			name:          "unknown vip on fillable position",
			positionID:    videoDrawInfoFlowAndroid,
			clientVersion: "10.10.0",
			wantFilled:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := &AdSlotCheck{lockDurationSeconds: typeconv.ToPointer(300)}
			requestCtx := newRequestCtx([]int64{tt.positionID}, tt.clientVersion)
			user := newUser(42, tt.vipType)

			err := checker.ProcessUser(context.Background(), requestCtx, user)

			if err != nil {
				t.Fatalf("ProcessUser() error = %v, want nil", err)
			}
			resp, ok := requestCtx.GetBizContext().Response.(*ad_slot_check.CheckAdSlotResponse)
			if !ok {
				t.Fatalf("Response = %T, want *CheckAdSlotResponse", requestCtx.GetBizContext().Response)
			}
			if resp.GetIsFilled() != tt.wantFilled {
				t.Fatalf("is_filled = %v, want %v", resp.GetIsFilled(), tt.wantFilled)
			}
			wantReason := okReason
			if !tt.wantFilled {
				wantReason = adSlotCheckBlock
			}
			if reason := adxContext.AdxContext(requestCtx.GetBizContext().Pandora).PreFilterReason; reason != wantReason {
				t.Fatalf("PreFilterReason = %q, want %q", reason, wantReason)
			}
			if tt.wantLockDuration == nil {
				if resp.IsSetLockDuration() {
					t.Fatalf("lock_duration = %d, want unset", resp.GetLockDuration())
				}
				return
			}
			if got := resp.GetLockDuration(); got != *tt.wantLockDuration {
				t.Fatalf("lock_duration = %d, want %d", got, *tt.wantLockDuration)
			}
		})
	}
}

func TestCheckBlocksEmptyPosition(t *testing.T) {
	checker := &AdSlotCheck{}
	requestCtx := newRequestCtx(nil, "10.10.0")
	user := newUser(42, typeconv.ToPointer(modelUser.VIPTypeNormal))

	err := checker.ProcessUser(context.Background(), requestCtx, user)

	if err != nil {
		t.Fatalf("ProcessUser() error = %v, want nil", err)
	}
	resp, ok := requestCtx.GetBizContext().Response.(*ad_slot_check.CheckAdSlotResponse)
	if !ok || resp.GetIsFilled() {
		t.Fatalf("Response = %+v, want is_filled=false", requestCtx.GetBizContext().Response)
	}
	if got := len(adxContext.AdxContext(requestCtx.GetBizContext().Pandora).SafeDeliverInfo.KafkaAdxLogs); got != 0 {
		t.Fatalf("KafkaAdxLogs len = %d, want 0", got)
	}
}

func newRequestCtx(adSlotPositions []int64, clientVersion string) *model.FrameRequestContext {
	requestCtx := model.NewFrameRequestContext()
	requestCtx.SetBizContext(&modelContext.Context{
		Pandora: &adxContext.Context{
			SafeDeliverInfo: adxContext.NewSafeRequestLog(),
		},
		Headers:         map[string]string{},
		ContentMeta:     &modelContext.ContentMeta{},
		AdSlotPositions: adSlotPositions,
		ClientVersion:   clientVersion,
	})
	return requestCtx
}

func newUser(memberID int64, vipType *modelUser.VIPType) *model.FrameUser {
	user := model.NewFrameUserData()
	user.SetMemberId(memberID)
	user.SetBizUser(&modelUser.User{
		DeviceInfo: &modelUser.DeviceInfo{},
		VIPType:    vipType,
	})
	return user
}
