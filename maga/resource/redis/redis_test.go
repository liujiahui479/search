package redis

import (
	"testing"
	"time"
)

func TestGetPoolSize(t *testing.T) {
	tests := []struct {
		name    string
		config  map[string]string
		want    int
		wantErr bool
	}{
		{name: "missing", config: map[string]string{}, want: 0},
		{name: "empty", config: map[string]string{"pool_size": ""}, want: 0},
		{name: "configured", config: map[string]string{"pool_size": "40"}, want: 40},
		{name: "invalid", config: map[string]string{"pool_size": "forty"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getPoolSize(tt.config)
			if (err != nil) != tt.wantErr {
				t.Fatalf("getPoolSize() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("getPoolSize() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestGetOptions(t *testing.T) {
	options, err := getOptions(map[string]string{
		"read_timeout":  "20ms",
		"write_timeout": "30ms",
		"pool_size":     "40",
	})
	if err != nil {
		t.Fatalf("getOptions() error = %v", err)
	}
	if options.ReadTimeout != 20*time.Millisecond || options.WriteTimeout != 30*time.Millisecond || options.PoolSize != 40 {
		t.Fatalf("getOptions() = %+v", options)
	}
}
