package leetcode

import (
	"slices"
	"testing"
)

func TestLC632Examples(t *testing.T) {
	tests := []struct {
		nums [][]int
		want []int
	}{
		{
			nums: [][]int{{4, 10, 15, 24, 26}, {0, 9, 12, 20}, {5, 18, 22, 30}},
			want: []int{20, 24},
		},
		{
			nums: [][]int{{1, 2, 3}, {1, 2, 3}, {1, 2, 3}},
			want: []int{1, 1},
		},
	}
	for i, test := range tests {
		got := smallestRange(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
