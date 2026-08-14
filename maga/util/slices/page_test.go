package slices

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func TestPaginate(t *testing.T) {
	type args[T any] struct {
		elements []T
		pageSize int
	}
	type testCase[T any] struct {
		name string
		args args[T]
		want [][]T
	}
	tests := []testCase[int]{
		{
			name: "case1",
			args: args[int]{
				elements: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
				pageSize: 2,
			},
			want: [][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9, 10}},
		}, {
			name: "case2",
			args: args[int]{
				elements: []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
				pageSize: 2,
			},
			want: [][]int{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9}},
		}, {
			name: "case3",
			args: args[int]{
				elements: []int{1, 2, 3},
				pageSize: 4,
			},
			want: [][]int{{1, 2, 3}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Paginate(tt.args.elements, tt.args.pageSize); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Paginate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkPaginateSafe(t *testing.B) {
	l := make([]int64, 0, 1000)
	for i := 0; i < 1000; i++ {
		l = append(l, int64(i))
	}

	now := time.Now()
	got := PaginateWithRet(l, 10, func(ts []int64) []string {
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

		if rand.Intn(10) > 5 {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return nil
		}

		ret := make([]string, len(ts))
		for i := range ts {
			ret[i] = fmt.Sprintf("test: %d", ts[i])
		}
		return ret
	})
	t.Log(len(got), time.Since(now))
}
