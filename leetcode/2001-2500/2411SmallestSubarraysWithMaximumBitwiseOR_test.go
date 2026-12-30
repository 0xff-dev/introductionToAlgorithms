package leetcode

import (
	"slices"
	"testing"
)

func TestLC2411Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{1, 0, 2, 1, 3},
			want: []int{3, 3, 2, 2, 1},
		},
		{
			nums: []int{1, 2},
			want: []int{2, 1},
		},
	}
	for i, test := range tests {
		got := smallestSubarrays(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
