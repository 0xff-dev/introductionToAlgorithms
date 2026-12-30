package leetcode

import (
	"testing"
)

func TestLC3394Examples(t *testing.T) {
	tests := []struct {
		n          int
		rectangles [][]int
		want       bool
	}{
		{
			n:          5,
			rectangles: [][]int{{1, 0, 5, 2}, {0, 2, 2, 4}, {3, 2, 5, 3}, {0, 4, 4, 5}},
			want:       true,
		},
		{
			n:          4,
			rectangles: [][]int{{0, 0, 1, 1}, {2, 0, 3, 4}, {0, 2, 2, 3}, {3, 0, 4, 3}},
			want:       true,
		},
		{
			n:          4,
			rectangles: [][]int{{0, 2, 2, 4}, {1, 0, 3, 2}, {2, 2, 3, 4}, {3, 0, 4, 2}, {3, 2, 4, 4}},
			want:       false,
		},
	}
	for i, test := range tests {
		got := checkValidCuts(test.n, test.rectangles)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
