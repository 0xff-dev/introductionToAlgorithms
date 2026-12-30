package leetcode

import (
	"slices"
	"testing"
)

func TestLC2574Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{10, 4, 8, 3},
			want: []int{15, 1, 11, 22},
		},
		{
			nums: []int{1},
			want: []int{0},
		},
	}
	for i, test := range tests {
		got := leftRightDifference(test.nums)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
