package leetcode

import (
	"slices"
	"testing"
)

func TestLC3414Examples(t *testing.T) {
	tests := []struct {
		intervals [][]int
		want      []int
	}{
		{
			intervals: [][]int{{1, 3, 2}, {4, 5, 2}, {1, 5, 5}, {6, 9, 3}, {6, 7, 1}, {8, 9, 1}},
			want:      []int{2, 3},
		},
		{
			intervals: [][]int{{5, 8, 1}, {6, 7, 7}, {4, 7, 3}, {9, 10, 6}, {7, 8, 2}, {11, 14, 3}, {3, 5, 5}},
			want:      []int{1, 3, 5, 6},
		},
	}
	for i, test := range tests {
		got := maximumWeight(test.intervals)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
