package leetcode

import (
	"slices"
	"testing"
)

func TestLC3379Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{3, -2, 1, 1},
			want: []int{1, 1, 1, 3},
		},
		{
			nums: []int{-1, 4, -1},
			want: []int{-1, -1, 4},
		},
	}
	for i, test := range tests {
		got := constructTransformedArray(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
