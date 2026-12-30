package leetcode

import (
	"slices"
	"testing"
)

func TestLC3315Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{2, 3, 5, 7},
			want: []int{-1, 1, 4, 3},
		},
		{
			nums: []int{11, 13, 31},
			want: []int{9, 12, 15},
		},
	}
	for i, test := range tests {
		got := minBitwiseArray3315(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
