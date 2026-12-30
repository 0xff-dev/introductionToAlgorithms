package leetcode

import (
	"testing"
)

func TestLC3355Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries [][]int
		want    bool
	}{
		{
			nums:    []int{1, 0, 1},
			queries: [][]int{{0, 2}},
			want:    true,
		},
		{
			nums:    []int{4, 3, 2, 1},
			queries: [][]int{{1, 3}, {0, 2}},
			want:    false,
		},
	}
	for i, test := range tests {
		got := isZeroArray(test.nums, test.queries)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
