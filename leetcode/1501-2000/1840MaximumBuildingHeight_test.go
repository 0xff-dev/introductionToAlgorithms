package leetcode

import (
	"testing"
)

func TestLC1840Examples(t *testing.T) {
	tests := []struct {
		n            int
		restrictions [][]int
		want         int
	}{
		{
			n:            5,
			restrictions: [][]int{{2, 1}, {4, 1}},
			want:         2,
		},
		{
			n:            6,
			restrictions: [][]int{},
			want:         5,
		},
		{
			n:            10,
			restrictions: [][]int{{5, 3}, {2, 5}, {7, 4}, {10, 3}},
			want:         5,
		},
	}
	for i, test := range tests {
		got := maxBuilding(test.n, test.restrictions)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
