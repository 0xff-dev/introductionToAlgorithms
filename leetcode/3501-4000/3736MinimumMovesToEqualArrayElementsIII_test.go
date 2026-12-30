package leetcode

import (
	"testing"
)

func TestLC3736Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 1, 3},
			want: 3,
		},
		{
			nums: []int{4, 4, 5},
			want: 2,
		},
	}
	for i, test := range tests {
		got := minMoves3736(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
