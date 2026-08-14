package mapslice

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainsOne(t *testing.T) {
	type args[K comparable, V any] struct {
		m map[K]V
		s []K
	}
	type testCase[K comparable, V any] struct {
		name string
		args args[K, V]
		want bool
	}
	tests := []testCase[int, struct{}]{
		{
			name: "contains",
			args: args[int, struct{}]{
				m: map[int]struct{}{
					3: {},
				},
				s: []int{1, 2, 3},
			},
			want: true,
		}, {
			name: "not contains",
			args: args[int, struct{}]{
				m: map[int]struct{}{
					4: {},
				},
				s: []int{1, 2, 3},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, ContainsOne(tt.args.m, tt.args.s), "contains(%v, %v)", tt.args.m, tt.args.s)
		})
	}
}

func TestIntersect(t *testing.T) {
	type args[K comparable, V any] struct {
		m map[K]V
		s []K
	}
	type testCase[K comparable, V any] struct {
		name string
		args args[K, V]
		want []K
	}
	tests := []testCase[int, struct{}]{
		{
			name: "intersection is empty",
			args: args[int, struct{}]{
				m: map[int]struct{}{
					1: {},
					2: {},
				},
				s: []int{},
			},
			want: nil,
		}, {
			name: "case 1",
			args: args[int, struct{}]{
				m: map[int]struct{}{1: {}, 2: {}},
				s: []int{1, 2, 3},
			},
			want: []int{1, 2},
		}, {
			name: "case 2",
			args: args[int, struct{}]{
				m: map[int]struct{}{1: {}, 2: {}, 3: {}},
				s: []int{2, 3, 4, 5},
			},
			want: []int{2, 3},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equalf(t, tt.want, Intersect(tt.args.m, tt.args.s), "Intersect(%v, %v)", tt.args.m, tt.args.s)
		})
	}
}
