package leetcode

import (
	"slices"
	"testing"
)

func TestLC2460Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{1, 2, 2, 1, 1, 0},
			want: []int{1, 4, 2, 0, 0, 0},
		},
		{
			nums: []int{0, 1},
			want: []int{1, 0},
		},
	}
	for i, test := range tests {
		got := applyOperations(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
