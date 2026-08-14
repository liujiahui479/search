package maps

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	type args[K comparable, V any] struct {
		maps []map[K]V
	}
	type testCase[K comparable, V any] struct {
		name string
		args args[K, V]
		want map[K]V
	}
	tests := []testCase[string, int64]{
		{
			name: "case 1",
			args: args[string, int64]{
				maps: []map[string]int64{
					{"a": 1, "b": 2},
					{"c": 3, "d": 4},
				},
			},
			want: map[string]int64{
				"a": 1,
				"b": 2,
				"c": 3,
				"d": 4,
			},
		}, {
			name: "contains same key",
			args: args[string, int64]{
				maps: []map[string]int64{
					{"a": 1, "b": 2},
					{"a": 3, "d": 4},
				},
			},
			want: map[string]int64{
				"a": 3,
				"b": 2,
				"d": 4,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Merge(tt.args.maps...); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Merge() = %v, want %v", got, tt.want)
			}
		})
	}
}
