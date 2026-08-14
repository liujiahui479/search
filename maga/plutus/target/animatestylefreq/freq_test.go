package animatestylefreq

import (
	"testing"
)

func TestMaxFreqForZone(t *testing.T) {
	tests := []struct {
		name     string
		config   *animateStyleFreqConfig
		zoneID   int64
		wantFreq int64
	}{
		{
			name:     "zone命中ZoneMaxFreq",
			config:   &animateStyleFreqConfig{ZoneMaxFreq: map[int64]int64{8: 4, 30: 3}},
			zoneID:   8,
			wantFreq: 4,
		},
		{
			name:     "zone未命中，使用DefaultMaxFreq",
			config:   &animateStyleFreqConfig{DefaultMaxFreq: 6, ZoneMaxFreq: map[int64]int64{8: 4}},
			zoneID:   30,
			wantFreq: 6,
		},
		{
			name:     "ZoneMaxFreq和DefaultMaxFreq均未配置，使用兜底值6",
			config:   &animateStyleFreqConfig{},
			zoneID:   105,
			wantFreq: 6,
		},
		{
			name:     "freqConfig为nil，使用兜底值6",
			config:   nil,
			zoneID:   1620,
			wantFreq: 6,
		},
		{
			name:     "DefaultMaxFreq为0时使用兜底值6",
			config:   &animateStyleFreqConfig{DefaultMaxFreq: 0},
			zoneID:   1621,
			wantFreq: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			as := &AnimateStyleFreq{freqConfig: tt.config}
			got := as.maxFreqForZone(tt.zoneID)
			if got != tt.wantFreq {
				t.Errorf("maxFreqForZone(%d) = %d, want %d", tt.zoneID, got, tt.wantFreq)
			}
		})
	}
}
