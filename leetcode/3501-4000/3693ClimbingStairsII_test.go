package leetcode

import (
	"testing"
)

func TestLC3693Examples(t *testing.T) {
	tests := []struct {
		n     int
		costs []int
		want  int
	}{
		{
			n:     4,
			costs: []int{1, 2, 3, 4},
			want:  13,
		},
		{
			n:     4,
			costs: []int{5, 1, 6, 2},
			want:  11,
		},
		{
			n:     3,
			costs: []int{9, 8, 3},
			want:  12,
		},
	}
	for i, test := range tests {
		got := climbStairs3693(test.n, test.costs)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
