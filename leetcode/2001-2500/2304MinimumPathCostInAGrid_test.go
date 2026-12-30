package leetcode

import "testing"

func TestLC2304Examples(t *testing.T) {
	for i, test := range []struct {
		grid     [][]int
		moveCost [][]int
		want     int
	}{
		{
			grid:     [][]int{{5, 3}, {4, 0}, {2, 1}},
			moveCost: [][]int{{9, 8}, {1, 5}, {10, 12}, {18, 6}, {2, 4}, {14, 3}},
			want:     17,
		},
		{
			grid:     [][]int{{5, 1, 2}, {4, 0, 3}},
			moveCost: [][]int{{12, 10, 15}, {20, 23, 8}, {21, 7, 1}, {8, 1, 13}, {9, 10, 25}, {5, 3, 2}},
			want:     6,
		},
	} {
		got := minPathCost(test.grid, test.moveCost)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
