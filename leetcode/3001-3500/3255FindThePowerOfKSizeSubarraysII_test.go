package leetcode

import (
	"slices"
	"testing"
)

func TestLC3255Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want []int
	}{
		{
			nums: []int{3, 2, 3, 2, 3, 2},
			k:    2,
			want: []int{-1, 3, -1, 3, -1},
		},
	}
	for i, test := range tests {
		got := resultsArray3255(test.nums, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
