package leetcode

import (
	"testing"
)

func TestLC1298Examples(t *testing.T) {
	tests := []struct {
		status         []int
		candies        []int
		keys           [][]int
		containedBoxes [][]int
		initialBoxes   []int
		want           int
	}{
		{
			status:         []int{1, 0, 1, 0},
			candies:        []int{7, 5, 4, 100},
			keys:           [][]int{{}, {}, {1}, {}},
			containedBoxes: [][]int{{1, 2}, {3}, {}, {}},
			initialBoxes:   []int{0},
			want:           16,
		},
		{
			status:         []int{1, 0, 0, 0, 0, 0},
			candies:        []int{1, 1, 1, 1, 1, 1},
			keys:           [][]int{{1, 2, 3, 4, 5}, {}, {}, {}, {}, {}},
			containedBoxes: [][]int{{1, 2, 3, 4, 5}, {}, {}, {}, {}, {}},
			initialBoxes:   []int{0},
			want:           6,
		},
	}
	for i, test := range tests {
		got := maxCandies(test.status, test.candies, test.keys, test.containedBoxes, test.initialBoxes)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
