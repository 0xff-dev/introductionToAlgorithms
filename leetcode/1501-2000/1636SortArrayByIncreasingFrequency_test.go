package leetcode

import (
	"slices"
	"testing"
)

func TestLC1636Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{1, 1, 2, 2, 2, 3},
			want: []int{3, 1, 1, 2, 2, 2},
		},
		{
			nums: []int{2, 3, 1, 3, 2},
			want: []int{1, 3, 3, 2, 2},
		},
		{
			nums: []int{-1, 1, -6, 4, 5, -6, 1, 4, 1},
			want: []int{5, -1, 4, 4, -6, -6, 1, 1, 1},
		},
	}
	for i, test := range tests {
		got := frequencySort1636(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
