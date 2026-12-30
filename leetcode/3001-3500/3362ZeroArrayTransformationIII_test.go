package leetcode

import (
	"testing"
)

func TestLC3362Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries [][]int
		want    int
	}{
		{
			nums:    []int{2, 0, 2},
			queries: [][]int{{0, 2}, {0, 2}, {1, 1}},
			want:    1,
		},
		{
			nums:    []int{1, 1, 1, 1},
			queries: [][]int{{1, 3}, {0, 2}, {1, 3}, {1, 2}},
			want:    2,
		},
		{
			nums:    []int{1, 2, 3, 4},
			queries: [][]int{{0, 3}},
			want:    -1,
		},
	}
	for i, test := range tests {
		got := maxRemoval(test.nums, test.queries)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
