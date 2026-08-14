package budget

import "testing"

func TestBypassZhiMengAllianceBudgetRatioLimit(t *testing.T) {
	tests := []struct {
		name      string
		channelID int64
		want      bool
	}{
		{name: "yan xuan alliance", channelID: channelYanXuanAlliance, want: true},
		{name: "effect game alliance", channelID: channelEffectGame, want: true},
		{name: "yan yan alliance", channelID: channelYanYanAlliance, want: true},
		{name: "other alliance", channelID: 1709, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bypassZhiMengAllianceBudgetRatioLimit(tt.channelID); got != tt.want {
				t.Fatalf("bypassZhiMengAllianceBudgetRatioLimit(%d) = %v, want %v", tt.channelID, got, tt.want)
			}
		})
	}
}
