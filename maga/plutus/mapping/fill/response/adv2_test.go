package response

import (
	"testing"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
)

func TestShouldDropLaunchBallStyleAdV2(t *testing.T) {
	logic := &FillResponseLogic{}
	requestCtx := &model.FrameRequestContext{}
	requestCtx.SetBizContext(&modelContext.Context{
		ZoneID:        modelZone.AdZoneAppLaunch,
		ClientVersion: "10.94.0",
		Timestamp:     time.Now(),
	})

	tests := []struct {
		name string
		adV2 *ad_v2.AdV2
		want bool
	}{
		{
			name: "ball multiway",
			adV2: &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
				{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("ball_multiway")}},
			}},
			want: true,
		},
		{
			name: "other animation",
			adV2: &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
				{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("swipe_up")}},
			}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := logic.shouldDropLaunchBallStyleAdV2(requestCtx, tt.adV2); got != tt.want {
				t.Fatalf("shouldDropLaunchBallStyleAdV2() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShouldDropLaunchBallStyleAdV2_LowVersionAllowed(t *testing.T) {
	logic := &FillResponseLogic{}
	requestCtx := &model.FrameRequestContext{}
	requestCtx.SetBizContext(&modelContext.Context{
		ZoneID:        modelZone.AdZoneAppLaunch,
		ClientVersion: "10.93.9",
		Timestamp:     time.Now(),
	})
	adV2 := &ad_v2.AdV2{Creatives: []*ad_v2.Creative{
		{Asset: &ad_v2.Asset{SwipeAnimation: typeconv.ToPointer("ball_multiway")}},
	}}

	if logic.shouldDropLaunchBallStyleAdV2(requestCtx, adV2) {
		t.Fatal("low version should not be filtered")
	}
}
