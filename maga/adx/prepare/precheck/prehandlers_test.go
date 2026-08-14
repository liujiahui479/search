package precheck

import (
	"context"
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model/zone"
)

func TestCheckPreHandlerHarmony(t *testing.T) {
	handler := &CheckPreHandler{}

	tests := []struct {
		name     string
		platform int64
		zoneID   int64
		wantOK   bool
		want     string
	}{
		{
			name:     "harmony slide launch allowed",
			platform: modelContext.PlatformHarmonyApp,
			zoneID:   int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH),
			wantOK:   true,
			want:     OK,
		},
		{
			name:     "harmony legacy launch blocked",
			platform: modelContext.PlatformHarmonyApp,
			zoneID:   int64(adzone.AdZoneID_ADZONE_APP_LAUNCH),
			wantOK:   false,
			want:     Harmony,
		},
		{
			name:     "harmony allowed search page",
			platform: modelContext.PlatformHarmonyApp,
			zoneID:   zone.AdZoneAppSearchPage,
			wantOK:   true,
			want:     OK,
		},
		{
			name:     "android launch unaffected",
			platform: modelContext.PlatformTypeAndroid,
			zoneID:   int64(adzone.AdZoneID_ADZONE_APP_SLIDE_LAUNCH),
			wantOK:   true,
			want:     OK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestCtx := model.NewFrameRequestContext()
			requestCtx.SetBizContext(&modelContext.Context{
				PlatformType: tt.platform,
				ZoneID:       tt.zoneID,
			})

			gotOK, got := handler.harmony(context.Background(), requestCtx, model.NewFrameUserData())
			if gotOK != tt.wantOK {
				t.Fatalf("harmony() ok = %v, want %v", gotOK, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("harmony() reason = %s, want %s", got, tt.want)
			}
		})
	}
}
