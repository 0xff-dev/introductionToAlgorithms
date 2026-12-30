package leetcode

import (
	"testing"
)

func TestLC598Examples(t *testing.T) {
	tests := []struct {
		m    int
		n    int
		ops  [][]int
		want int
	}{
		{
			m:    3,
			n:    3,
			ops:  [][]int{{2, 2}, {3, 3}},
			want: 4,
		},
		{
			m:    3,
			n:    3,
			ops:  [][]int{{2, 2}, {3, 3}, {3, 3}, {3, 3}, {2, 2}, {3, 3}, {3, 3}, {3, 3}, {2, 2}, {3, 3}, {3, 3}, {3, 3}},
			want: 4,
		},
		{
			m:    3,
			n:    3,
			ops:  [][]int{},
			want: 9,
		},
	}
	for i, test := range tests {
		got := maxCount598(test.m, test.n, test.ops)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
