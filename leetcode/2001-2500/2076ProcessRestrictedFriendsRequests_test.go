package leetcode

import (
	"slices"
	"testing"
)

func TestLC2076Examples(t *testing.T) {
	tests := []struct {
		n            int
		restrictions [][]int
		requests     [][]int
		want         []bool
	}{
		{
			n:            3,
			restrictions: [][]int{{0, 1}},
			requests:     [][]int{{0, 2}, {2, 1}},
			want:         []bool{true, false},
		},
		{
			n:            3,
			restrictions: [][]int{{0, 1}},
			requests:     [][]int{{1, 2}, {0, 2}},
			want:         []bool{true, false},
		},
		{
			n:            5,
			restrictions: [][]int{{0, 1}, {1, 2}, {2, 3}},
			requests:     [][]int{{0, 4}, {1, 2}, {3, 1}, {3, 4}},
			want:         []bool{true, false, true, false},
		},
	}
	for i, test := range tests {
		got := friendRequests(test.n, test.restrictions, test.requests)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
