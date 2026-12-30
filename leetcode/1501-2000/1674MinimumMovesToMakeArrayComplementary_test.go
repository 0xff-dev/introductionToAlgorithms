package leetcode

import (
	"testing"
)

func TestLC1674Examples(t *testing.T) {
	tests := []struct {
		nums  []int
		limit int
		want  int
	}{
		{
			nums:  []int{1, 2, 4, 3},
			limit: 4,
			want:  1,
		},
		{
			nums:  []int{1, 2, 2, 1},
			limit: 2,
			want:  2,
		},
		{
			nums:  []int{1, 2, 1, 2},
			limit: 2,
			want:  0,
		},
	}
	for i, test := range tests {
		got := minMoves(test.nums, test.limit)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
