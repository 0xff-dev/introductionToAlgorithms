package leetcode

import (
	"slices"
	"testing"
)

func TestLC2155Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want []int
	}{
		{
			nums: []int{0, 0, 1, 0},
			want: []int{2, 4},
		},
		{
			nums: []int{0, 0, 0},
			want: []int{3},
		},
		{
			nums: []int{1, 1},
			want: []int{0},
		},
	}
	for i, test := range tests {
		got := maxScoreIndices(test.nums)
		slices.Sort(got)
		slices.Sort(test.want)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
