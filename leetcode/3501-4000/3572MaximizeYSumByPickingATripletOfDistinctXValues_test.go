package leetcode

import (
	"testing"
)

func TestLC3572Examples(t *testing.T) {
	tests := []struct {
		x    []int
		y    []int
		want int
	}{
		{
			x:    []int{1, 2, 1, 3, 2},
			y:    []int{5, 3, 4, 6, 2},
			want: 14,
		},
		{
			x:    []int{1, 2, 1, 2},
			y:    []int{4, 5, 6, 7},
			want: -1,
		},
	}
	for i, test := range tests {
		got := maxSumDistinctTriplet(test.x, test.y)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
