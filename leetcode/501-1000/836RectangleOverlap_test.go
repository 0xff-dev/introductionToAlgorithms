package leetcode

import (
	"testing"
)

func TestLC836Examples(t *testing.T) {
	tests := []struct {
		rec1 []int
		rec2 []int
		want bool
	}{
		{
			rec1: []int{0, 0, 2, 2},
			rec2: []int{1, 1, 3, 3},
			want: true,
		},
		{
			rec1: []int{0, 0, 1, 1},
			rec2: []int{1, 0, 2, 1},
			want: false,
		},
		{
			rec1: []int{0, 0, 1, 1},
			rec2: []int{2, 2, 3, 3},
			want: false,
		},
	}
	for i, test := range tests {
		got := isRectangleOverlap(test.rec1, test.rec2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
