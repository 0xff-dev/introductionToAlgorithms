package leetcode

import (
	"testing"
)

func TestLC3356Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries [][]int
		want    int
	}{
		{
			nums:    []int{2, 0, 2},
			queries: [][]int{{0, 2, 1}, {0, 2, 1}, {1, 1, 3}},
			want:    2,
		},
		{
			nums:    []int{4, 3, 2, 1},
			queries: [][]int{{1, 3, 2}, {0, 2, 1}},
			want:    -1,
		},
	}
	for i, test := range tests {
		got := minZeroArray(test.nums, test.queries)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
