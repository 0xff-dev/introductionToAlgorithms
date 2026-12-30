package leetcode

import (
	"slices"
	"testing"
)

func TestLC1424Examples(t *testing.T) {
	tests := []struct {
		nums [][]int
		want []int
	}{
		{
			nums: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			want: []int{1, 4, 2, 7, 5, 3, 8, 6, 9},
		},
		{
			nums: [][]int{{1, 2, 3, 4, 5}, {6, 7}, {8}, {9, 10, 11}, {12, 13, 14, 15, 16}},
			want: []int{1, 6, 2, 8, 7, 3, 9, 4, 12, 10, 5, 13, 11, 14, 15, 16},
		},
	}
	for i, test := range tests {
		got := findDiagonalOrder1424(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
