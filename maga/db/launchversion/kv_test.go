package launchversion

import (
	"context"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

func TestKVGetReturnsPlatformThreshold(t *testing.T) {
	kv := &KV{}
	kv.thresholds.Store(&platformThresholds{
		ios:     "10.101.0",
		android: "10.100.0",
		harmony: "10.99.0",
	})

	cases := []struct {
		name     string
		platform int64
		want     string
	}{
		{"ios", model.LaunchShakePlatformIOS, "10.101.0"},
		{"android", model.LaunchShakePlatformAndroid, "10.100.0"},
		{"harmony", model.LaunchShakePlatformHarmony, "10.99.0"},
		{"unknown", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := kv.Get(context.Background(), model.LaunchShakeVersionKey{Platform: tc.platform})
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("Get() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestComputeThreshold(t *testing.T) {
	got, err := computeThreshold(map[string]string{
		"10.80.0": "1000",
		"10.81.0": "1000",
		"10.82.0": "400001",
		"10.83.0": "400001",
		"10.84.0": "400001",
	})
	if err != nil {
		t.Fatalf("computeThreshold() error = %v", err)
	}
	if got != "10.82.0" {
		t.Fatalf("threshold = %s, want 10.82.0", got)
	}
}
